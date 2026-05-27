// Package provider implements a content provider for the libp2p Kademlia DHT.
//
// The core component is SweepingProvider, which efficiently announces content
// availability to the DHT network through a region-based approach. Instead of
// providing each key individually, it divides the keyspace into regions and
// provides all keys within a region together, reducing network overhead.
//
// Key features:
//   - Batched providing: Groups keys by keyspace regions for efficient batch operations
//   - Automatic reproviding: Continuously reprovides content at configurable intervals
//   - Adaptive scheduling: Balances load across time using keyspace-aware scheduling
//   - Network resilience: Handles connectivity issues and peer churn gracefully
//   - Performance monitoring: Comprehensive statistics collection and reporting
//   - Worker pool management: Configurable parallelism for provide operations
//
// The provider tracks performance metrics including operation counts, timing
// information, and network statistics over configurable time windows.
package provider

import (
	"context"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"

	pool "github.com/guillaumemichel/reservedpool"
	"go.opentelemetry.io/otel/metric"

	"github.com/ipfs/go-datastore"
	"github.com/ipfs/go-log/v2"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"
	mh "github.com/multiformats/go-multihash"

	"github.com/ipfs/go-libdht/kad/key/bit256"
	"github.com/ipfs/go-libdht/kad/key/bitstr"
	"github.com/ipfs/go-libdht/kad/trie"

	pb "github.com/libp2p/go-libp2p-kad-dht/pb"
	"github.com/libp2p/go-libp2p-kad-dht/provider/internal"
	"github.com/libp2p/go-libp2p-kad-dht/provider/internal/connectivity"
	"github.com/libp2p/go-libp2p-kad-dht/provider/internal/keyspace"
	"github.com/libp2p/go-libp2p-kad-dht/provider/internal/queue"
	"github.com/libp2p/go-libp2p-kad-dht/provider/keystore"
)

const (
	// maxPrefixSize is the maximum size of a prefix used to define a keyspace
	// region.
	maxPrefixSize = 24

	// approxPrefixLenGCPCount is the number of GetClosestPeers calls run by the
	// approxPrefixLen function. This function makes GetClosestPeers requests to
	// get an estimate of the network size, to set the initial keyspace region
	// prefix length. A high number increases the precision of the measurement,
	// but adds network load and latency before the initial provide request can
	// be performed.
	approxPrefixLenGCPCount = 4
	// defaultPrefixLenValidity is the validity of the cached average region
	// prefix length computed from the schedule. It allows to avoid recomputing
	// the average everytime we need to average prefix length.
	defaultPrefixLenValidity = 5 * time.Minute

	// retryInterval is the interval at which the provider tries to perform any
	// previously failed work (provide or reprovide).
	retryInterval = 5 * time.Minute

	// individualProvideThreshold is the threshold for the number of keys to
	// trigger a region exploration. If the number of keys to provide for a
	// region is less or equal to the threshold, the keys will be individually
	// provided.
	individualProvideThreshold = 2

	// maxExplorationPrefixSearches is the maximum number of GetClosestPeers
	// operations that are allowed to explore a prefix, preventing an infinite
	// loop, since the exit condition depends on the network topology.
	// A lower bound estimate on the number of fresh peers returned by GCP is
	// replicationFactor/2. Hence, 64 GCP are expected to return at least
	// 32*replicatonFactor peers, which should be more than enough, even if the
	// supplied prefix is too short.
	maxExplorationPrefixSearches = 64
	// maxConsecutiveNoFreshPeers is the maximum number of consecutive lookups
	// that find no new peers before stopping exploration early.
	maxConsecutiveNoFreshPeers = 2

	// maxConsecutiveProvideFailuresAllowed is the maximum number of consecutive
	// provides that are allowed to fail to the same remote peer before cancelling
	// all pending requests to this peer.
	maxConsecutiveProvideFailuresAllowed = 2
	// minimalRegionReachablePeersRatio is the minimum ratio of reachable peers
	// in a region for the provide to be considered a success.
	minimalRegionReachablePeersRatio float32 = 0.2

	// connMgrTag is used to protect libp2p connections during batch provides.
	connMgrTag = "batchProvide"
	// maxLoggedPrefixLength is the maximum length of a binary key to log in
	// debug messages.
	maxLoggedKeyLength = 12
)

var (
	// ErrClosed is returned when the provider is closed.
	ErrClosed = errors.New("provider: closed")
	// defaultKeystoreKey is the key used to store the keystore in the datastore
	// if no other keystore is provided by the user.
	defaultKeystoreKey = datastore.NewKey("keystore")
	// reprovideHistoryKeyPrefix is the prefix for keys storing the timestamp of
	// the last reprovide for a given region in the datastore.
	reprovideHistoryKeyPrefix = "history"
	// reprovideCycleStartKey is the key storing the start time of the initial
	// reprovide cycle.
	reprovideCycleStartKey = datastore.NewKey("cycle_start")
	// avgPrefixLenDatastoreKey is the key storing the average prefix length
	// computed from the schedule.
	avgPrefixLenDatastoreKey = datastore.NewKey("avg_prefix_len")
	// maxTime is the maximum time value.
	maxTime = time.Unix(math.MaxInt64, 999999999) // in year 2262
)

type KadClosestPeersRouter interface {
	GetClosestPeers(context.Context, string) ([]peer.ID, error)
}

type workerType uint8

const (
	periodicWorker workerType = iota
	burstWorker
)

var _ internal.Provider = (*SweepingProvider)(nil)

type SweepingProvider struct {
	done         chan struct{}
	ctx          context.Context
	cancelCtx    context.CancelFunc
	closeOnce    sync.Once
	wg           sync.WaitGroup
	wgLk         sync.RWMutex // Protects wg.Add() from racing with Close()
	cleanupFuncs []func() error

	peerid peer.ID
	host   host.Host
	order  bit256.Key
	router KadClosestPeersRouter

	connectivity *connectivity.ConnectivityChecker

	keystore keystore.Keystore

	datastore              datastore.Batching
	lastReprovideHistoryGC atomic.Int64
	bootstrapped           atomic.Bool
	skipBootstrapReprovide bool

	replicationFactor int

	provideQueue         *queue.ProvideQueue
	provideRunning       sync.Mutex
	reprovideQueue       *queue.ReprovideQueue
	lateReprovideRunning sync.Mutex

	workerPool                *pool.Pool[workerType]
	maxProvideConnsPerWorker  int
	sendProviderRecordTimeout time.Duration

	startedAt         time.Time
	cycleStart        time.Time
	reprovideInterval time.Duration
	maxReprovideDelay time.Duration

	// Schedule state - grouped for better organization
	scheduleLk             sync.Mutex
	schedule               *trie.Trie[bitstr.Key, time.Duration]
	scheduleCursor         bitstr.Key
	scheduleTimer          *time.Timer
	scheduleTimerStartedAt time.Time

	// Active reprovides tracking
	activeReprovidesLk sync.Mutex
	activeReprovides   *trie.Trie[bitstr.Key, struct{}]

	// Prefix length estimation state
	avgPrefixLenLk         sync.Mutex
	approxPrefixLenRunning sync.Mutex
	cachedAvgPrefixLen     int
	lastAvgPrefixLen       time.Time
	avgPrefixLenValidity   time.Duration

	msgSender      pb.MessageSender
	getSelfAddrs   func() []ma.Multiaddr
	addLocalRecord func(mh.Multihash) error

	provideCounter metric.Int64Counter
	logger         *log.ZapEventLogger
	stats          operationStats
	metricsDhtType string
}

// New creates a new SweepingProvider instance with the supplied options.
//
// When [WithReprovideInterval] is set to 0, the provider operates in
// no-schedule (burst-only) mode: ProvideOnce and StartProviding still
// publish records to the DHT, but no schedule is built and no periodic
// reprovide loop runs. See [WithReprovideInterval] for details.
func New(opts ...Option) (*SweepingProvider, error) { _ = "STUB: not implemented"; return nil, nil }

// Setup Keystore if missing

// Setup datastore if missing

// If resuming, and avgPrefixLen was persisted to datastore, start in
// DISCONNECTED mode (instead of OFFLINE).

// Start in state `disconnected`

// Provide queue is persisted on close, reuse keystore batch size.

// Restore reprovide cycle start time from datastore or initialize it.

// Load keys that were saved to the datastore back to the provide queue.

// Clear any previously stored reprovide logs, since we are off a fresh
// start. This results in reproviding all keys in the keystore when the
// node comes online.

// Don't need to start schedule timer yet

// Initialize the counter to 0 to ensure it's exported by Prometheus even
// before first provide

// Set up callbacks after both provider and connectivity checker are
// initialized. This breaks the circular dependency between connectivity, onOnline, and
// approxPrefixLen.
// Add user-defined callbacks if any.

// setCycleStart initializes the reprovide cycle start time for the provider.
//
// If resume is true, it attempts to restore the cycle start time from the
// datastore. This allows the provider to maintain a consistent reprovide
// schedule across restarts. If the stored value cannot be read or is zero
// (indicating a fresh installation), the current time is used instead.
//
// If resume is false, the current time is used as the cycle start and
// persisted to the datastore.
//
// The cycle start time serves as the temporal anchor for the reprovide
// schedule, ensuring keys are reprovided at deterministic intervals relative
// to this initial timestamp.
func (s *SweepingProvider) setCycleStart(resume bool) { _ = "STUB: not implemented"; return }

// Use stored value if successfully read and non-zero

// Write cycle start if using current time (either !resume or failed to
// restore).

// writeCycleStart persists the reprovide cycle start time to the datastore.
func (s *SweepingProvider) writeCycleStart(t time.Time) error {
	_ = "STUB: not implemented"
	return nil
}

// readCycleStart reads the reprovide cycle start time from the datastore.
// Returns a zero time if the key is not found (first run).
func (s *SweepingProvider) readCycleStart() (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// Initial run, no cycle start time stored yet.

// formatTimestampHex returns a hex representation of the given timestamp,
// suitable for lexicographical ordering.
//
// 8 hex digits = 32 bits, valid until year 2106.
func formatTimestampHex(t time.Time) string { _ = "STUB: not implemented"; return "" }

// parseTimestampHex parses a hex representation of a timestamp as returned by
// formatTimestampHex.
func parseTimestampHex(s string) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

func (s *SweepingProvider) run() { _ = "STUB: not implemented"; return }

// Close stops the provider and releases all resources.
func (s *SweepingProvider) Close() error { _ = "STUB: not implemented"; return nil }

// Acquire write lock to prevent new wg.Add() calls during shutdown

// Close worker pool before waiting for goroutines, so any goroutines
// blocked on workerPool.Acquire() will be woken and can exit.

// cannot have empty critical section

func cleanup(funcs []func() error) error { _ = "STUB: not implemented"; return nil }

// LIFO: last-added is cleaned up first

func (s *SweepingProvider) closed() bool { _ = "STUB: not implemented"; return false }

// scheduleEnabled reports whether the periodic reprovide schedule is
// active. It is false when the provider was constructed with
// WithReprovideInterval(0); in that no-schedule mode immediate provides
// (StartProviding, ProvideOnce) still publish records, but no schedule
// is built and no periodic reprovide loop runs.
func (s *SweepingProvider) scheduleEnabled() bool { _ = "STUB: not implemented"; return false }

// scheduleNextReprovideNoLock makes sure the scheduler wakes up in
// `timeUntilReprovide` to reprovide the region identified by `prefix`.
func (s *SweepingProvider) scheduleNextReprovideNoLock(prefix bitstr.Key, timeUntilReprovide time.Duration) {
	_ = "STUB: not implemented"
	return
}

func (s *SweepingProvider) reschedulePrefix(prefix bitstr.Key) { _ = "STUB: not implemented"; return }

// schedulePrefixNoLock adds the supplied prefix to the schedule, unless
// already present.
//
// If `justReprovided` is true, it will schedule the next reprovide at most
// s.reprovideInterval+s.maxReprovideDelay in the future, allowing the
// reprovide to be delayed of at most maxReprovideDelay.
//
// If the supplied prefix is the next prefix to be reprovided, update the
// schedule cursor and timer.
func (s *SweepingProvider) schedulePrefixNoLock(prefix bitstr.Key, justReprovided bool) {
	_ = "STUB: not implemented"
	return
}

// Schedule next reprovide given that the prefix was just reprovided on
// schedule. In the case the next reprovide time should be delayed due to a
// growth in the number of network peers matching the prefix, don't delay
// more than s.maxReprovideDelay.

// If schedule contains keys starting with prefix, remove them to avoid
// overlap.

// Already scheduled.

// Unschedule superstrings in schedule if any.

// Check if the prefix that was just added is the next one to be reprovided.

// The prefix we insterted is the only element in the schedule.

// The key following prefix is the schedule cursor.

// unscheduleSubsumedPrefixes removes all superstrings of `prefix` that are
// scheduled in the future. Assumes that the schedule lock is held.
func (s *SweepingProvider) unscheduleSubsumedPrefixesNoLock(prefix bitstr.Key) {
	_ = "STUB: not implemented"
	// Pop prefixes scheduled in the future being covered by the explored peers.
	return
}

// If we removed s.scheduleCursor from schedule, select the next one

// currentTimeOffset returns the current time offset in the reprovide cycle.
func (s *SweepingProvider) currentTimeOffset() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// timeOffset returns the time offset in the reprovide cycle for the given
// time.
func (s *SweepingProvider) timeOffset(t time.Time) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// timeUntil returns the time left (duration) until the given time offset.
func (s *SweepingProvider) timeUntil(d time.Duration) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// timeBetween returns the duration between the two provided offsets, assuming
// it is no more than s.reprovideInterval.
func (s *SweepingProvider) timeBetween(from, to time.Duration) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// reprovideTimeForPrefix calculates the scheduled time offset for reproviding
// keys associated with a given prefix based on its bitstring prefix. The
// function maps the given binary prefix to a fraction of the overall reprovide
// interval (s.reprovideInterval), such that keys with prefixes closer to a
// configured target s.order (in XOR distance) are scheduled earlier and those
// further away later in the cycle.
//
// For any prefix of bit length n, the function generates 2^n distinct
// reprovide times that evenly partition the entire reprovide interval. The
// process first truncates s.order to n bits and then XORs it with the provided
// prefix. The resulting binary string is converted to an integer,
// corresponding to the index of the 2^n possible reprovide times to use for
// the prefix.
//
// This method ensures a deterministic and evenly distributed reprovide
// schedule, where the temporal position within the cycle is based on the
// binary representation of the key's prefix.
func (s *SweepingProvider) reprovideTimeForPrefix(prefix bitstr.Key) time.Duration {
	_ = "STUB: not implemented"
	return *

	// Empty prefix: all reprovides occur at the beginning of the cycle.
	new(time.Duration)
}

// Truncate the prefix to the maximum allowed size to avoid overly fine
// slicing of time.

// Number of possible bitstrings of the same length as prefix.

// XOR the prefix with the order key to reorder the schedule: keys "close" to
// s.order are scheduled first in the cycle, and those "far" from it are
// scheduled later.

// Calculate the time offset as a fraction of the overall reprovide interval.

// approxPrefixLen makes a few GetClosestPeers calls to get an estimate
// of the prefix length to be used in the network.
//
// This function blocks until GetClosestPeers succeeds or the provider is
// closed. No provide operation can happen until this function returns.
func (s *SweepingProvider) approxPrefixLen() { _ = "STUB: not implemented"; return }

// Ignore result if less than 2 other peers in DHT.

// retry every second until success

// At most 2 other peers in the DHT -> single region of prefix len 0

// getAvgPrefixLenNoLock returns the average prefix length of all scheduled
// prefixes.
//
// Hangs until the first measurement is done if the average prefix length is
// missing.
func (s *SweepingProvider) getAvgPrefixLenNoLock() int { _ = "STUB: not implemented"; return 0 }

// -1 represents uninitialized state.

// Return cached value if it is still valid.

// Take average prefix length of all scheduled prefixes.

func (s *SweepingProvider) persistAvgPrefixLen() error { _ = "STUB: not implemented"; return nil }

// Node is offline, don't persit prefix length.

func loadAvgPrefixLen(ctx context.Context, ds datastore.Batching) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Suppress error if not found, -1 indicates missing value.

// vanillaProvide provides a single key to the network without any
// optimization. It should be used for providing a small number of keys
// (typically 1 or 2), because exploring the keyspace would add too much
// overhead for a small number of keys.
func (s *SweepingProvider) vanillaProvide(k mh.Multihash, reprovide bool) (bitstr.Key, error) {
	_ = "STUB: not implemented"
	return *

	// Add provider record to local provider store.
	new(bitstr.Key), nil
}

// Get peers to which the record will be allocated.

// Create batched allocations (single batch per peer for single-key provide)

// Wrap in single batch

// exploreSwarm finds all peers whose kademlia identifier matches `prefix` in
// the DHT swarm, and organizes them in keyspace regions.
//
// A region is identified by a keyspace prefix, and contains all the peers
// matching this prefix. A region always has at least s.replicationFactor
// peers. Regions are non-overlapping.
//
// If there less than s.replicationFactor peers match `prefix`, explore
// shorter prefixes until at least s.replicationFactor peers are included in
// the region.
//
// The returned `coveredPrefix` represents the keyspace prefix covered by all
// returned regions combined. It is different to the supplied `prefix` if there
// aren't enough peers matching `prefix`.
func (s *SweepingProvider) exploreSwarm(prefix bitstr.Key) (regions []keyspace.Region, coveredPrefix bitstr.Key, err error) {
	_ = "STUB: not implemented"
	return nil, *new(bitstr.Key), nil
}

// closestPeersToPrefix returns at least s.replicationFactor peers
// corresponding to the branch of the network peers trie matching the provided
// prefix. In the case there aren't enough peers matching the provided prefix,
// it will find and return the closest peers to the prefix, even if they don't
// exactly match it.
func (s *SweepingProvider) closestPeersToPrefix(prefix bitstr.Key) ([]peer.ID, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Go down the trie to fully cover prefix.

// We only get an err if something really bad happened, e.g no peers in
// routing table, invalid key, etc.

// Only a single peer was found, so covered prefix is its full key.

// When coveredPeers is empty but closestPeers is not, all peers share the
// same CPL with fullKey. This means they all reside in the sibling subtree
// of coveredPrefix (i.e., they match FlipLastBit(coveredPrefix) but not
// coveredPrefix itself). We record coveredPrefix as empty/explored in the
// trie, then re-query from the sibling subtree's perspective.
//
// By flipping into the subtree where peers actually reside, we guarantee
// they'll have longer CPLs with newTargetKey, and their individual
// differences will produce variation in CPL, yielding non-empty coveredPeers.

// Record that coveredPrefix subtree is empty (no peers found there).

// Build a new target key in the sibling subtree where peers reside.

// Track whether we discovered any new peers. If too many consecutive
// lookups find no new peers, break early as we've likely found all peers
// in the region.

// for logging purposes

// We have full coverage of `prefix`.

// We don't have enough peers, but we have covered the prefix. Let's
// cover a shorter prefix.

// We don't have enough peers, but we have covered the whole keyspace.

// closestPeersToKey returns a valid peer ID sharing a long common prefix with
// the provided key. Note that the returned peer IDs aren't random, they are
// taken from a static list of preimages.
func (s *SweepingProvider) closestPeersToKey(k bitstr.Key) ([]peer.ID, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type provideJob struct {
	pid     peer.ID
	batches [][]mh.Multihash // Batches of keys
}

// sendProviderRecords manages reprovides for all given peer ids and allocated
// keys. Upon failure to reprovide a key, or to connect to a peer, it will NOT
// retry.
//
// Returns the number of reachable peers and an error if we were unable to
// reprovide keys to a given threshold of peers. In this case, the region
// reprovide is considered failed and the caller is responsible for trying
// again. This allows detecting if we are offline.
func (s *SweepingProvider) sendProviderRecords(keysAllocations map[peer.ID][][]mh.Multihash, addrInfo peer.AddrInfo, nKeys int) (reachablePeers int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Keep addresses in peerstore while providing. If there are many keys to
// provide, operations may take a while, and we don't want to forget the
// addresses, which may trigger new DHT lookups.

// count the number of failures for each key

// Count failures for all keys in all batches

// Remove addresses from peerstore if there was an error providing
// to that peer.

// increaseProvideCounter increases the provide counter metric by n.
func (s *SweepingProvider) increaseProvideCounter(n int) { _ = "STUB: not implemented"; return }

// if s.metricsDhtType is set, add it as an attribute

// genProvideMessage generates a new provide message with the supplied
// AddrInfo. The message contains no keys, as they will be set later before
// sending the message.
func genProvideMessage(addrInfo peer.AddrInfo) *pb.Message { _ = "STUB: not implemented"; return nil }

// provideKeyToPeer performs network operations to advertise batches of keys
// to the given DHT server. This is the batched version that processes key batches
// created by AllocateToKClosestBatched, providing significant memory savings.
func (s *SweepingProvider) provideKeysToPeer(p peer.ID, batches [][]mh.Multihash, pmes *pb.Message) error {
	_ = "STUB: not implemented"
	return nil
}

// Process each batch

// Reset error streak

// handleReprovide advances the reprovider schedule and (asynchronously)
// reprovides the region at the current schedule cursor.
//
// Behavior:
//   - Determines the next region to reprovide based on the current cursor and
//     the schedule, reprovides the region under the cursor, and moves the cursor
//     to the next region.
//   - Programs the schedule timer (alarm) for the next region’s reprovide
//     time. When the timer fires, this method must be invoked again.
//   - If the node has been blocked past the reprovide interval or if one or
//     more regions’ times are already in the past, those regions are added to
//     the reprovide queue for catch-up and a connectivity check is triggered.
//   - If the node is currently offline, it skips the immediate reprovide of
//     the current region and enqueues it to the reprovide queue for later.
//   - If the node is online it removes the current region from the reprovide
//     queue (if present) and starts an asynchronous batch reprovide using a
//     periodic worker.
func (s *SweepingProvider) handleReprovide() { _ = "STUB: not implemented"; return }

// Get next prefix to reprovide, and set timer for it.

// Schedule is empty, don't reprovide anything.

// There is a single prefix in the schedule.

// Alarm was programmed more than reprovideInterval ago, which means that
// no regions has been reprovided since. Add all regions to the reprovide
// queue. This only happens if the main thread gets blocked for more than
// reprovideInterval.

// If no key is found after currentTimeOffset, take the first entry
// as nextEntry.

// Add all regions from the schedule to the reprovide queue. The next
// region to be scheduled for reprovide is the one immediately
// following the current time offset in the schedule.

// Don't reprovide any region now, but schedule the next one. All regions
// are expected to be reprovided when the provider is catching up with
// failed regions.

// next is scheduled in the past. While next is in the past, add next to
// failedRegions and take nextLeaf as next.

// next is in the future

// If we are offline, don't try to reprovide region.

// Remove prefix that is about to be reprovided from the reprovide queue if
// present.

// handleProvide provides supplied keys to the network if needed and schedules
// the keys to be reprovided if needed.
func (s *SweepingProvider) handleProvide(force, reprovide bool, keys ...mh.Multihash) {
	_ = "STUB: not implemented"
	return
}

// Add keys to list of keys to be reprovided. Returned keys are deduplicated
// newly added keys.

// Sort prefixes by number of keys.

// Add keys to the provide queue.

// groupAndScheduleKeysByPrefix groups the supplied keys by their prefixes as
// present in the schedule, and if `schedule` is set to true, add these
// prefixes to the schedule to be reprovided.
func (s *SweepingProvider) groupAndScheduleKeysByPrefix(keys []mh.Multihash, schedule bool) map[bitstr.Key][]mh.Multihash {
	_ = "STUB: not implemented"
	return nil
}

// Don't add duplicates

// If prefixes already contains superstrings of prefix, consolidate the
// keys to prefix.

func (s *SweepingProvider) isOffline() bool { _ = "STUB: not implemented"; return false }

func (s *SweepingProvider) onOffline() { _ = "STUB: not implemented"; return }

// Invalidate cached avg prefix len.

func (s *SweepingProvider) onOnline() { _ = "STUB: not implemented"; return }

// Provider was previously Offline (not Disconnected).
// Run prefix length measurement, and refresh schedule afterwards.

// When the node initially comes online, add all regions that weren't
// reprovided in the last reprovideInterval to the reprovide queue.

// When skipping bootstrap reprovide, still initialize the schedule timer
// to start the normal reprovide cycle from the beginning.

// enqueueExpiredRegionsNoLock identifies regions in the schedule that haven't
// been reprovided within the reprovide interval and adds them to the reprovide
// queue. Assumes the schedule lock is held.
func (s *SweepingProvider) enqueueExpiredRegionsNoLock(recentlyReprovided *trie.Trie[bitstr.Key, struct{}]) {
	_ = "STUB: not implemented"
	return
}

// Take a copy of schedule from which we remove recently reprovided regions.

// persistSuccessfulReprovide logs a successful reprovide to the datastore for
// resumption after restarts.
func (s *SweepingProvider) persistSuccessfulReprovide(prefix bitstr.Key) {
	_ = "STUB: not implemented"
	// Don't persist if the provider is shutting down. The datastore may already
	// be closed, which would cause a panic.
	return
}

// loadRecentlyReprovidedRegions loads all regions that have been successfully
// reprovided within the last reprovide interval from the datastore.
func (s *SweepingProvider) loadRecentlyReprovidedRegions(now time.Time) (*trie.Trie[bitstr.Key, struct{}], error) {
	_ = "STUB: not implemented"
	// Don't load if the provider is shutting down. The datastore may already
	// be closed, which would cause a panic.
	return nil, nil
}

// gcReprovideHistoryIfNeeded removes reprovide log entries older than the
// reprovide interval. GC runs at most once per reprovide interval.
func (s *SweepingProvider) gcReprovideHistoryIfNeeded(now time.Time) {
	_ = "STUB: not implemented"
	// Don't run GC if the provider is shutting down. The datastore may already
	// be closed, which would cause a panic.
	return
}

// Only run GC once per reprovide interval.

// Reached non-expired entries; cleanup complete as keys are sorted by
// time.

// Either key is invalid or log is expired, delete key.

// parseReprovideLogKey parses a datastore key from the reprovide history log.
// Expected format: /history/<hex-timestamp>/<prefix>
func parseReprovideHistoryKey(k string) (time.Time, bitstr.Key, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), *new(bitstr.Key), nil
}

// lenParts == 3 means empty prefix ("").

// catchupPendingWork is called when the provider comes back online after being offline.
//
// 1. Try again to reprovide regions that failed to be reprovided on time.
// 2. Try again to provide keys that failed to be provided.
//
// This function is guarded by s.lateReprovideRunning, ensuring the function
// cannot be called again while it is working on reproviding late regions.
func (s *SweepingProvider) catchupPendingWork() { _ = "STUB: not implemented"; return }

// Reprovide late regions if any.

// Provides are handled after reprovides, because keys pending to be
// provided will be provided as part of a region reprovide if they belong
// to that region. Hence, the provideLoop will use less resources if run
// after the reprovides.

// Restart provide loop if it was stopped.

// provideLoop is the loop providing keys to the DHT swarm as long as the
// provide queue isn't empty.
//
// The s.provideRunning mutex prevents concurrent executions of the loop.
func (s *SweepingProvider) provideLoop() { _ = "STUB: not implemented"; return }

// Ensure that only one goroutine is running the provide loop at a time.

// Exit loop if provider is closed.

// Don't try to provide if node is offline.

// Block until we can acquire a worker from the pool.

// Provider was closed while waiting for a worker.

// reprovideLateRegions is the loop reproviding regions that failed to be
// reprovided on time. It returns once the reprovide queue is empty.
func (s *SweepingProvider) reprovideLateRegions() { _ = "STUB: not implemented"; return }

// Exit loop if provider is closed.

// Don't try to reprovide a region if node is offline.

// Block until we can acquire a worker from the pool.

// Provider was closed while waiting for a worker.

func (s *SweepingProvider) batchProvide(prefix bitstr.Key, keys []mh.Multihash) {
	_ = "STUB: not implemented"
	return
}

// Don't provide if the node doesn't have a valid address to include in the
// provider record.

// Don't fully explore the region, execute simple DHT provides for these
// keys. It isn't worth it to fully explore a region for just a few keys.

// Add any key matching the covered prefix from the provide queue to the
// current provide batch.

func (s *SweepingProvider) batchReprovide(prefix bitstr.Key) {
	_ = "STUB: not implemented"
	// Check if provider is shutting down before accessing keystore/datastore.
	// The underlying datastores may be closed externally during shutdown.
	return
}

// Don't provide if the node doesn't have a valid address to include in the
// provider record.

// Load keys matching prefix from the keystore.

// Don't fully explore the region, execute simple DHT provides for these
// keys. It isn't worth it to fully explore a region for just a few keys.

// Covered prefix is shorter than the requested one, load all the keys
// matching the covered prefix from the keystore.

// Remove all keys matching coveredPrefix from provide queue. No need to
// provide them anymore since they are about to be reprovided.

// Remove covered prefix from the reprovide queue, so since we are about the
// reprovide the region.

// When reproviding a region, remove all scheduled regions starting with
// the currently covered prefix.

func (s *SweepingProvider) failedProvide(prefix bitstr.Key, keys []mh.Multihash, err error) {
	_ = "STUB: not implemented"

	// Put keys back to the provide queue.
	return
}

func (s *SweepingProvider) failedReprovide(prefix bitstr.Key, err error) {
	_ = "STUB: not implemented"

	// Put prefix in the reprovide queue.
	return
}

// selfAddrInfo returns the current peer.AddrInfo to be used in the provider
// records sent to remote peers.
//
// If the node currently has no valid multiaddress, return an empty AddrInfo
// and false.
func (s *SweepingProvider) selfAddrInfo() (peer.AddrInfo, bool) {
	_ = "STUB: not implemented"
	return *new(peer.AddrInfo), false
}

// individualProvide provides the keys sharing the same prefix to the network
// without exploring the associated keyspace regions. It performs "normal" DHT
// provides for the supplied keys, handles failures and schedules next
// reprovide is necessary.
func (s *SweepingProvider) individualProvide(prefix bitstr.Key, keys []mh.Multihash, reprovide bool) {
	_ = "STUB: not implemented"
	return
}

// Schedule next reprovide for the prefix that was actually covered by
// the GCP, otherwise we may schedule a reprovide for a prefix too short
// or too long.

// Put the key back in the provide queue.

// Individual provide failed, put key back in provide queue.

// Only errors if all provides failed.

// provideRegions contains common logic to batchProvide() and batchReprovide().
// It iterate over supplied regions, and allocates the regions provider records
// to the appropriate DHT servers.
func (s *SweepingProvider) provideRegions(regions []keyspace.Region, addrInfo peer.AddrInfo, reprovide bool) bool {
	_ = "STUB: not implemented"
	return false
}

// Add keys to local provider store

// Prune keys and peers from region to free memory while records are sent
// over the network.

// reprovide stats

// provide operation

// If at least 1 regions was provided, we don't consider it a failure.

// claimRegionReprovide checks if the region is already being reprovided by
// another thread. If not it marks the region as being currently reprovided.
func (s *SweepingProvider) claimRegionReprovide(regions []keyspace.Region) []keyspace.Region {
	_ = "STUB: not implemented"
	return nil
}

// Prune superstrings of r.Prefix if any

// releaseRegionReprovide marks the region as no longer being reprovided.
func (s *SweepingProvider) releaseRegionReprovide(prefix bitstr.Key) {
	_ = "STUB: not implemented"
	return
}

// ProvideOnce only sends provider records for the given keys out to the DHT
// swarm. It does NOT take the responsibility to reprovide these keys.
//
// Returns an error if the keys could not be added to the provide queue. This
// can happen if the provider is closed or if the node is currently Offline
// (either never bootstrapped, or disconnected since more than `OfflineDelay`).
// The schedule and provide queue depend on the network size, hence recent
// network connectivity is essential.
func (s *SweepingProvider) ProvideOnce(keys ...mh.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// StartProviding provides the given keys to the DHT swarm unless they were
// already provided in the past. The keys will be periodically reprovided until
// StopProviding is called for the same keys or user defined garbage collection
// deletes the keys.
//
// When the provider is in no-schedule mode ([WithReprovideInterval] = 0),
// StartProviding behaves identically to ProvideOnce: keys are published
// to the DHT immediately but NOT persisted in the keystore.
//
// Returns an error if the keys could not be added to the provide queue. This
// can happen if the provider is closed or if the node is currently Offline
// (either never bootstrapped, or disconnected since more than `OfflineDelay`).
// The schedule and provide queue depend on the network size, hence recent
// network connectivity is essential.
func (s *SweepingProvider) StartProviding(force bool, keys ...mh.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// StopProviding stops reproviding the given keys to the DHT swarm. The node
// stops being referred as a provider when the provider records in the DHT
// swarm expire.
func (s *SweepingProvider) StopProviding(keys ...mh.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// No-schedule mode: keystore is empty, nothing to remove.

// Clear clears the all the keys from the provide queue and returns the number
// of keys that were cleared.
//
// The keys are not deleted from the keystore, so they will continue to be
// reprovided as scheduled.
func (s *SweepingProvider) Clear() int { _ = "STUB: not implemented"; return 0 }

// AddToSchedule makes sure the prefixes associated with the supplied keys are
// scheduled to be reprovided.
//
// In no-schedule mode ([WithReprovideInterval] = 0) this is a no-op and
// returns nil.
//
// Returns an error if the provider is closed or if the node is currently
// Offline (either never bootstrapped, or disconnected since more than
// `OfflineDelay`). The schedule depends on the network size, hence recent
// network connectivity is essential.
func (s *SweepingProvider) AddToSchedule(keys ...mh.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// No-schedule mode: nothing to schedule.

// If node is offline, the schedule will be refreshed when the node
// comes back online.

// RefreshSchedule scans the Keystore for any keys that are not currently
// scheduled for reproviding. If such keys are found, it schedules their
// associated keyspace region to be reprovided.
//
// This function doesn't remove prefixes that have no keys from the schedule.
// This is done automatically during the reprovide operation if a region has no
// keys.
//
// In no-schedule mode ([WithReprovideInterval] = 0) this is a no-op and
// returns nil.
//
// Returns an error if the provider is closed or if the node is currently
// Offline (either never bootstrapped, or disconnected since more than
// `OfflineDelay`). The schedule depends on the network size, hence recent
// network connectivity is essential.
func (s *SweepingProvider) RefreshSchedule() error { _ = "STUB: not implemented"; return nil }

// No-schedule mode: nothing to refresh.

// Look for prefixes not included in the schedule

// Provider is currently offline, schedule will be refreshed when the node
// comes back online.

// Only keep the missing prefixes for which there are keys in the Keystore.

// Insert prefixes into the schedule

// Schedule size is about to double

// If the keystore is resettable, RefreshSchedule should be called after a
// Keystore.Reset(), to reflect recent changes on the schedule.
// If the schedule is not empty, and its size is about to double, it means
// that many new keys were added to the Keystore recently, and we want to
// reprovide all regions as soon as possible to make sure the provider
// records are available in the DHT.
// This is a corner case that is required for Kubo, as Keystore.Reset()
// takes a while.

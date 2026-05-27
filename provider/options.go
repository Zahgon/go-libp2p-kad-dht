package provider

import (
	"time"

	"github.com/ipfs/go-datastore"
	pb "github.com/libp2p/go-libp2p-kad-dht/pb"
	"github.com/libp2p/go-libp2p-kad-dht/provider/internal"
	"github.com/libp2p/go-libp2p-kad-dht/provider/keystore"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"
	mh "github.com/multiformats/go-multihash"
)

const (
	// DefaultMaxReprovideDelay is the default maximum delay allowed when
	// reproviding a region. The interval between 2 reprovides of the same region
	// is at most ReprovideInterval+MaxReprovideDelay. This variable is necessary
	// since regions can grow and shrink depending on the network churn.
	DefaultMaxReprovideDelay = 1 * time.Hour

	// DefaultOfflineDelay is the default delay after which a disconnected node
	// is considered as Offline.
	DefaultOfflineDelay = 2 * time.Hour
	// DefaultConnectivityCheckOnlineInterval is the default minimum interval for
	// checking whether the node is still online. Such a check is performed when
	// a network operation fails, and the ConnectivityCheckOnlineInterval limits
	// how often such a check is performed.
	DefaultConnectivityCheckOnlineInterval = 1 * time.Minute

	// DefaultSendProviderRecordTimeout is the default per-peer timeout applied
	// to a single ADD_PROVIDER RPC. Healthy peers complete the round-trip in
	// well under a second; this leaves significant headroom for slow links
	// while still bounding the time a hung peer can pin a provide worker.
	DefaultSendProviderRecordTimeout = 10 * time.Second

	// DefaultLoggerName is the default logger name for the DHT provider.
	DefaultLoggerName = internal.DefaultLoggerName
)

type config struct {
	replicationFactor int
	reprovideInterval time.Duration
	maxReprovideDelay time.Duration

	offlineDelay                    time.Duration
	connectivityCheckOnlineInterval time.Duration
	connectivityCallbacks           [3]func()

	sendProviderRecordTimeout time.Duration

	peerid peer.ID
	host   host.Host
	router KadClosestPeersRouter

	keystore  keystore.Keystore
	datastore datastore.Batching

	msgSender      pb.MessageSender
	selfAddrs      func() []ma.Multiaddr
	addLocalRecord func(mh.Multihash) error

	maxWorkers               int
	dedicatedPeriodicWorkers int
	dedicatedBurstWorkers    int
	maxProvideConnsPerWorker int

	resumeCycle            bool
	skipBootstrapReprovide bool
	loggerName             string
	metricsDhtType         string
}

type Option func(opt *config) error

// getOpts creates a config and applies Options to it.
func getOpts(opts []Option) (config, error) { _ = "STUB: not implemented"; return *new(config), nil }

// Apply options

// Validate config

// WithReplicationFactor sets the replication factor for provider records. It
// means that during provide and reprovide operations, each provider records is
// allocated to the ReplicationFactor closest peers in the DHT swarm.
func WithReplicationFactor(n int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithReprovideInterval sets the interval at which regions are reprovided.
//
// Set to 0 to disable the periodic reprovide schedule entirely. In that
// no-schedule mode the SweepingProvider runs in burst-only operation:
//
//   - ProvideOnce and StartProviding continue to publish provider records
//     to the DHT immediately, via the burst worker pool.
//   - StartProviding collapses to ProvideOnce semantics: keys are
//     published immediately but NOT persisted in the keystore. Without a
//     schedule, persisting keys would only grow the keystore on disk
//     without any reader to consume them.
//   - No schedule is constructed, no periodic reprovide loop runs, and
//     AddToSchedule and RefreshSchedule become no-ops.
//
// Use the no-schedule mode when an external system is responsible for
// driving reprovides (for example, by calling ProvideOnce on a custom
// schedule), or when only one-shot ad-hoc announcements are wanted.
//
// Negative durations are rejected.
func WithReprovideInterval(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithMaxReprovideDelay sets the maximum delay allowed when reproviding a
// region. The interval between 2 reprovides of the same region is at most
// ReprovideInterval+MaxReprovideDelay.
//
// This parameter is necessary since regions can grow and shrink depending on
// the network churn.
func WithMaxReprovideDelay(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithOfflineDelay sets the delay after which a disconnected node is
// considered as offline. When a node cannot connect to peers, it is set to
// `Disconnected`, and after `OfflineDelay` it still cannot connect to peers,
// its state changes to `Offline`.
func WithOfflineDelay(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithConnectivityCheckOnlineInterval sets the minimal interval for checking
// whether the node is still online. Such a check is performed when a network
// operation fails, and the ConnectivityCheckOnlineInterval limits how often
// such a check is performed.
func WithConnectivityCheckOnlineInterval(d time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithSendProviderRecordTimeout sets the per-peer timeout applied to a single
// ADD_PROVIDER RPC. A peer that accepts the libp2p stream but never reads the
// request must not pin a provide worker goroutine indefinitely; this timeout
// bounds the wait. Defaults to [DefaultSendProviderRecordTimeout].
func WithSendProviderRecordTimeout(d time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithHost sets the libp2p host running the provider.
// It is useful to protect the open connections and keep addresses in the
// peerstore during provide operations. Additionally, it is used to get the
// peer.ID if missing.
func WithHost(h host.Host) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithPeerID sets the peer ID of the node running the provider.
func WithPeerID(p peer.ID) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithRouter sets the router used to find closest peers in the DHT.
func WithRouter(r KadClosestPeersRouter) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithMessageSender sets the message sender used to send messages out to the
// DHT swarm.
func WithMessageSender(m pb.MessageSender) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithSelfAddrs sets the function that returns the self addresses of the node.
// These addresses are written in the provider records advertised by the node.
func WithSelfAddrs(f func() []ma.Multiaddr) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithAddLocalRecord sets the function that adds a provider record to the
// local provider record store.
func WithAddLocalRecord(f func(mh.Multihash) error) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithMaxWorkers sets the maximum number of workers that can be used for
// provide and reprovide jobs. The job of a worker is to explore a region of
// the keyspace and (re)provide the keys matching the region to the closest
// peers.
//
// You can configure a number of workers dedicated to periodic jobs, and a
// number of workers dedicated to burst jobs. MaxWorkers should be greater or
// equal to DedicatedPeriodicWorkers+DedicatedBurstWorkers. The additional
// workers that aren't dedicated to specific jobs can be used for either job
// type where needed.
func WithMaxWorkers(n int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithDedicatedPeriodicWorkers sets the number of workers dedicated to
// periodic region reprovides.
func WithDedicatedPeriodicWorkers(n int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithDedicatedBurstWorkers sets the number of workers dedicated to burst
// operations. Burst operations consist in work that isn't scheduled
// beforehands, such as initial provides and catching up with reproviding after
// the node went offline for a while.
func WithDedicatedBurstWorkers(n int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithMaxProvideConnsPerWorker sets the maximum number of connections to
// distinct peers that can be opened by a single worker during a provide
// operation.
func WithMaxProvideConnsPerWorker(n int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithKeystore defines the Keystore used to keep track of the keys that need
// to be reprovided.
func WithKeystore(ks keystore.Keystore) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithDatastore defines the datastore used to keep track of the keyspace
// region reprovides and persist the provide queue on close.
func WithDatastore(ds datastore.Batching) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithResumeCycle sets whether the reprovider should resume the previous
// reprovide cycle from where it left off when the node was last shut down.
//
// When set to true (default), the provider will restore its state from the
// datastore and continue reproviding regions according to their previous
// schedule. This ensures continuity across node restarts and prevents gaps
// in provider record availability.
//
// When set to false, the provider starts a fresh reprovide cycle, ignoring
// any previously persisted state. All regions will be scheduled for
// reprovision from scratch. This is useful for testing or when you want to
// reset the reprovide schedule.
func WithResumeCycle(resume bool) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithLoggerName sets the go-log logger name for the DHT provider.
func WithLoggerName(name string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithDhtType sets the DHT type label used in the prometheus metrics. It
// should be used when multiple providers are running in the same process to
// differentiate them.
func WithDhtType(dhtType string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithSkipBootstrapReprovide sets whether the initial reprovide should be
// skipped when the provider starts.
//
// This option should be set to true if the node has a low memory profile or
// low bandwidth configuration and can afford to wait a full reprovide cycle
// for all keys to be provided to the DHT. It essentially avoids a spike in
// resource usage (memory & bandwidth) at startup.
func WithSkipBootstrapReprovide(skip bool) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithConnectivityCallbacks sets the connectivity state change callbacks for
// the provider's internal connectivity checker state machine.
//
// The connectivity checker tracks three states: OFFLINE, DISCONNECTED, and
// ONLINE. The callbacks are invoked during state transitions:
//
//   - onOnline: Called when the node transitions to ONLINE state (from either
//     OFFLINE or DISCONNECTED). After this callback, the provider measures the
//     network prefix length and refreshes the reprovide schedule.
//
//   - onDisconnected: Called when the node transitions from ONLINE to
//     DISCONNECTED state (i.e., connectivity check failed while online). No
//     provider action is triggered for this transition.
//
//   - onOffline: Called when the node transitions from DISCONNECTED to OFFLINE
//     state (after remaining disconnected for OfflineDelay duration). After
//     this callback, the provider clears the provide queue and invalidates
//     cached metrics.
//
// User-supplied callbacks are invoked before the provider's internal actions.
// All callbacks should be fast and non-blocking to avoid delaying state
// transitions and provider operations. Long-running operations should be
// dispatched to separate goroutines.
func WithConnectivityCallbacks(onOnline, onDisconnected, onOffline func()) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

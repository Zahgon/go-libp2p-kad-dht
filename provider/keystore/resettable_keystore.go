package keystore

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ipfs/go-cid"
	ds "github.com/ipfs/go-datastore"
	mh "github.com/multiformats/go-multihash"
)

var ErrResetInProgress = errors.New("reset already in progress")

// phaseADrainInterval bounds how long the worker buffer can grow between
// drains during Phase A when keysChan delivers too slowly to trigger drains
// via batch flushes. Caps buf growth at concurrent_put_rate × interval,
// independent of keysChan throughput.
const phaseADrainInterval = 100 * time.Millisecond

const (
	opStart opType = iota
	opCleanup
)

// activeNamespaceKey is the key used to persist which namespace (0 or 1) is
// currently active.
var activeNamespaceKey = ds.NewKey("active")

type resetOp struct {
	ctx      context.Context
	op       opType
	success  bool
	response chan<- error
}

// ResettableKeystore is a Keystore implementation that supports atomic reset
// operations. It uses two storage namespaces ("0" and "1") where only one is
// active at any time, enabling atomic replacement of all stored keys without
// interrupting concurrent operations.
//
// Two storage modes are supported:
//
// Shared-datastore mode (default): Both namespaces live inside the provided
// metaDs via namespace.Wrap. The alternate namespace is emptied via
// iterate-and-delete after each reset.
//
// Factory mode (WithDatastoreFactory): Each namespace is a physically separate
// datastore created by the factory. Only the active datastore exists between
// resets; the alternate is created on demand by ResetCids and destroyed after
// the swap completes. This enables full disk reclamation because the old
// datastore is deleted from disk rather than emptied key-by-key. The provided
// metaDs stores only the active-namespace marker and persisted size.
//
// Reset Operation Flow:
//  1. opStart prepares an empty alternate datastore.
//  2. ResetCids runs in three phases, all altDs writes happening on its own
//     goroutine (the worker is never the one calling altDs):
//     a. bulk     — blindly Put keysChan batches into altDs, no Has check.
//     Periodically blind-drain the worker buffer.
//     b. refresh  — run refreshSize on the now-quiesced altDs to establish
//     the exact key count. The worker may continue buffering during this
//     phase but does not write to altDs.
//     c. catch-up — drain whatever the worker buffered during refresh, this
//     time with Has-before-Put so altSize is incremented once per unique
//     new key.
//  3. opCleanup drains any tail of the buffer that arrived after Phase C,
//     Syncs altDs (durability boundary), then atomically swaps primary and
//     altDs and persists the active namespace marker.
//  4. The old datastore (now alternate) is torn down (destroyed or emptied).
//
// Thread Safety:
//   - All keystore operations (Put/Get/...) are processed sequentially by a
//     single worker goroutine.
//   - During a reset, the worker's Put does not synchronously write to
//     altDs; it appends to an in-memory buffer. This is what keeps the
//     worker responsive when altDs is slow
//   - bufferKeys back-pressures the worker if the buffer is full. This can
//     only happen if a reset is unusually slow at draining; preferred over
//     silently dropping keys, which would desynchronise altDs from primary.
//   - Only one reset operation can be active at a time.
type ResettableKeystore struct {
	keystore

	metaDs          ds.Batching // stores the active namespace marker (size is persisted in the primary ds)
	altDs           ds.Batching // nil between resets in factory mode
	altSize         atomic.Int64
	resetInProgress bool
	activeNamespace byte
	resetOps        chan resetOp
	// resetBufCap bounds the in-memory buffer of concurrent Put keys
	// duplicated to altDs during a reset. ResetCids drains the buffer in
	// three phases (bulk, refresh, catch-up); if the worker fills the
	// buffer faster than the current phase can drain it, bufferKeys
	// back-pressures the worker instead of dropping keys. Configurable via
	// WithResetBufferCapacity.
	resetBufCap int

	// Worker-buffered keys staged for altDs during a reset. The worker
	// appends here (under bufMu) instead of writing to altDs synchronously;
	// ResetCids drains here in Phases A and C and opCleanup drains it one
	// final time before the swap.
	//
	// bufDrained is the channel-as-condition idiom: every drain replaces it
	// with a fresh empty channel, closing the previous one to wake any
	// goroutines blocked in bufferKeys waiting for the buffer to have room.
	//
	// resetDrainCanceled is closed by ResetCids' defer when no further drain
	// will arrive (success or failure) and the worker must be free to
	// receive opCleanup. bufferKeys observes it as an escape, appending the
	// remainder unconditionally so opCleanup can still drain (success path)
	// or discard (failure path) those keys. Allocated by opStart; only
	// meaningful while resetInProgress is true.
	bufMu              sync.Mutex
	buf                []mh.Multihash
	bufDrained         chan struct{}
	resetDrainCanceled chan struct{}

	// altDsBusy is a binary semaphore (1-deep channel, token present when
	// altDs is idle) that serialises Close with in-flight altDs writes from
	// ResetCids. Close acquires the token after the worker exits and never
	// releases it, so any later altDs caller falls through on <-s.done.
	altDsBusy chan struct{}

	createDs  func(string) (ds.Batching, error) // nil in shared-datastore mode
	destroyDs func(string) error                // nil in shared-datastore mode
}

var _ Keystore = (*ResettableKeystore)(nil)

// NewResettableKeystore creates a new ResettableKeystore backed by the
// provided datastore d.
//
// In shared-datastore mode (default), "/0" and "/1" namespace suffixes are
// created inside d for atomic reset operations, and the active-namespace
// marker is stored directly in d.
//
// In factory mode (WithDatastoreFactory), independent datastores are created
// per namespace by the factory, enabling full disk reclamation after a reset.
// The provided datastore d is used as the meta store for the active-namespace
// marker.
//
// If the keystore is reset periodically (e.g. to GC keys that should no longer
// be advertised), and the underlying datastore does not reclaim disk space
// immediately upon key deletion (e.g. LevelDB, Pebble deferring reclamation to
// background compaction), it is strongly advised to use WithDatastoreFactory.
// In factory mode the old datastore is destroyed after each reset rather than
// emptied key-by-key, so disk space is reclaimed immediately without waiting
// for compaction.
//
// Base keystore options (WithPrefixBits, WithBatchSize, etc.) are passed
// via KeystoreOption.
//
// On initialization, it checks for a persisted active namespace marker to
// determine which namespace was active during the previous session. This
// ensures keystore data persists correctly across restarts.
func NewResettableKeystore(d ds.Batching, opts ...ResettableKeystoreOption) (*ResettableKeystore, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Factory mode: d is the meta datastore. Determine active
// namespace, then create only the active datastore. The alternate
// datastore is created on demand when ResetCids is called and
// destroyed after the reset completes, enabling full disk
// reclamation.

// Determine which namespace ("0" or "1") was active in the previous
// session. A missing marker means first run; a corrupted marker
// (wrong length or value > 1) is treated as recoverable: we log a
// warning and fall back to namespace 0 (clear slate).

// No marker found, default to namespace 0.

// Corrupted marker: fall back to namespace 0 (clean slate).
// Both namespaces are purged below so no stale data is served.
// The corrected marker is persisted so subsequent restarts don't
// repeat the warning.

// Purge both namespaces so no stale data survives.

// Factory mode: create only the active datastore.

// altDs stays nil — created on demand by ResetCids

// Shared datastore mode: both namespaces always exist

// Initialise the altDsBusy semaphore with a token (altDs is idle).

// worker processes operations sequentially in a single goroutine.
func (s *ResettableKeystore) worker() { _ = "STUB: not implemented"; return }

// put handles put operations for ResettableKeystore. During a reset the keys
// are buffered for later duplication to altDs; the worker never calls altDs
// directly. If the buffer is at capacity, bufferKeys blocks until ResetCids
// drains it, applying back-pressure rather than dropping keys.
func (s *ResettableKeystore) put(ctx context.Context, keys []mh.Multihash) ([]mh.Multihash, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// bufferKeys appends keys to the reset buffer. When the buffer fills, it
// blocks until a drain creates room and then resumes. Inputs larger than
// resetBufCap are buffered across multiple drain cycles rather than waiting
// for room they could never obtain in a single pass. Returns early if the
// keystore is closed or the request's context is cancelled. If ResetCids
// signals resetDrainCanceled (no more drains coming, e.g. the reset's ctx
// was cancelled mid-Phase-A with no tail drain), bufferKeys appends the
// remainder unconditionally and returns nil; this prevents the worker from
// being wedged while opCleanup is queued. The temporary over-cap is bounded
// by one Put's worth and is cleared by opCleanup.
func (s *ResettableKeystore) bufferKeys(ctx context.Context, keys []mh.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// takeBuf atomically swaps the buffer with a fresh empty slice and returns
// the old contents. It wakes any goroutines blocked in bufferKeys.
func (s *ResettableKeystore) takeBuf() []mh.Multihash { _ = "STUB: not implemented"; return nil }

// bufEmpty reports whether the worker-buffered keys staging area is
// currently empty. Used by Phase A's ticker to skip the drainBuf round-trip
// (takeBuf channel swap + altDsBusy semaphore op) when there's no work.
func (s *ResettableKeystore) bufEmpty() bool { _ = "STUB: not implemented"; return false }

// altPutBlind writes keys to altDs without checking for prior existence.
// Used by Phase A (bulk). altSize is NOT updated here; Phase B's refreshSize
// establishes the authoritative count over the entire altDs. Duplicate Puts
// — within a single batch or across batches — are idempotent in pebble, so
// no per-call dedupe is performed. No per-call Sync; see ResetCids for the
// durability boundary.
func (s *ResettableKeystore) altPutBlind(ctx context.Context, keys []mh.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// altPutChecked writes keys to altDs after a Has check on each, and
// increments altSize for each unique addition. Used by Phase C (catch-up)
// and by opCleanup's final drain. No per-call Sync; Has-before-Put only
// needs Commit visibility, not Sync.
func (s *ResettableKeystore) altPutChecked(ctx context.Context, keys []mh.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// drainBuf takes the current buffer and writes it to altDs in batchSize chunks
// using the supplied put function.
func (s *ResettableKeystore) drainBuf(ctx context.Context, put func(context.Context, []mh.Multihash) error) error {
	_ = "STUB: not implemented"
	return nil
}

// withAltDs runs fn while holding the altDsBusy token. Returns ErrClosed
// if the worker has exited or ctx.Err() if the caller's context is done.
// The token is released even when fn returns an error.
func (s *ResettableKeystore) withAltDs(ctx context.Context, fn func() error) error {
	_ = "STUB: not implemented"
	return nil
}

// prepareAltDs sets up an empty alternate datastore before a reset.
// In factory mode it creates a fresh datastore. In shared-datastore mode
// it empties the existing one.
func (s *ResettableKeystore) prepareAltDs(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// Remove any stale data left by a prior crash or incomplete teardown.

// emptySharedAltDs deletes every key in the alternate namespace in
// shared-datastore mode by iterating the underlying datastore directly.
// This bypasses a quirk of namespace.Wrap's keytransform: ConvertKey
// returns the key unchanged when it already starts with the namespace
// prefix, so the round-trip iterate-then-delete misses any key whose
// keystore path collides with that prefix (e.g. with namespace "/0",
// keystore keys "/0/0/...").
//
// Only valid in shared-datastore mode, where metaDs is the un-wrapped
// underlying datastore that altDs is namespace.Wrap'd over. In factory
// mode altDs is a physically separate datastore and metaDs holds only
// the active-namespace marker, so this function must not be called —
// callers gate on s.createDs == nil.
func (s *ResettableKeystore) emptySharedAltDs(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// teardownAltDs cleans up the alternate datastore after a reset completes
// (or fails). In factory mode it closes and destroys the datastore, setting
// altDs to nil so no disk space is wasted between resets. In shared-datastore
// mode it empties the existing namespace.
func (s *ResettableKeystore) teardownAltDs(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// handleResetOp processes reset operations on the worker goroutine.
func (s *ResettableKeystore) handleResetOp(op resetOp) { _ = "STUB: not implemented"; return }

// Cleanup. The worker is the sole goroutine that writes to buf, and we
// are running on the worker now, so no new keys can arrive while this
// drain runs. We drain anything ResetCids' Phase C drain missed
// (writes that arrived between Phase C's takeBuf and opCleanup).
// withAltDs keeps the altDs serialisation invariant uniform: every
// altDs write goes through the altDsBusy token.

// Durability boundary: altDs must be on disk before the marker flips.

// Swap the active datastore.

// Toggle the active namespace index

// Persist the new active namespace

// Write the active namespace marker

// Sync to ensure marker is persisted

// Tear down the unused datastore (old active after swap, or partial
// alt on failure).

// ResetCids atomically replaces all stored keys with the CIDs received from
// keysChan. The operation is thread-safe and non-blocking for concurrent reads
// and writes against the primary namespace.
//
// During the reset:
//   - New keys from keysChan are written to an alternate storage location
//     without per-key Has checks (Phase A).
//   - Concurrent Puts go to an in-memory buffer; bufferKeys back-pressures
//     the caller if the buffer is full.
//   - refreshSize establishes the exact key count on the now-quiesced
//     alternate datastore (Phase B).
//   - Buffered keys are drained into the alternate datastore with
//     Has-before-Put so altSize is incremented exactly once per unique
//     addition (Phase C).
//   - opCleanup performs a final small drain (anything that arrived after
//     Phase C) and atomically swaps the datastores.
//
// Returns ErrResetInProgress if another reset operation is already running.
// The operation can be cancelled via context, which will clean up partial
// state.
func (s *ResettableKeystore) ResetCids(ctx context.Context, keysChan <-chan cid.Cid) error {
	_ = "STUB: not implemented"
	return nil
}

// Cancel altDs operations when the keystore is closed (s.done), so
// pebble calls that honor ctx return promptly and Close can acquire
// altDsBusy. The goroutine exits on the first of {s.done closed,
// user ctx done, ResetCids' defer running cancelCtx}; if it observes
// user cancellation before s.done it stops watching s.done — which is
// fine because the user-cancelled ctx will already unblock any altDs
// caller below.

// Wake any worker parked in bufferKeys: no further drain will
// arrive before opCleanup, and the worker must be free to receive
// it. Without this, a Phase-A ctx cancel with the buffer at
// capacity deadlocks (worker blocked, opCleanup send blocked).

// Cleanup before returning on success and failure.

// Worker is done; underlying datastore may already be closed,
// so we cannot run the swap. Close() handles altDs teardown.

// Phase A — bulk. Blind-write keysChan batches; periodically drain the
// worker buffer with blind writes too. No per-key Has check.
// A phaseADrainInterval ticker bounds buf growth when keysChan delivers
// too slowly to trigger drains via batch flushes.

// Off-worker fsync of the bulk write, so opCleanup's Sync (which runs
// on the worker) only has to flush Phase C's small drain.

// Phase B — refresh. altDs is naturally quiesced: the worker buffers,
// it doesn't write to altDs, and ResetCids is the only altDs writer.

// Phase C — catch-up. One Has-checked drain of whatever the worker
// buffered during Phase B (or between Phase A's final drain and now).
// opCleanup will drain any tail that arrives after this.

// Close shuts down the ResettableKeystore. It waits for the worker to exit
// and for any in-flight altDs write from ResetCids to finish before
// persisting state. In factory mode, the primary and (if mid-reset)
// alternate datastores are closed since they are owned by the keystore.
// The metaDs is not closed because it is owned by the caller.
func (s *ResettableKeystore) Close() (err error) { _ = "STUB: not implemented"; return nil }

// Already closed

// Wait for worker to exit (no new buffer appends after this).
// Wait for any in-flight altDs write from ResetCids to finish.
// We never release the token, so subsequent ResetCids callers fall
// through on <-s.done.

// In factory mode, defer closing owned datastores (primary and alt)
// so they are closed even if persistSize/Sync fails. The metaDs
// is not closed here because it is owned by the caller.

// altDs is nil between resets; only close if a reset was in
// progress when Close was called.

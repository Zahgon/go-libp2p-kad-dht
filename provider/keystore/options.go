package keystore

import (
	ds "github.com/ipfs/go-datastore"
	"github.com/libp2p/go-libp2p-kad-dht/provider/internal"
)

type config struct {
	prefixBits int
	batchSize  int
	loggerName string
}

// Option for configuring a Keystore.
type Option func(*config) error

const (
	DefaultBatchSize  = 1 << 14
	DefaultPrefixBits = 16
	DefaultLoggerName = internal.DefaultLoggerName
)

// getOpts creates a config and applies Options to it.
func getOpts(opts []Option) (config, error) { _ = "STUB: not implemented"; return *new(config), nil }

// WithPrefixBits sets how many bits from binary keys become individual path
// components in datastore keys. Higher values create deeper hierarchies but
// enable more granular prefix queries.
//
// Must be a multiple of 8 between 0 and 256 (inclusive) to align with byte
// boundaries.
func WithPrefixBits(prefixBits int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithBatchSize defines the maximal number of keys per batch when reading or
// writing to the datastore. It is typically used in Empty() and ResetCids().
func WithBatchSize(size int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithLoggerName sets the logger name for the keystore.
//
// Note: We want to use the same logger as the `SweepingProvider` in order to
// keep the number of loggers to monitor low and consistent. `SweepingProvider`
// needs to accept custom logger names, because multiple instances can exist
// concurrently, and we want to distinguish the log outputs. Hence, we may need
// to pass the logger name from outside.
func WithLoggerName(name string) Option { _ = "STUB: not implemented"; return *new(Option) }

// DefaultResetBufferCapacity is the default ceiling on the worker buffer
// that holds concurrent Put keys during a reset (~512K multihashes,
// ~20 MiB at ~40 B/key). See WithResetBufferCapacity for details.
const DefaultResetBufferCapacity = 1 << 19

// resettableKeystoreConfig holds resettable-specific fields and the base
// keystore config.
type resettableKeystoreConfig struct {
	config // base keystore config (prefixBits, batchSize, loggerName)

	resetBufCap int                               // ceiling on the worker buffer during a reset
	createDs    func(string) (ds.Batching, error) // factory to create per-namespace datastores
	destroyDs   func(string) error                // destroys a per-namespace datastore on disk
}

// ResettableKeystoreOption configures a ResettableKeystore.
type ResettableKeystoreOption func(*resettableKeystoreConfig) error

// KeystoreOption wraps base keystore Options for use with NewResettableKeystore.
func KeystoreOption(opts ...Option) ResettableKeystoreOption {
	_ = "STUB: not implemented"
	return *new(ResettableKeystoreOption)
}

// WithResetBufferCapacity sets the maximum number of multihashes the worker
// can stage in-memory for the alternate datastore during a reset. Bounds
// memory at roughly capacity × 40 B (32 B multihash + slice overhead).
//
// When the buffer is full, concurrent Puts back-pressure the worker until
// ResetCids drains it. A larger capacity absorbs longer Put bursts before
// back-pressure kicks in; a smaller one trades responsiveness for memory.
// Must be > 0. Default: DefaultResetBufferCapacity (~512K).
func WithResetBufferCapacity(capacity int) ResettableKeystoreOption {
	_ = "STUB: not implemented"
	return *new(ResettableKeystoreOption)
}

// WithDatastoreFactory configures the ResettableKeystore to use independent
// datastores per namespace. create produces a new datastore for a given
// namespace suffix ("0" or "1"), and destroy removes it entirely from disk
// (e.g. os.RemoveAll). The constructor calls create for the active data
// namespace only. The alternate datastore is created on demand when ResetCids
// is called and destroyed after the reset completes. This enables full disk
// reclamation because the old datastore is deleted from disk rather than
// emptied key-by-key.
//
// The meta datastore (for the active-namespace marker) is the positional
// datastore argument passed to NewResettableKeystore.
func WithDatastoreFactory(create func(string) (ds.Batching, error), destroy func(string) error) ResettableKeystoreOption {
	_ = "STUB: not implemented"
	return *new(ResettableKeystoreOption)
}

// getResettableOpts applies ResettableKeystoreOptions and returns the
// resulting configuration.
func getResettableOpts(opts []ResettableKeystoreOption) (resettableKeystoreConfig, error) {
	_ = "STUB: not implemented"
	return *new(resettableKeystoreConfig), nil
}

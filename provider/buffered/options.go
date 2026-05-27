// Package buffered provides a buffered provider implementation that queues operations
// and processes them in batches for improved performance.
package buffered

import (
	"time"

	"github.com/libp2p/go-libp2p-kad-dht/provider"
)

const (
	// DefaultDsName is the default datastore namespace for the buffered provider.
	DefaultDsName = "bprov" // for buffered provider
	// DefaultBatchSize is the default number of operations to process in a single batch.
	DefaultBatchSize = 1 << 10
	// DefaultIdleWriteTime is the default duration to wait before flushing pending operations.
	DefaultIdleWriteTime = time.Minute
	// DefaultLoggerName is the default logger name for the buffered provider. It
	// is recommended to use the same name as the underlying provider.
	DefaultLoggerName = provider.DefaultLoggerName
)

// config contains all options for the buffered provider.
type config struct {
	dsName        string
	loggerName    string
	batchSize     int
	idleWriteTime time.Duration
}

// Option is a function that configures the buffered provider.
type Option func(*config)

// getOpts creates a config and applies Options to it.
func getOpts(opts []Option) config { _ = "STUB: not implemented"; return *new(config) }

// WithDsName sets the datastore namespace for the buffered provider.
// If name is empty, the option is ignored.
func WithDsName(name string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithLoggerName sets the go-log logger name for the buffered provider.
func WithLoggerName(name string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithBatchSize sets the number of operations to process in a single batch.
// If n is zero or negative, the option is ignored.
func WithBatchSize(n int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithIdleWriteTime sets the duration to wait before flushing pending operations.
func WithIdleWriteTime(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

package connectivity

import (
	"time"
)

type config struct {
	startDisconnected bool

	onlineCheckInterval time.Duration // minimum check interval when online
	offlineDelay        time.Duration

	onOnline       func()
	onDisconnected func()
	onOffline      func()
}

type Option func(opt *config) error

// getOpts creates a config and applies Options to it.
func getOpts(opts []Option) (config, error) { _ = "STUB: not implemented"; return *new(config), nil }

// WithOnlineCheckInterval sets the minimum interval between online checks.
// This is used to throttle the number of connectivity checks when the node is
// online.
func WithOnlineCheckInterval(d time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithOfflineDelay(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithOnOnline(f func()) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithOnDisconnected(f func()) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithOnOffline(f func()) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithStartDisconnected() Option { _ = "STUB: not implemented"; return *new(Option) }

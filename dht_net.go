package dht

import (
	"time"

	"github.com/libp2p/go-libp2p/core/network"

	"github.com/libp2p/go-libp2p-kad-dht/internal/net"
)

var dhtStreamIdleTimeout = 1 * time.Minute

// ErrReadTimeout is an error that occurs when no message is read within the timeout period.
var ErrReadTimeout = net.ErrReadTimeout

// handleNewStream implements the network.StreamHandler
func (dht *IpfsDHT) handleNewStream(s network.Stream) { _ = "STUB: not implemented"; return }

// If we exited without error, close gracefully.

// otherwise, send an error.

// Returns true on orderly completion of writes (so we can Close the stream).
func (dht *IpfsDHT) handleNewMessage(s network.Stream) bool {
	_ = "STUB: not implemented"
	return false
}

// This string test is necessary because there isn't a single stream reset error
// instance	in use.

// store a new context to not pollute the parent dht.ctx

// send out response msg

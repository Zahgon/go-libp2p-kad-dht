// Package dual provides an implementation of a split or "dual" dht, where two parallel instances
// are maintained for the global internet and the local LAN respectively.
package dual

import (
	"context"

	"github.com/ipfs/go-cid"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p-kbucket/peerdiversity"
	"github.com/libp2p/go-libp2p-routing-helpers/tracing"
	ci "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/libp2p/go-libp2p/core/routing"
)

const (
	tracer   = tracing.Tracer("go-libp2p-kad-dht/dual")
	dualName = "Dual"
)

// DHT implements the routing interface to provide two concrete DHT implementations for use
// in IPFS that are used to support both global network users and disjoint LAN usecases.
type DHT struct {
	WAN *dht.IpfsDHT
	LAN *dht.IpfsDHT
}

// LanExtension is used to differentiate local protocol requests from those on the WAN DHT.
const LanExtension protocol.ID = "/lan"

// Assert that IPFS assumptions about interfaces aren't broken. These aren't a
// guarantee, but we can use them to aid refactoring.
var (
	_ routing.ContentRouting = (*DHT)(nil)
	_ routing.Routing        = (*DHT)(nil)
	_ routing.PeerRouting    = (*DHT)(nil)
	_ routing.PubKeyFetcher  = (*DHT)(nil)
	_ routing.ValueStore     = (*DHT)(nil)
)

type config struct {
	wan, lan []dht.Option
}

func (cfg *config) apply(opts ...Option) error { _ = "STUB: not implemented"; return nil }

// Option is an option used to configure the Dual DHT.
type Option func(*config) error

// WanDHTOption applies the given DHT options to the WAN DHT.
func WanDHTOption(opts ...dht.Option) Option { _ = "STUB: not implemented"; return *new(Option) }

// LanDHTOption applies the given DHT options to the LAN DHT.
func LanDHTOption(opts ...dht.Option) Option { _ = "STUB: not implemented"; return *new(Option) }

// DHTOption applies the given DHT options to both the WAN and the LAN DHTs.
func DHTOption(opts ...dht.Option) Option { _ = "STUB: not implemented"; return *new(Option) }

// New creates a new DualDHT instance. Options provided are forwarded on to the two concrete
// IpfsDHT internal constructions, modulo additional options used by the Dual DHT to enforce
// the LAN-vs-WAN distinction.
// Note: query or routing table functional options provided as arguments to this function
// will be overridden by this constructor.
func New(ctx context.Context, h host.Host, options ...Option) (*DHT, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// filter out all private addresses

// filter out localhost IP addresses

// Unless overridden by user supplied options, the LAN DHT should default
// to 'AutoServer' mode.

// Close closes the DHT context.
func (dht *DHT) Close() error { _ = "STUB: not implemented"; return nil }

// WANActive returns true when the WAN DHT is active (has peers).
func (dht *DHT) WANActive() bool { _ = "STUB: not implemented"; return false }

// Provide adds the given cid to the content routing system.
func (dht *DHT) Provide(ctx context.Context, key cid.Cid, announce bool) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// GetRoutingTableDiversityStats fetches the Routing Table Diversity Stats.
func (dht *DHT) GetRoutingTableDiversityStats() []peerdiversity.CplDiversityStats {
	_ = "STUB: not implemented"
	return nil
}

// FindProvidersAsync searches for peers who are able to provide a given key
func (dht *DHT) FindProvidersAsync(ctx context.Context, key cid.Cid, count int) (ch <-chan peer.AddrInfo) {
	_ = "STUB: not implemented"
	return nil
}

// Register for and merge query events if we care about them.

// already found

// FindPeer searches for a peer with given ID
// Note: with signed peer records, we can change this to short circuit once either DHT returns.
func (dht *DHT) FindPeer(ctx context.Context, pid peer.ID) (pi peer.AddrInfo, err error) {
	_ = "STUB: not implemented"
	return *new(peer.AddrInfo), nil
}

// Combine addresses. Try to avoid doing unnecessary work while we're at
// it. Note: We're ignoring the errors for now as many of our DHT
// commands can return both a result and an error.

// combine addresses

// If one of the commands succeeded, don't return an error.

// Otherwise, return what we have _and_ return the error.

func combineErrors(erra, errb error) error {
	_ = "STUB: not implemented"
	// if the errors are the same, just return one.
	return nil
}

// If one of the errors is a kb lookup failure (no peers in routing
// table), return the other.

// Bootstrap allows callers to hint to the routing system to get into a
// Boostrapped state and remain there.
func (dht *DHT) Bootstrap(ctx context.Context) (err error) { _ = "STUB: not implemented"; return nil }

// PutValue adds value corresponding to given Key.
func (dht *DHT) PutValue(ctx context.Context, key string, val []byte, opts ...routing.Option) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// GetValue searches for the value corresponding to given Key.
func (d *DHT) GetValue(ctx context.Context, key string, opts ...routing.Option) (result []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SearchValue searches for better values from this value
func (dht *DHT) SearchValue(ctx context.Context, key string, opts ...routing.Option) (ch <-chan []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetPublicKey returns the public key for the given peer.
func (dht *DHT) GetPublicKey(ctx context.Context, pid peer.ID) (ci.PubKey, error) {
	_ = "STUB: not implemented"
	return *new(ci.PubKey), nil
}

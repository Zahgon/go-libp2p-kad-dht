package dht

import (
	"net"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/google/gopacket/routing"

	ma "github.com/multiformats/go-multiaddr"

	dhtcfg "github.com/libp2p/go-libp2p-kad-dht/internal/config"
)

// QueryFilterFunc is a filter applied when considering peers to dial when querying
type QueryFilterFunc = dhtcfg.QueryFilterFunc

// RouteTableFilterFunc is a filter applied when considering connections to keep in
// the local route table.
type RouteTableFilterFunc = dhtcfg.RouteTableFilterFunc

var publicCIDR6 = "2000::/3"
var public6 *net.IPNet

func init() {
	_, public6, _ = net.ParseCIDR(publicCIDR6)
}

// isPublicAddr follows the logic of manet.IsPublicAddr, except it uses
// a stricter definition of "public" for ipv6: namely "is it in 2000::/3"?
func isPublicAddr(a ma.Multiaddr) bool { _ = "STUB: not implemented"; return false }

// isPrivateAddr follows the logic of manet.IsPrivateAddr, except that
// it uses a stricter definition of "public" for ipv6
func isPrivateAddr(a ma.Multiaddr) bool { _ = "STUB: not implemented"; return false }

// PublicQueryFilter returns true if the peer is suspected of being publicly accessible
func PublicQueryFilter(_ any, ai peer.AddrInfo) bool { _ = "STUB: not implemented"; return false }

type hasHost interface {
	Host() host.Host
}

var _ QueryFilterFunc = PublicQueryFilter

// PublicRoutingTableFilter allows a peer to be added to the routing table if the connections to that peer indicate
// that it is on a public network
func PublicRoutingTableFilter(dht any, p peer.ID) bool { _ = "STUB: not implemented"; return false }

// Do we have a public address for this peer?

var _ RouteTableFilterFunc = PublicRoutingTableFilter

// PrivateQueryFilter doens't currently restrict which peers we are willing to query from the local DHT.
func PrivateQueryFilter(_ any, ai peer.AddrInfo) bool { _ = "STUB: not implemented"; return false }

var _ QueryFilterFunc = PrivateQueryFilter

// We call this very frequently but routes can technically change at runtime.
// Cache it for two minutes.
const routerCacheTime = 2 * time.Minute

var routerCache struct {
	sync.RWMutex
	router  routing.Router
	expires time.Time
}

func getCachedRouter() routing.Router { _ = "STUB: not implemented"; return *new(routing.Router) }

// PrivateRoutingTableFilter allows a peer to be added to the routing table if the connections to that peer indicate
// that it is on a private network
func PrivateRoutingTableFilter(dht any, p peer.ID) bool { _ = "STUB: not implemented"; return false }

func privRTFilter(dht any, conns []network.Conn) bool { _ = "STUB: not implemented"; return false }

// if the ip is the same as one of the local host's public advertised IPs - then consider it local

// if there's no gateway - a direct host in the OS routing table - then consider it local
// This is relevant in particular to ipv6 networks where the addresses may all be public,
// but the nodes are aware of direct links between each other.

var _ RouteTableFilterFunc = PrivateRoutingTableFilter

func isEUI(ip net.IP) bool {
	_ = "STUB: not implemented"
	// per rfc 2373
	return false
}

func sameV6Net(a, b net.IP) bool {
	_ = "STUB: not implemented"
	//lint:ignore SA1021 We're comparing only parts of the IP address here.
	return false
}

//nolint

func isRelayAddr(a ma.Multiaddr) bool { _ = "STUB: not implemented"; return false }

func inAddrRange(ip net.IP, ipnets []*net.IPNet) bool { _ = "STUB: not implemented"; return false }

func hasValidConnectedness(host host.Host, id peer.ID) bool {
	_ = "STUB: not implemented"
	return false
}

package crawler

import (
	"context"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	ma "github.com/multiformats/go-multiaddr"

	logging "github.com/ipfs/go-log/v2"
	"github.com/libp2p/go-msgio/pbio"

	pb "github.com/libp2p/go-libp2p-kad-dht/pb"
)

var (
	logger = logging.Logger("dht-crawler")

	_ Crawler = (*DefaultCrawler)(nil)
)

type (
	// Crawler connects to hosts in the DHT to track routing tables of peers.
	Crawler interface {
		// Run crawls the DHT starting from the startingPeers, and calls either handleSuccess or handleFail depending on whether a peer was successfully contacted or not.
		Run(ctx context.Context, startingPeers []*peer.AddrInfo, handleSuccess HandleQueryResult, handleFail HandleQueryFail)
	}
	// DefaultCrawler provides a default implementation of Crawler.
	DefaultCrawler struct {
		parallelism    int
		connectTimeout time.Duration
		queryTimeout   time.Duration
		host           host.Host
		dhtRPC         *pb.ProtocolMessenger
	}
)

// NewDefaultCrawler creates a new DefaultCrawler
func NewDefaultCrawler(host host.Host, opts ...Option) (*DefaultCrawler, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// MessageSender handles sending wire protocol messages to a given peer
type messageSender struct {
	h         host.Host
	protocols []protocol.ID
	timeout   time.Duration
}

// SendRequest sends a peer a message and waits for its response
func (ms *messageSender) SendRequest(ctx context.Context, p peer.ID, pmes *pb.Message) (*pb.Message, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ctxReadMsg(ctx context.Context, rc pbio.ReadCloser, mes *pb.Message) error {
	_ = "STUB: not implemented"
	return nil
}

// SendMessage sends a peer a message without waiting on a response
func (ms *messageSender) SendMessage(ctx context.Context, p peer.ID, pmes *pb.Message) error {
	_ = "STUB: not implemented"
	return nil
}

// HandleQueryResult is a callback on successful peer query
type HandleQueryResult func(p peer.ID, rtPeers []*peer.AddrInfo)

// HandleQueryFail is a callback on failed peer query
type HandleQueryFail func(p peer.ID, err error)

type peerAddrs struct {
	peers map[peer.ID]map[string]ma.Multiaddr
	lk    *sync.RWMutex
}

func newPeerAddrs() peerAddrs { _ = "STUB: not implemented"; return *new(peerAddrs) }

func (ps peerAddrs) RemoveSourceAndAddPeers(source peer.ID, peers map[peer.ID][]ma.Multiaddr) {
	_ = "STUB: not implemented"
	return
}

// remove source from peerstore

// add peers to peerstore

func (ps peerAddrs) addAddrsNoLock(peers map[peer.ID][]ma.Multiaddr) {
	_ = "STUB: not implemented"
	return
}

func (ps peerAddrs) addPeerAddrsNoLock(p peer.ID, addrs []ma.Multiaddr) {
	_ = "STUB: not implemented"
	return
}

func (ps peerAddrs) PeerInfo(p peer.ID) peer.AddrInfo {
	_ = "STUB: not implemented"
	return *new(peer.AddrInfo)
}

// Run crawls dht peers from an initial seed of `startingPeers`
func (c *DefaultCrawler) Run(ctx context.Context, startingPeers []*peer.AddrInfo, handleSuccess HandleQueryResult, handleFail HandleQueryFail) {
	_ = "STUB: not implemented"
	return
}

// Start worker goroutines

// do not defer, cleanup after each job

type queryResult struct {
	peer peer.ID
	data map[peer.ID]*peer.AddrInfo
	err  error
}

func (c *DefaultCrawler) queryPeer(ctx context.Context, nextPeer peer.AddrInfo) *queryResult {
	_ = "STUB: not implemented"
	return nil
}

package dht

import (
	"context"

	"github.com/libp2p/go-libp2p/core/peer"
)

// GetClosestPeers is a Kademlia 'node lookup' operation. Returns a slice of
// the K closest peers to the given key.
//
// If the context is canceled, this function will return the context error
// along with the closest K peers it has found so far.
func (dht *IpfsDHT) GetClosestPeers(ctx context.Context, key string) ([]peer.ID, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// TODO: I can break the interface! return []peer.ID

// tracking lookup results for network size estimator

// Don't warn if we have a wrong number of peers and the routing table is
// small because the network may simply not have enough peers.

// Reset the refresh timer for this key's bucket since we've just
// successfully interacted with the closest peers to key

// pmGetClosestPeers is the protocol messenger version of the GetClosestPeer queryFn.
func (dht *IpfsDHT) pmGetClosestPeers(key string) queryFn {
	_ = "STUB: not implemented"
	return *new(queryFn)
}

// For DHT query command

// For DHT query command

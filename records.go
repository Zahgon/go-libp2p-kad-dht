package dht

import (
	"context"

	ci "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
)

type pubkrs struct {
	pubk ci.PubKey
	err  error
}

// GetPublicKey gets the public key when given a Peer ID. It will extract from
// the Peer ID if inlined or ask the node it belongs to or ask the DHT.
func (dht *IpfsDHT) GetPublicKey(ctx context.Context, p peer.ID) (ci.PubKey, error) {
	_ = "STUB: not implemented"
	return *new(ci.PubKey), nil
}

// Check locally. Will also try to extract the public key from the peer
// ID itself if possible (if inlined).

// Try getting the public key both directly from the node it identifies
// and from the DHT, in parallel

// Note that the number of open connections is capped by the dial
// limiter, so there is a chance that getPublicKeyFromDHT(), which
// potentially opens a lot of connections, will block
// getPublicKeyFromNode() from getting a connection.
// Currently this doesn't seem to cause an issue so leaving as is
// for now.

// Wait for one of the two go routines to return
// a public key (or for both to error out)

// Found the public key

// Both go routines failed to find a public key

func (dht *IpfsDHT) getPublicKeyFromDHT(ctx context.Context, p peer.ID) (ci.PubKey, error) {
	_ = "STUB: not implemented"
	// Only retrieve one value, because the public key is immutable
	// so there's no need to retrieve multiple versions
	return *new(ci.PubKey), nil
}

// Note: No need to check that public key hash matches peer ID
// because this is done by GetValues()

func (dht *IpfsDHT) getPublicKeyFromNode(ctx context.Context, p peer.ID) (ci.PubKey, error) {
	_ = "STUB: not implemented"
	// check locally, just in case...
	return *new(ci.PubKey), nil
}

// Get the key from the node itself

// node doesn't have key :(

// Make sure the public key matches the peer ID

package dht

import (
	"context"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/routing"

	"github.com/ipfs/go-cid"
	kb "github.com/libp2p/go-libp2p-kbucket"
	"github.com/multiformats/go-multihash"
)

// This file implements the Routing interface for the IpfsDHT struct.

// putOperationTimeout is the per-peer timeout for PUT_VALUE and ADD_PROVIDER operations.
const putOperationTimeout = 30 * time.Second

// Basic Put/Get

// PutValue adds value corresponding to given Key.
// This is the top level "Store" operation of the DHT
func (dht *IpfsDHT) PutValue(ctx context.Context, key string, value []byte, opts ...routing.Option) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// don't even allow local users to put bad values.

// Means something is wrong with the datastore.

// Check if we have an old value that's not the same as the new one.

// Check to see if the new one is better.

// recvdVal stores a value and the peer from which we got the value.
type recvdVal struct {
	Val  []byte
	From peer.ID
}

// GetValue searches for the value corresponding to given Key.
func (dht *IpfsDHT) GetValue(ctx context.Context, key string, opts ...routing.Option) (result []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// apply defaultQuorum if relevant

// SearchValue searches for the value corresponding to given Key and streams the results.
func (dht *IpfsDHT) SearchValue(ctx context.Context, key string, opts ...routing.Option) (ch <-chan []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (dht *IpfsDHT) searchValueQuorum(ctx context.Context, key string, valCh <-chan recvdVal, stopCh chan struct{},
	out chan<- []byte, nvals int,
) ([]byte, map[peer.ID]struct{}, bool) {
	_ = "STUB: not implemented"
	return nil, nil, false
}

func (dht *IpfsDHT) processValues(ctx context.Context, key string, vals <-chan recvdVal,
	newVal func(ctx context.Context, v recvdVal, better bool) bool,
) (best []byte, peersWithBest map[peer.ID]struct{}, aborted bool) {
	_ = "STUB: not implemented"
	return nil, nil, false
}

// Select best value

func (dht *IpfsDHT) updatePeerValues(ctx context.Context, key string, val []byte, peers []peer.ID) {
	_ = "STUB: not implemented"
	return
}

// TODO: Is this possible?

func (dht *IpfsDHT) getValues(ctx context.Context, key string, stopQuery chan struct{}) (<-chan recvdVal, <-chan *lookupWithFollowupResult) {
	_ = "STUB: not implemented"
	return nil, nil
}

// For DHT query command

// For DHT query command

// make sure record is valid

// the record is present and valid, send it out for processing

func (dht *IpfsDHT) refreshRTIfNoShortcut(key kb.ID, lookupRes *lookupWithFollowupResult) {
	_ = "STUB: not implemented"
	return

	// refresh the cpl for this key as the query was successful
}

// Provider abstraction for indirect stores.
// Some DHTs store values directly, while an indirect store stores pointers to
// locations of the value, similarly to Coral and Mainline DHT.

// Provide makes this node announce that it can provide a value for the given key
func (dht *IpfsDHT) Provide(ctx context.Context, key cid.Cid, brdcst bool) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// add self locally

func (dht *IpfsDHT) classicProvide(ctx context.Context, keyMH multihash.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// timed out

// Reserve 10% for the final put.

// Otherwise, reserve a second (we'll already be
// connected so this should be fast).

// If the _inner_ deadline has been exceeded but the _outer_
// context is still fine, provide the value to the closest peers
// we managed to find, even if they're not the _actual_ closest peers.

// FindProviders searches until the context expires.
func (dht *IpfsDHT) FindProviders(ctx context.Context, c cid.Cid) ([]peer.AddrInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FindProvidersAsync is the same thing as FindProviders, but returns a channel.
// Peers will be returned on the channel as soon as they are found, even before
// the search query completes. If count is zero then the query will run until it
// completes. Note: not reading from the returned channel may block the query
// from progressing.
func (dht *IpfsDHT) FindProvidersAsync(ctx context.Context, key cid.Cid, count int) (ch <-chan peer.AddrInfo) {
	_ = "STUB: not implemented"
	return nil
}

func (dht *IpfsDHT) findProvidersAsyncRoutine(ctx context.Context, key multihash.Multihash, count int, peerOut chan peer.AddrInfo) {
	_ = "STUB: not implemented"
	// use a span here because unlike tracer.FindProvidersAsync we know who told us about it and that intresting to log.
	return
}

// NOTE: Assuming that this list of peers is unique

// Add tracing event for finding a provider

// If we have enough peers locally, don't bother with remote RPC
// TODO: is this a DOS vector?

// For DHT query command

// Add unique providers from request, up to 'count'

// Give closer peers back to the query to be queried

// FindPeer searches for a peer with given ID.
func (dht *IpfsDHT) FindPeer(ctx context.Context, id peer.ID) (pi peer.AddrInfo, err error) {
	_ = "STUB: not implemented"
	return *new(peer.AddrInfo), nil
}

// Check if were already connected to them

// For DHT query command

// For DHT query command

// Note: we consider PeerUnreachable to be a valid state because the peer may not support the DHT protocol
// and therefore the peer would fail the query. The fact that a peer that is returned can be a non-DHT
// server peer and is not identified as such is a bug.

// Return peer information if we tried to dial the peer during the query or we are (or recently were) connected
// to the peer.

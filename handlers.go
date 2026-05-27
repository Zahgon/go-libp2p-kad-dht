package dht

import (
	"context"

	"github.com/libp2p/go-libp2p/core/peer"

	ds "github.com/ipfs/go-datastore"
	pb "github.com/libp2p/go-libp2p-kad-dht/pb"
	recpb "github.com/libp2p/go-libp2p-record/pb"
)

// dhthandler specifies the signature of functions that handle DHT messages.
type dhtHandler func(context.Context, peer.ID, *pb.Message) (*pb.Message, error)

func (dht *IpfsDHT) handlerForMsgType(t pb.Message_MessageType) dhtHandler {
	_ = "STUB: not implemented"
	return *new(dhtHandler)
}

func (dht *IpfsDHT) handleGetValue(ctx context.Context, p peer.ID, pmes *pb.Message) (_ *pb.Message, err error) {
	_ = "STUB: not implemented"
	// first, is there even a key?
	return nil, nil
}

// setup response

// Find closest peer on given cluster to desired key and reply with that info

func (dht *IpfsDHT) checkLocalDatastore(ctx context.Context, k []byte) (*recpb.Record, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if we got an unexpected error, bail.

// if we have the value, send it back

// NOTE: We do not verify the record here beyond checking these timestamps.
// we put the burden of checking the records on the requester as checking a record
// may be computationally expensive

// can treat this as not having the record at all

// Cleans the record (to avoid storing arbitrary data).
func cleanRecord(rec *recpb.Record) { _ = "STUB: not implemented"; return }

// Store a value in this peer local storage
func (dht *IpfsDHT) handlePutValue(ctx context.Context, p peer.ID, pmes *pb.Message) (_ *pb.Message, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Make sure the record is valid (not expired, valid signature etc)

// fetch the striped lock for this key

// Make sure the new record is "better" than the record we have locally.
// This prevents a record with for example a lower sequence number from
// overwriting a record with a higher sequence number.

// record the time we receive every record

// returns nil, nil when either nothing is found or the value found doesn't properly validate.
// returns nil, some_error when there's a *datastore* error (i.e., something goes very wrong)
func (dht *IpfsDHT) getRecordFromDatastore(ctx context.Context, dskey ds.Key) (*recpb.Record, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Bad data in datastore, log it but don't return an error, we'll just overwrite it

// Invalid record in datastore, probably expired but don't return an error,
// we'll just overwrite it

func (dht *IpfsDHT) handlePing(_ context.Context, p peer.ID, pmes *pb.Message) (*pb.Message, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (dht *IpfsDHT) handleFindPeer(ctx context.Context, from peer.ID, pmes *pb.Message) (_ *pb.Message, _err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Prepend targetPid to the front of the list if not already present.
// targetPid is always the closest key to itself.
//
// Per IPFS Kademlia DHT spec: FIND_PEER has a special exception where the
// target peer MUST be included in the response (if present in peerstore),
// even if it is self, the requester, or not a DHT server. This allows peers
// to discover multiaddresses for any peer, not just DHT servers.

// possibly an over-allocation but this array is temporary anyways.

func (dht *IpfsDHT) handleGetProviders(ctx context.Context, p peer.ID, pmes *pb.Message) (_ *pb.Message, _err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// setup providers

// Also send closest dht servers we know about.

func (dht *IpfsDHT) handleAddProvider(ctx context.Context, p peer.ID, pmes *pb.Message) (_ *pb.Message, _err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// add provider should use the address given in the message

// we should ignore this provider record! not from originator.
// (we should sign them and check signature later...)

// We run the addrs filter after checking for the length, this allows
// transient nodes with varying /p2p-circuit addresses to still have their
// announcement go through.

func convertToDsKey(s []byte) ds.Key { _ = "STUB: not implemented"; return *new(ds.Key) }

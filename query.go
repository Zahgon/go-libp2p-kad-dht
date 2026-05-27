package dht

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/google/uuid"
	"github.com/libp2p/go-libp2p-kad-dht/qpeerset"
)

// ErrNoPeersQueried is returned when we failed to connect to any peers.
var ErrNoPeersQueried = errors.New("failed to query any peers")

// queryFn runs once per peer visited in a DHT lookup. The returned
// slice is the "heard" set the worker follows up on, and is commonly
// also published via routing.QueryEvent.Responses.
//
// The returned slice and the AddrInfo values it points at are
// read-only: mutating them (e.g. appending to AddrInfo.Addrs) races
// with any RegisterForQueryEvents consumer reading the published
// event.
type queryFn func(context.Context, peer.ID) ([]*peer.AddrInfo, error)

// stopFn decides whether a lookup has collected enough results and
// can terminate early.
type stopFn func(*qpeerset.QueryPeerset) bool

// query represents a single DHT query.
type query struct {
	// unique identifier for the lookup instance
	id uuid.UUID

	// target key for the lookup
	key string

	// the query context.
	ctx context.Context

	dht *IpfsDHT

	// seedPeers is the set of peers that seed the query
	seedPeers []peer.ID

	// If non-zero, define how many closer peers from the same IP block are
	// allowed to be returned in a response. if response contains more than
	// maxPeersPerIPGroup peers from the same IP block, all peers from that IP
	// block are dropped
	maxPeersPerIPGroup int

	// peerTimes contains the duration of each successful query to a peer
	peerTimes map[peer.ID]time.Duration

	// queryPeers is the set of peers known by this query and their respective states.
	queryPeers *qpeerset.QueryPeerset

	// terminated is set when the first worker thread encounters the termination condition.
	// Its role is to make sure that once termination is determined, it is sticky.
	terminated bool

	// waitGroup ensures lookup does not end until all query goroutines complete.
	waitGroup sync.WaitGroup

	// the function that will be used to query a single peer.
	queryFn queryFn

	// stopFn is used to determine if we should stop the WHOLE disjoint query.
	stopFn stopFn
}

type lookupWithFollowupResult struct {
	peers   []peer.ID            // the top K not unreachable peers at the end of the query
	state   []qpeerset.PeerState // the peer states at the end of the query of the peers slice (not closest)
	closest []peer.ID            // the top K peers at the end of the query

	// indicates that neither the lookup nor the followup has been prematurely terminated by an external condition such
	// as context cancellation or the stop function being called.
	completed bool
}

// runLookupWithFollowup executes the lookup on the target using the given query function and stopping when either the
// context is cancelled or the stop function returns true. Note: if the stop function is not sticky, i.e. it does not
// return true every time after the first time it returns true, it is not guaranteed to cause a stop to occur just
// because it momentarily returns true.
//
// After the lookup is complete the query function is run (unless stopped) against all of the top K peers from the
// lookup that have not already been successfully queried.
func (dht *IpfsDHT) runLookupWithFollowup(ctx context.Context, target string, queryFn queryFn, stopFn stopFn) (*lookupWithFollowupResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// run the query

// query all of the top K peers we've either Heard about or have outstanding queries we're Waiting on.
// This ensures that all of the top K results have been queried which adds to resiliency against churn for query
// functions that carry state (e.g. FindProviders and GetValue) as well as establish connections that are needed
// by stateless query functions (e.g. GetClosestPeers and therefore Provide and PutValue)

// return if the lookup has been externally stopped

// wait for all queries to complete before returning, aborting ongoing queries if we've been externally stopped

func (dht *IpfsDHT) runQuery(ctx context.Context, target string, queryFn queryFn, stopFn stopFn) (*lookupWithFollowupResult, *qpeerset.QueryPeerset, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// pick the K closest peers to the key in our Routing table.

// if the DHT has a diversity filter, reuse the maxForTable value to drop
// responses from peers providing too many closer peers in the same IP block

// run the query

func (q *query) recordPeerIsValuable(p peer.ID) { _ = "STUB: not implemented"; return }

// not in routing table

func (q *query) recordValuablePeers() {
	_ = "STUB: not implemented"
	// Valuable peers algorithm:
	// Label the seed peer that responded to a query in the shortest amount of time as the "most valuable peer" (MVP)
	// Each seed peer that responded to a query within some range (i.e. 2x) of the MVP's time is a valuable peer
	// Mark the MVP and all the other valuable peers as valuable
	return
}

// constructLookupResult takes the query information and uses it to construct the lookup result
func (q *query) constructLookupResult() *lookupWithFollowupResult {
	_ = "STUB: not implemented"
	// Lookup and starvation are both valid ways for a lookup to complete.
	// (Starvation does not imply failure.) Lookup termination (as defined in
	// isLookupTermination) is not possible in small networks. Starvation is a
	// successful query termination in small networks.
	return nil
}

// extract the top K not unreachable peers

// get the top K overall peers (including unreachable)

// return the top K not unreachable peers as well as their states at the end of the query

type queryUpdate struct {
	cause       peer.ID
	queried     []peer.ID
	heard       []peer.ID
	unreachable []peer.ID

	queryDuration time.Duration
}

func (q *query) run() { _ = "STUB: not implemented"; return }

// return only once all outstanding queries have completed.

// calculate the maximum number of queries we could be spawning.
// Note: NumWaiting will be updated in spawnQuery

// termination is triggered on end-of-lookup conditions or starvation of unused peers
// it also returns the peers we should query next for a maximum of `maxNumQueriesToSpawn` peers.

// try spawning the queries, if there are no available peers to query then we won't spawn them

// spawnQuery starts one query, if an available heard peer is found
func (q *query) spawnQuery(ctx context.Context, cause peer.ID, queryPeer peer.ID, ch chan<- *queryUpdate) {
	_ = "STUB: not implemented"
	return
}

// heard
// waiting
// queried
// unreachable

func (q *query) isReadyToTerminate(nPeersToQuery int) (bool, LookupTerminationReason, []peer.ID) {
	_ = "STUB: not implemented"
	// give the application logic a chance to terminate
	return false, *new(LookupTerminationReason), nil
}

// The peers we query next should be ones that we have only Heard about.

// From the set of all nodes that are not unreachable,
// if the closest beta nodes are all queried, the lookup can terminate.
func (q *query) isLookupTermination() bool { _ = "STUB: not implemented"; return false }

func (q *query) isStarvationTermination() bool { _ = "STUB: not implemented"; return false }

func (q *query) terminate(ctx context.Context, cancel context.CancelFunc, reason LookupTerminationReason) {
	_ = "STUB: not implemented"
	return
}

// abort outstanding queries

// queryPeer queries a single peer and reports its findings on the channel.
// queryPeer does not access the query state in queryPeers!
func (q *query) queryPeer(ctx context.Context, ch chan<- *queryUpdate, p peer.ID) {
	_ = "STUB: not implemented"
	return
}

// dial the peer

// remove the peer if there was a dial failure..but not because of a context cancellation

// send query RPC to the remote peer

// query successful, try to add to RT

// process new peers

// don't add self.

// A RegisterForQueryEvents consumer may be reading next.Addrs
// right now: the same *peer.AddrInfo is published on
// routing.QueryEvent.Responses. Don't use append:
//   - with spare capacity, append writes into next.Addrs's
//     backing array, which the consumer still holds.
//   - writing the result back to next.Addrs races on the slice
//     header (three words, torn read/write).
// slices.Concat always allocates a fresh backing array, so our
// addrs don't share memory with the consumer's view.

// add their addresses to the dialer's peerstore
//
// add the next peer to the query if matches the query target even if it would otherwise fail the query filter
// TODO: this behavior is really specific to how FindPeer works and not GetClosestPeers or any other function

func (q *query) updateState(ctx context.Context, up *queryUpdate) {
	_ = "STUB: not implemented"
	return
}

// heard
// waiting
// queried
// unreachable

// don't add self.

// don't add self.

// don't add self.

func (dht *IpfsDHT) dialPeer(ctx context.Context, p peer.ID) error {
	_ = "STUB: not implemented"
	return nil
}

// short-circuit if we're already connected.

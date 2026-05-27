package dht

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/libp2p/go-libp2p-kad-dht/qpeerset"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multihash"
	ks "github.com/whyrusleeping/go-keyspace"
)

const (
	// optProvIndividualThresholdCertainty describes how sure we want to be that an individual peer that
	// we find during walking the DHT actually belongs to the k-closest peers based on the current network size
	// estimation.
	optProvIndividualThresholdCertainty = 0.9

	// optProvSetThresholdStrictness describes the probability that the set of closest peers is actually further
	// away then the calculated set threshold. Put differently, what is the probability that we are too strict and
	// don't terminate the process early because we can't find any closer peers.
	optProvSetThresholdStrictness = 0.1

	// optProvReturnRatio corresponds to how many ADD_PROVIDER RPCs must have completed (regardless of success)
	// before we return to the user. The ratio of 0.75 equals 15 RPC as it is based on the Kademlia bucket size.
	optProvReturnRatio = 0.75
)

type addProviderRPCState int

const (
	scheduled addProviderRPCState = iota + 1
	success
	failure
)

type optimisticState struct {
	// context for all ADD_PROVIDER RPCs
	putCtx context.Context

	// reference to the DHT
	dht *IpfsDHT

	// the most recent network size estimation
	networkSize int32

	// a channel indicating when an ADD_PROVIDER RPC completed (successful or not)
	doneChan chan struct{}

	// tracks which peers we have stored the provider records with
	peerStatesLk sync.RWMutex
	peerStates   map[peer.ID]addProviderRPCState

	// the key to provide
	key string

	// the key to provide transformed into the Kademlia key space
	ksKey ks.Key

	// distance threshold for individual peers. If peers are closer than this number we store
	// the provider records right away.
	individualThreshold float64

	// distance threshold for the set of bucketSize closest peers. If the average distance of the bucketSize
	// closest peers is below this number we stop the DHT walk and store the remaining provider records.
	// "remaining" because we have likely already stored some on peers that were below the individualThreshold.
	setThreshold float64

	// number of completed (regardless of success) ADD_PROVIDER RPCs before we return control back to the user.
	returnThreshold int

	// putProvDone counts the ADD_PROVIDER RPCs that have completed (successful and unsuccessful)
	putProvDone atomic.Int32
}

func (dht *IpfsDHT) newOptimisticState(ctx context.Context, key string) (*optimisticState, error) {
	_ = "STUB: not implemented"
	// get network size and err out if there is no reasonable estimate
	return nil, nil
}

// buffered channel to not miss events

func (dht *IpfsDHT) optimisticProvide(outerCtx context.Context, keyMH multihash.Multihash) error {
	_ = "STUB: not implemented"
	return nil
}

// use dht.ctx for all putProvider operations.
// We don't want to give the outer context to the put operations as we return early before all
// put operations have finished to avoid the long tail of the latency distribution. If we
// provided the outer context the put operations may be cancelled depending on what happens
// with the context on the user side.

// initialize context that finishes when this function returns

// If the outer context gets cancelled while we're still in this function. We stop all
// pending put operations.

// We have returned from this function. Ignore cancellations of the outer context and continue
// with the remaining put operations.

// Store the provider records with all the closest peers we haven't already contacted/scheduled interaction with.

// wait until a threshold number of RPCs have completed

// likely the "completed" field is false but that's not a given

// tracking lookup results for network size estimator as "completed" is true

// Don't warn if we have a wrong number of peers and the routing table is
// small because the network may simply not have enough peers.

// refresh the cpl for this key as the query was successful

func (os *optimisticState) stopFn(qps *qpeerset.QueryPeerset) bool {
	_ = "STUB: not implemented"
	return false
}

// get currently known closest peers and check if any of them is already very close.
// If so -> store provider records straight away.

// calculate distance of peer p to the target key

// Check if we have already scheduled interaction or have actually interacted with that peer

// Check if peer is close enough to store the provider record with

// peer is indeed very close already -> store the provider record directly with it!

// keep track that we've scheduled storing a provider record with that peer

// count number of peers we have scheduled to contact or have already successfully contacted via the above method

// if we have already contacted/scheduled the RPC for more than bucketSize peers stop the procedure

// calculate average distance of the set of closest peers

// if the average is below the set threshold stop the procedure

func (os *optimisticState) putProviderRecord(pid peer.ID) { _ = "STUB: not implemented"; return }

// indicate that this ADD_PROVIDER RPC has completed

// waitForRPCs waits for a subset of ADD_PROVIDER RPCs to complete and then acquire a lease on
// a bound channel to return early back to the user and prevent unbound asynchronicity. If
// there are already too many requests in-flight we are just waiting for our current set to
// finish.
func (os *optimisticState) waitForRPCs() { _ = "STUB: not implemented"; return }

// returnThreshold can't be larger than the total number issued RPCs

// Wait until returnThreshold ADD_PROVIDER RPCs have returned

// At this point only a subset of all ADD_PROVIDER RPCs have completed.
// We want to give control back to the user as soon as possible because
// it is highly likely that at least one of the remaining RPCs will time
// out and thus slow down the whole processes. The provider records will
// already be available with less than the total number of RPCs having
// finished. This has been investigated here:
// https://github.com/protocol/network-measurements/blob/master/results/rfm17-provider-record-liveness.md

// For the remaining ADD_PROVIDER RPCs try to acquire a lease on the optProvJobsPool channel.
// If that worked we need to consume the doneChan and release the acquired lease on the
// optProvJobsPool channel.

// We were able to acquire a lease on the optProvJobsPool channel.
// Consume doneChan to release the acquired lease again.

// We were not able to acquire a lease but an ADD_PROVIDER RPC resolved.

func (os *optimisticState) consumeDoneChan(until int) {
	_ = "STUB: not implemented"
	// Wait for an RPC to finish
	return
}

// Release acquired lease for other's to get a spot

// If all RPCs have finished, close the channel.

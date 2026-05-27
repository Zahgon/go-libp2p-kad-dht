package netsize

import (
	"errors"
	"math/big"
	"strings"
	"sync"
	"time"

	logging "github.com/ipfs/go-log/v2"
	kbucket "github.com/libp2p/go-libp2p-kbucket"
	"github.com/libp2p/go-libp2p/core/peer"
	ks "github.com/whyrusleeping/go-keyspace"
)

// invalidEstimate indicates that we currently have no valid estimate cached.
const invalidEstimate int32 = -1

var (
	ErrNotEnoughData   = errors.New("not enough data")
	ErrWrongNumOfPeers = errors.New("expected bucket size number of peers")
)

var (
	logger                   = logging.Logger("dht/netsize")
	MaxMeasurementAge        = 2 * time.Hour
	MinMeasurementsThreshold = 5
	MaxMeasurementsThreshold = 150
	keyspaceMaxInt, _        = new(big.Int).SetString(strings.Repeat("1", 256), 2)
	keyspaceMaxFloat         = new(big.Float).SetInt(keyspaceMaxInt)
)

type Estimator struct {
	localID    kbucket.ID
	rt         *kbucket.RoutingTable
	bucketSize int

	measurementsLk sync.RWMutex
	measurements   map[int][]measurement

	netSizeCache int32
}

func NewEstimator(localID peer.ID, rt *kbucket.RoutingTable, bucketSize int) *Estimator {
	_ = "STUB: not implemented"
	// initialize map to hold measurement observations
	return nil
}

// NormedDistance calculates the normed XOR distance of the given keys (from 0 to 1).
func NormedDistance(p peer.ID, k ks.Key) float64 { _ = "STUB: not implemented"; return 0 }

type measurement struct {
	distance  float64
	weight    float64
	timestamp time.Time
}

// Track tracks the list of peers for the given key to incorporate in the next network size estimate.
// key is expected **NOT** to be in the kademlia keyspace and peers is expected to be a sorted list of
// the closest peers to the given key (the closest first).
// This function expects peers to have the same length as the routing table bucket size. It also
// strips old and limits the number of data points (favouring new).
func (e *Estimator) Track(key string, peers []peer.ID) error { _ = "STUB: not implemented"; return nil }

// sanity check

// invalidate cache

// Calculate weight for the peer distances.

// Map given key to the Kademlia key space (hash it)

// the maximum age timestamp of the measurement data points

// Construct measurement struct

// find the smallest index of a measurement that is still in the allowed time window
// all measurements with a lower index should be discarded as they are too old

// if measurements are outside the allowed time window remove them.
// idx == n - there is no measurement in the allowed time window -> reset slice
// idx == 0 - the normal case where we only have valid entries
// idx != 0 - there is a mix of valid and obsolete entries

// if the number of data points exceed the max threshold, strip oldest measurement data points.

// NetworkSize instructs the Estimator to calculate the current network size estimate.
func (e *Estimator) NetworkSize() (int32, error) {
	_ = "STUB: not implemented"
	// return cached calculation lock-free (fast path)
	return 0, nil
}

// Check a second time. This is needed because we maybe had to wait on another goroutine doing the computation.
// Then the computation was just finished by the other goroutine, and we don't need to redo it.

// remove obsolete data points

// initialize slices for linear fit

// If we don't have enough data to reasonably calculate the network size, return early

// Calculate Average Distance

// Calculate standard deviation

// Track calculations

// Calculate linear regression (assumes the line goes through the origin)

// calculate final network size

// cache network size estimation

// calcWeight weighs data points exponentially less if they fall into a non-full bucket.
// It weighs distance estimates based on their CPLs and bucket levels.
// Bucket Level: 20 -> 1/2^0 -> weight: 1
// Bucket Level: 17 -> 1/2^3 -> weight: 1/8
// Bucket Level: 10 -> 1/2^10 -> weight: 1/1024
//
// It can happen that the routing table doesn't have a full bucket, but we are tracking here
// a list of peers that would theoretically have been suitable for that bucket. Let's imagine
// there are only 13 peers in bucket 3 although there is space for 20. Now, the Track function
// gets a peers list (len 20) where all peers fall into bucket 3. The weight of this set of peers
// should be 1 instead of 1/2^7.
// I actually thought this cannot happen as peers would have been added to the routing table before
// the Track function gets called. But they seem sometimes not to be added.
func (e *Estimator) calcWeight(key string, peers []peer.ID) float64 {
	_ = "STUB: not implemented"
	return 0
}

// routing table doesn't have a full bucket. Check how many peers would fit into that bucket

// garbageCollect removes all measurements from the list that fell out of the measurement time window.
func (e *Estimator) garbageCollect() { _ = "STUB: not implemented"; return }

// the maximum age timestamp of the measurement data points

// find the smallest index of a measurement that is still in the allowed time window
// all measurements with a lower index should be discarded as they are too old

// if measurements are outside the allowed time window remove them.
// idx == n - there is no measurement in the allowed time window -> reset slice
// idx == 0 - the normal case where we only have valid entries
// idx != 0 - there is a mix of valid and obsolete entries

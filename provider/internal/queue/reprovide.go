package queue

import (
	"sync"

	"github.com/ipfs/go-libdht/kad/key/bitstr"
)

// ReprovideQueue is a thread-safe queue storing non-overlapping, unique
// kademlia keyspace prefixes in the order they were enqueued.
type ReprovideQueue struct {
	mu    sync.Mutex
	queue prefixQueue
}

// NewReprovideQueue creates a new ReprovideQueue instance.
func NewReprovideQueue() *ReprovideQueue { _ = "STUB: not implemented"; return nil }

// Enqueue adds the supplied prefix to the queue.
//
// If the prefix is already in the queue, this is a no-op.
//
// If the queue contains superstrings of the supplied prefix, insert the
// supplied prefix at the position of the first superstring in the queue, and
// remove all superstrings from the queue. The prefixes are consolidated around
// the shortest prefix.
func (q *ReprovideQueue) Enqueue(prefixes ...bitstr.Key) { _ = "STUB: not implemented"; return }

// Dequeue removes and returns the first prefix from the queue.
func (q *ReprovideQueue) Dequeue() (bitstr.Key, bool) {
	_ = "STUB: not implemented"
	return *new(bitstr.Key), false
}

// Remove removes a prefix or all its superstrings from the queue, if any.
func (q *ReprovideQueue) Remove(prefix bitstr.Key) bool { _ = "STUB: not implemented"; return false }

// IsEmpty returns true if the queue is empty.
func (q *ReprovideQueue) IsEmpty() bool { _ = "STUB: not implemented"; return false }

// Size returns the number of prefixes currently in the queue.
func (q *ReprovideQueue) Size() int { _ = "STUB: not implemented"; return 0 }

// Clear removes all prefixes from the queue and returns the number of removed
// prefixes.
func (q *ReprovideQueue) Clear() int { _ = "STUB: not implemented"; return 0 }

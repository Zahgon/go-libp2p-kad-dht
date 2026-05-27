// Package queue provides queues for batching DHT provide operations by
// Kademlia prefix, with optional datastore persistence.
package queue

import (
	"github.com/gammazero/deque"
	"github.com/ipfs/go-libdht/kad/key/bit256"
	"github.com/ipfs/go-libdht/kad/key/bitstr"
	"github.com/ipfs/go-libdht/kad/trie"
)

var zeroKey = bit256.ZeroKey()

// prefixQueue is a non-thread safe queue storing non overlapping, unique
// prefixes of kademlia keys, in the order they were enqueued.
type prefixQueue struct {
	queue    deque.Deque[bitstr.Key]          // used to preserve the queue order
	prefixes *trie.Trie[bitstr.Key, struct{}] // used to track prefixes in the queue
}

// Push adds a prefix to the queue.
//
// If prefix is already in the queue, this is a no-op.
//
// If the queue contains superstrings of the supplied prefix, insert the
// supplied prefix at the position of the first superstring in the queue, and
// remove all superstrings from the queue. The prefixes are consolidated around
// the shortest prefix.
func (q *prefixQueue) Push(prefixes ...bitstr.Key) { _ = "STUB: not implemented"; return }

// `prefix` has superstrings in the queue. Remove them all and insert
// `prefix` in the queue at the location of the first removed superstring.

// Add `prefix` to prefixes trie.

// No prefixes nor superstrings of `prefix` found in the queue.

// Pop removes and returns the first prefix from the queue.
func (q *prefixQueue) Pop() (bitstr.Key, bool) {
	_ = "STUB: not implemented"
	return *new(bitstr.Key), false
}

// Dequeue the first prefix from the queue.

// Remove the prefix from the prefixes trie.

// Remove removes a prefix or all its superstrings from the queue, if any.
func (q *prefixQueue) Remove(prefix bitstr.Key) bool { _ = "STUB: not implemented"; return false }

// Returns the number of prefixes in the queue.
func (q *prefixQueue) Size() int { _ = "STUB: not implemented"; return 0 }

// Clear removes all keys from the queue and returns the number of keys that
// were removed.
func (q *prefixQueue) Clear() int { _ = "STUB: not implemented"; return 0 }

// removeSuperstrings finds all superstrings of `prefix` in the trie, removes
// them from the queue, and returns the index at which the first removal
// occurred, or -1 if none.
func (q *prefixQueue) removeSuperstrings(prefix bitstr.Key) int {
	_ = "STUB: not implemented"
	return 0
}

// removeSubtrieFromQueue removes all keys in the provided subtrie from q.queue
// and q.prefixes. Returns the position of the first removed key in the queue.
func (q *prefixQueue) removePrefixesFromQueue(prefixes []bitstr.Key) int {
	_ = "STUB: not implemented"
	return 0
}

// Remove elements from the queue that are superstrings of `prefix`.

// Find indexes of the superstrings in the queue.

// Sort indexes to remove in descending order so that we can remove them
// without affecting the indexes of the remaining elements.

// Remove items in the queue that are prefixes of `prefix`

// return the position of the first removed key

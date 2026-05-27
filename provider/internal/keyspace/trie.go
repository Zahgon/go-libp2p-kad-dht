package keyspace

import (
	"iter"

	"github.com/libp2p/go-libp2p/core/peer"
	mh "github.com/multiformats/go-multihash"

	"github.com/ipfs/go-libdht/kad"
	"github.com/ipfs/go-libdht/kad/key/bit256"
	"github.com/ipfs/go-libdht/kad/key/bitstr"
	"github.com/ipfs/go-libdht/kad/trie"
)

var zeroKey = bit256.ZeroKey()

// trieIter is a generic helper that iterates over the trie and yields values
// extracted by the provided extract function. This allows efficient iteration
// without constructing unnecessary intermediate structures.
func trieIter[K0 kad.Key[K0], K1 kad.Key[K1], D any, T any](
	t *trie.Trie[K0, D],
	order K1,
	extract func(*trie.Trie[K0, D]) T,
) iter.Seq[T] {
	_ = "STUB: not implemented"
	return nil
}

func trieIterAtDepth[K0 kad.Key[K0], K1 kad.Key[K1], D any, T any](
	t *trie.Trie[K0, D],
	order K1,
	depth int,
	extract func(*trie.Trie[K0, D]) T,
	yield func(T) bool,
) bool {
	_ = "STUB: not implemented"
	return false
}

// First traverse the branch according to order

// Then traverse the other branch

// EntriesIter returns an iterator over all entries (key + value) stored in
// the trie `t` sorted by their keys in the supplied `order`.
// The iterator allows processing entries one at a time without loading all of
// them into memory.
func EntriesIter[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], order K1) iter.Seq[trie.Entry[K0, D]] {
	_ = "STUB: not implemented"
	return nil
}

// ValuesIter returns an iterator over all values stored in the trie `t`
// sorted by their keys in the supplied `order`.
// The iterator allows processing values one at a time without loading all of
// them into memory.
func ValuesIter[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], order K1) iter.Seq[D] {
	_ = "STUB: not implemented"
	return nil
}

// KeysIter returns an iterator over all keys stored in the trie `t`
// sorted by their keys in the supplied `order`.
// The iterator allows processing keys one at a time without loading all of
// them into memory.
func KeysIter[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], order K1) iter.Seq[K0] {
	_ = "STUB: not implemented"
	return nil
}

// AllEntries returns all entries (key + value) stored in the trie `t` sorted
// by their keys in the supplied `order`.
func AllEntries[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], order K1) []trie.Entry[K0, D] {
	_ = "STUB: not implemented"
	return nil
}

// AllValues returns all values stored in the trie `t` sorted by their keys in
// the supplied `order`.
func AllValues[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], order K1) []D {
	_ = "STUB: not implemented"
	return nil
}

// AllKeys returns all keys stored in the trie `t` sorted by their keys in
// the supplied `order`.
func AllKeys[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], order K1) []K0 {
	_ = "STUB: not implemented"
	return nil
}

// FindPrefixOfKey checks whether the trie contains a leave whose key is a
// prefix or exact match of `k`.
//
// If there is a match, the function returns the matching key and true.
// Otherwise it returns the zero key and false.
func FindPrefixOfKey[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], k K1) (K0, bool) {
	_ = "STUB: not implemented"
	return *new(K0), false
}

func findPrefixOfKeyAtDepth[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], k K1, depth int) (K0, bool) {
	_ = "STUB: not implemented"
	return *new(K0), false
}

// FindSubtrie returns the potential subtrie of `t` that matches the prefix
// `k`, and true if there was a match and false otherwise.
func FindSubtrie[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], k K1) (*trie.Trie[K0, D], bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// NextNonEmptyLeaf returns the leaf following the provided key `k` in the trie
// according to the provided `order`.
func NextNonEmptyLeaf[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], k K0, order K1) *trie.Entry[K0, D] {
	_ = "STUB: not implemented"
	return nil
}

// nextNonEmptyLeafAtDepth is a recursive function that finds the non empty
// leaf right after the supplied key `k`.
//
// We first need to go down the trie until we find the supplied `k` (if it
// exists). Once we have found the key, or its closest neighbor (if it doesn't
// exist) we hit the bottom of the trie. Then we go back up in the trie until
// we are able to go deeper again following `order` until we fall on a
// non-empty leaf. This is the leaf we are looking for.
func nextNonEmptyLeafAtDepth[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], k K0, order K1, depth int, hitBottom bool) *trie.Entry[K0, D] {
	_ = "STUB: not implemented"
	return nil
}

// Found the next non-empty leaf.

// Going down the trie, looking for next non-empty leaf according to order.

// We have reached the bottom of the trie at k or its closest leaf

// Depth is 0, meaning there is a single key in the trie.

// k is closer to order than t.Key, so t.Key AFTER k, return it

// Recursive call until we hit the bottom of the trie.

// Branch has found the next leaf, return it.

// Neighbor branch is up next, according to order.

// We have reached the end of the trie, start again from the first leaf.

// Next leaf not found, signal it to parent by returning an empty entry.

// PruneSubtrie removes the subtrie at the given key `k` from the trie `t` if
// it exists.
//
// All keys starting with the prefix `k` are purged from the trie.
func PruneSubtrie[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], k K1) {
	_ = "STUB: not implemented"
	return
}

func pruneSubtrieAtDepth[K0 kad.Key[K0], K1 kad.Key[K1], D any](t *trie.Trie[K0, D], k K1, depth int) bool {
	_ = "STUB: not implemented"
	return false
}

// Not a leaf, continue pruning branches.

// CoalesceTrie merges sibling keys into their parent prefix recursively. When
// two keys in the trie differ only in their last bit (e.g., "1100" and "1101"),
// they are replaced by their common parent prefix (e.g., "110"). This process
// continues recursively until no more sibling pairs exist, reducing the trie to
// its minimal prefix coverage.
// Data associated with coalesced keys is discarded.
func CoalesceTrie[D any](t *trie.Trie[bitstr.Key, D]) { _ = "STUB: not implemented"; return }

// Remove siblings from self (parent), and set common prefix as key.

// SubtractTrie returns a new trie containing all entries from trie `t0` that
// are not covered by any prefix in trie `t1`. This performs a set subtraction
// operation (t0 - t1) where keys in `t0` are excluded if they match or are
// prefixed by any key in `t1`.
//
// For example:
//   - t0: ["0000", "0010", "0100"]
//   - t1: ["00"]
//   - Result: ["0100"]
//
// The subtraction is prefix-aware: if `t1` contains "00", all keys in `t0`
// starting with "00" (like "0000" and "0010") are excluded from the result.
func SubtractTrie[D0, D1 any](t0 *trie.Trie[bitstr.Key, D0], t1 *trie.Trie[bitstr.Key, D1]) *trie.Trie[bitstr.Key, D0] {
	_ = "STUB: not implemented"
	return nil
}

// subtractTrieAtDepth recursively performs trie subtraction (t0 - t1) at the
// specified depth, adding entries from `t0` to `res` that are not covered by
// prefixes in `t1`. The `depth` parameter tracks the current bit position being
// examined during the traversal.
func subtractTrieAtDepth[D0, D1 any](t0 *trie.Trie[bitstr.Key, D0],
	t1 *trie.Trie[bitstr.Key, D1], res *trie.Trie[bitstr.Key, D0], depth int,
) {
	_ = "STUB: not implemented"
	return
}

// t1 is empty, nothing to subtract, add all t0 to result.

// Both t0 and t1 are leaves.

// t0 is a leaf, but t1 is not.

// Go deeper in t1's branch that could cover t0's key.

// t1 is a leaf, but t0 is not.

// t1 covers all entries in t0, nothing to add.

// Add all entries in t0's branch that is not covered by t1.

// Go deeper in the branch covered by t1.

// Both t0 and t1 are not leaves.

// TrieGaps returns all prefixes that aren't covered by a key (prefix) in the
// trie, at the `target` location. Combining the prefixes included in the trie
// with the gap prefixes results in a full keyspace coverage of the `target`
// subtrie.
//
// Results are sorted according to the provided `order`.
//
// Example:
//   - Trie: ["0000", "0010", "100"]
//   - Target: "0"
//   - Order: "0000",
//   - GapsInTrie: ["0001", "0011", "01"]
func TrieGaps[K kad.Key[K], D any](t *trie.Trie[bitstr.Key, D], target bitstr.Key, order K) []bitstr.Key {
	_ = "STUB: not implemented"
	return nil
}

// The only key in the trie is a prefix of target, meaning the whole
// target is covered.

func trieGapsAtDepth[K kad.Key[K], D any](t *trie.Trie[bitstr.Key, D], depth int, target bitstr.Key, order K) []bitstr.Key {
	_ = "STUB: not implemented"
	return nil
}

// sortBitstrKeysByOrder sorts the provided bitstr keys according to the
// provided order.
func sortBitstrKeysByOrder[K kad.Key[K]](keys []bitstr.Key, order K) {
	_ = "STUB: not implemented"
	return
}

// AllocateToKClosest distributes items from the items trie to the k closest
// destinations in batches based on XOR distance between their keys.
//
// The algorithm uses the trie structure to efficiently compute proximity without
// explicit distance calculations. Items are allocated to destinations by traversing
// both tries simultaneously and selecting the k destinations with the smallest XOR
// distance to each item's key.
//
// Memory optimization is achieved by sharing batches of items among
// destinations instead of duplicating them, reducing overhead when multiple
// destinations receive the same batches.
//
// Returns a map where each destination has a slice of batches. Each batch is a slice
// of items. To iterate: for each peer, for each batch, for each key.
func AllocateToKClosest[K kad.Key[K], V0 any, V1 comparable](items *trie.Trie[K, V0], dests *trie.Trie[K, V1], k int) map[V1][][]V0 {
	_ = "STUB: not implemented"
	return nil
}

// Expected number of batches per destination

// allocateToKClosestAtDepth performs recursive allocation using batch sharing.
// Instead of copying individual items, it creates batches at recursion leaves and
// shares the batch slice across destinations.
//
// Parameters:
//   - items: trie containing items to be allocated
//   - dests: trie containing destination candidates
//   - k: maximum number of destinations to allocate each item to
//   - depth: current bit depth in the trie traversal
//   - result: output map to write batch allocations into (modified in-place)
func allocateToKClosestAtDepth[K kad.Key[K], V0 any, V1 comparable](
	items *trie.Trie[K, V0], dests *trie.Trie[K, V1], k, depth int, result map[V1][][]V0,
) {
	_ = "STUB: not implemented"
	return
}

// Single destination: create batch and add to result

// Lazy evaluation of destination values

// Process each branch

// Create batch from matching items

// Share this batch across all same-branch destinations

// Share batch with other branch destinations too

// Recurse into other branch

// Recurse into same branch

// KeyspaceCovered checks whether the trie covers the entire keyspace without
// gaps.
func KeyspaceCovered[D any](t *trie.Trie[bitstr.Key, D]) bool {
	_ = "STUB: not implemented"
	return false
}

// Match with stackTop, pop stack and continue

// Region represents a subtrie of the complete DHT keyspace.
//
//   - Prefix is the identifier of the subtrie.
//   - Peers contains all the network peers matching this region.
//   - Keys contains all the keys provided by the local node matching this region.
type Region struct {
	Prefix bitstr.Key
	Peers  *trie.Trie[bit256.Key, peer.ID]
	Keys   *trie.Trie[bit256.Key, mh.Multihash]
}

// RegionsFromPeers returns the keyspace regions of size at least `regionSize`
// from the given `peers` sorted according to `order` along with the Common
// Prefix shared by all peers.
func RegionsFromPeers(peers []peer.ID, regionSize int, order bit256.Key) ([]Region, bitstr.Key) {
	_ = "STUB: not implemented"
	return nil, *new(bitstr.Key)
}

// Navigate to the subtrie at the common prefix depth before extracting regions.
// This ensures extractMinimalRegions checks branches at the correct depth.

// extractMinimalRegions returns the list of all non-overlapping subtries of
// `t` having at least `size` elements, sorted according to `order`. Every
// element is included in exactly one region.
func extractMinimalRegions(t *trie.Trie[bit256.Key, peer.ID], path bitstr.Key, size int, order bit256.Key) []Region {
	_ = "STUB: not implemented"
	return nil
}

// AssignKeysToRegions assigns the provided keys to the regions based on their
// kademlia identifier key.
func AssignKeysToRegions(regions []Region, keys []mh.Multihash) []Region {
	_ = "STUB: not implemented"
	return nil
}

// Package keyspace provides utilities for Kademlia keyspace operations,
// including keys, prefixes, and trie operations.
package keyspace

import (
	"github.com/libp2p/go-libp2p/core/peer"
	mh "github.com/multiformats/go-multihash"

	"github.com/ipfs/go-libdht/kad"
	"github.com/ipfs/go-libdht/kad/key/bit256"
	"github.com/ipfs/go-libdht/kad/key/bitstr"
)

// KeyLen is the length of a 256-bit kademlia identifier in bits.
const KeyLen = bit256.KeyLen * 8 // 256

// MhToBit256 converts a multihash to a its 256-bit kademlia identifier by
// hashing it with SHA-256.
func MhToBit256(h mh.Multihash) bit256.Key { _ = "STUB: not implemented"; return *new(bit256.Key) }

// PeerIDToBit256 converts a peer.ID to a its 256-bit kademlia identifier by
// hashing it with SHA-256.
func PeerIDToBit256(id peer.ID) bit256.Key { _ = "STUB: not implemented"; return *new(bit256.Key) }

// FlipLastBit flips the last bit of the given key.
func FlipLastBit(k bitstr.Key) bitstr.Key { _ = "STUB: not implemented"; return *new(bitstr.Key) }

// FirstFullKeyWithPrefix returns to closest 256-bit key to order, starting
// with the given k as a prefix.
func FirstFullKeyWithPrefix[K kad.Key[K]](k bitstr.Key, order K) bitstr.Key {
	_ = "STUB: not implemented"
	return *new(bitstr.Key)
}

// IsBitstrPrefix returns true if k0 is a prefix of k1.
func IsBitstrPrefix(k0 bitstr.Key, k1 bitstr.Key) bool { _ = "STUB: not implemented"; return false }

// IsPrefix returns true if k0 is a prefix of k1
func IsPrefix[K0 kad.Key[K0], K1 kad.Key[K1]](k0 K0, k1 K1) bool {
	_ = "STUB: not implemented"
	return false
}

const initMask = (byte(1) << 7) // 0x80

// KeyToBytes converts a kad.Key to a byte slice. If the provided key has a
// size that isn't a multiple of 8, right pad the resulting byte with 0s.
func KeyToBytes[K kad.Key[K]](k K) []byte { _ = "STUB: not implemented"; return nil }

// ShortestCoveredPrefix takes as input the `target` key and the list of
// closest peers to this key. It returns a prefix of `requested` that is
// covered by these peers, along with the peers matching this prefix.
//
// We say that a set of peers fully "covers" a prefix of the global keyspace,
// if all the peers matching this prefix are included in the set.
//
// If every peer shares the same CPL to `target`, then no deeper zone is
// covered, we learn that the adjacent sibling branch is empty. In this case we
// return the prefix one bit deeper (`minCPL+1`) and an empty peer list.
//
// If a single peer is supplied and matches the target, the covered prefix is the
// full key of the peer. If it does not match, the covered prefix is empty and
// no peers are returned.
func ShortestCoveredPrefix(target bitstr.Key, peers []peer.ID) (bitstr.Key, []peer.ID) {
	_ = "STUB: not implemented"
	return *new(bitstr.Key), nil
}

// Sort the peers by their distance to the requested key.

// key bitlen

// ExtendBinaryPrefix returns all bitstrings of length n that start with prefix.
// Example: prefix="1101", n=6 -> ["110100", "110101", "110110", "110111"].
func ExtendBinaryPrefix(prefix bitstr.Key, n int) []bitstr.Key {
	_ = "STUB: not implemented"
	return nil
}

// 2^extraBits

// Iteratively append bits until reaching length n.

// SiblingPrefixes returns the prefixes of the sibling subtrees along the path
// to key. Together with the subtree under `key` itself, these prefixes
// partition the keyspace.
//
// For key "1100" it returns: ["0", "10", "111", "1101"].
func SiblingPrefixes(key bitstr.Key) []bitstr.Key { _ = "STUB: not implemented"; return nil }

// PrefixAndKeys is a struct that holds a prefix and the multihashes whose
// kademlia identifier share the same prefix.
type PrefixAndKeys struct {
	Prefix bitstr.Key
	Keys   []mh.Multihash
}

// SortPrefixesBySize sorts the prefixes by the number of keys they contain,
// largest first.
func SortPrefixesBySize(prefixes map[bitstr.Key][]mh.Multihash) []PrefixAndKeys {
	_ = "STUB: not implemented"
	return nil
}

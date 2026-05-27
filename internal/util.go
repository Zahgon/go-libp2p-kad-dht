package internal

import (
	"time"

	mh "github.com/multiformats/go-multihash"
)

// Hash is the global IPFS hash function. uses multihash SHA2_256, 256 bits
func Hash(data []byte) mh.Multihash { _ = "STUB: not implemented"; return *new(mh.Multihash) }

// this error can be safely ignored (panic) because multihash only fails
// from the selection of hash function. If the fn + length are valid, it
// won't error.

// ParseRFC3339 parses an RFC3339Nano-formatted time stamp and
// returns the UTC time.
func ParseRFC3339(s string) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// FormatRFC3339 returns the string representation of the
// UTC value of the given time in RFC3339Nano format.
func FormatRFC3339(t time.Time) string { _ = "STUB: not implemented"; return "" }

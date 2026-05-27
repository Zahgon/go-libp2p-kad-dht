package records

import (
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
)

// A providerSet has the list of providers and the time that they were added
// It is used as an intermediary data struct between what is stored in the datastore
// and the list of providers that get passed to the consumer of a .GetProviders call
type providerSet struct {
	providers []peer.ID
	set       map[peer.ID]time.Time
}

func newProviderSet() *providerSet { _ = "STUB: not implemented"; return nil }

func (ps *providerSet) Add(p peer.ID) { _ = "STUB: not implemented"; return }

func (ps *providerSet) setVal(p peer.ID, t time.Time) { _ = "STUB: not implemented"; return }

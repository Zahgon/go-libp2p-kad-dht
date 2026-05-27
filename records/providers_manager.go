package records

import (
	"context"
	"io"
	"time"

	lru "github.com/hashicorp/golang-lru/simplelru"
	ds "github.com/ipfs/go-datastore"
	"github.com/ipfs/go-datastore/autobatch"
	logging "github.com/ipfs/go-log/v2"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/peerstore"
)

const (
	// ProvidersKeyPrefix is the prefix/namespace for ALL provider record
	// keys stored in the data store.
	ProvidersKeyPrefix = "/providers/"
)

var (
	defaultCleanupInterval = time.Hour
	lruCacheSize           = 256
	batchBufferSize        = 256
	log                    = logging.Logger("providers")
)

// ProviderStore represents a store that associates peers and their addresses to keys.
type ProviderStore interface {
	AddProvider(ctx context.Context, key []byte, prov peer.AddrInfo) error
	GetProviders(ctx context.Context, key []byte) ([]peer.AddrInfo, error)
	io.Closer
}

// ProviderManager adds and pulls providers out of the datastore,
// caching them in between
type ProviderManager struct {
	self peer.ID
	// all non channel fields are meant to be accessed only within
	// the run method
	cache  lru.LRUCache
	pstore peerstore.Peerstore
	dstore *autobatch.Datastore

	newprovs chan *addProv
	getprovs chan *getProv

	providerAddrTTL time.Duration
	provideValidity time.Duration
	cleanupInterval time.Duration

	cancel context.CancelFunc
	closed chan struct{}
}

var _ ProviderStore = (*ProviderManager)(nil)

// Option is a function that sets a provider manager option.
type Option func(*ProviderManager) error

func (pm *ProviderManager) applyOptions(opts ...Option) error {
	_ = "STUB: not implemented"
	return nil
}

// CleanupInterval sets the time between GC runs.
// Defaults to 1h.
func CleanupInterval(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// ProviderAddrTTL is the TTL to keep the multi addresses of provider
// peers around. Those addresses are returned alongside provider. After
// it expires, the returned records will require an extra lookup, to
// find the multiaddress associated with the returned peer id.
func ProviderAddrTTL(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// ProvideValidity is the default time that a Provider Record should last on DHT
// This value is also known as Provider Record Expiration Interval.
func ProvideValidity(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// Cache sets the LRU cache implementation.
// Defaults to a simple LRU cache.
func Cache(c lru.LRUCache) Option { _ = "STUB: not implemented"; return *new(Option) }

type addProv struct {
	ctx context.Context
	key []byte
	val peer.ID
}

type getProv struct {
	ctx  context.Context
	key  []byte
	resp chan []peer.ID
}

// NewProviderManager constructor
func NewProviderManager(ctx context.Context, local peer.ID, ps peerstore.Peerstore, dstore ds.Batching, opts ...Option) (*ProviderManager, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (pm *ProviderManager) run(ctx context.Context) { _ = "STUB: not implemented"; return }

// gc in progress, tell it to skip this provider
// as we've updated it since the GC started.

// set the cap so the user can't append to this.

// cleanup GC round

// We've updated this record since starting the
// GC round, skip it.

// check expiration time

// couldn't parse the time

// or expired

// You know the wonderful thing about caches? You can
// drop them.
//
// Much faster than GCing.

// Now, kick off a GC of the datastore.

func (pm *ProviderManager) Close() error { _ = "STUB: not implemented"; return nil }

// AddProvider adds a provider
func (pm *ProviderManager) AddProvider(ctx context.Context, k []byte, provInfo peer.AddrInfo) error {
	_ = "STUB: not implemented"
	return nil
}

// don't add own addrs.

// addProv updates the cache if needed
func (pm *ProviderManager) addProv(ctx context.Context, k []byte, p peer.ID) error {
	_ = "STUB: not implemented"
	return nil
}

// else not cached, just write through

// writeProviderEntry writes the provider into the datastore
func writeProviderEntry(ctx context.Context, dstore ds.Datastore, k []byte, p peer.ID, t time.Time) error {
	_ = "STUB: not implemented"
	return nil
}

func mkProvKeyFor(k []byte, p peer.ID) string { _ = "STUB: not implemented"; return "" }

func mkProvKey(k []byte) string { _ = "STUB: not implemented"; return "" }

// GetProviders returns the set of providers for the given key.
// This method _does not_ copy the set. Do not modify it.
func (pm *ProviderManager) GetProviders(ctx context.Context, k []byte) ([]peer.AddrInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// buffered to prevent sender from blocking

func (pm *ProviderManager) getProvidersForKey(ctx context.Context, k []byte) ([]peer.ID, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// returns the ProviderSet if it already exists on cache, otherwise loads it from datasatore
func (pm *ProviderManager) getProviderSetForKey(ctx context.Context, k []byte) (*providerSet, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// loads the ProviderSet out of the datastore
func loadProviderSet(ctx context.Context, dstore ds.Datastore, provideValidity time.Duration, k []byte) (*providerSet, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// check expiration time

// couldn't parse the time

// or just expired

func readTimeValue(data []byte) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

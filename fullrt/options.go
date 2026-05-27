package fullrt

import (
	"time"

	kaddht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p-kad-dht/crawler"
	"github.com/libp2p/go-libp2p-kad-dht/records"
)

type config struct {
	dhtOpts []kaddht.Option

	crawlInterval          time.Duration
	waitFrac               float64
	bulkSendParallelism    int
	timeoutPerOp           time.Duration
	crawler                crawler.Crawler
	pmOpts                 []records.Option
	ipDiversityFilterLimit int
}

func (cfg *config) apply(opts ...Option) error { _ = "STUB: not implemented"; return nil }

type Option func(opt *config) error

func DHTOption(opts ...kaddht.Option) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithCrawler sets the crawler.Crawler to use in order to crawl the DHT network.
// Defaults to crawler.DefaultCrawler with parallelism of 200.
func WithCrawler(c crawler.Crawler) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithCrawlInterval sets the interval at which the DHT is crawled to refresh
// peer store. Defaults to 1 hour if unspecified.
func WithCrawlInterval(i time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithSuccessWaitFraction sets the fraction of peers to wait for before
// considering an operation a success defined as a number between (0, 1].
// Defaults to 30% if unspecified.
func WithSuccessWaitFraction(f float64) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithBulkSendParallelism sets the maximum degree of parallelism at which
// messages are sent to other peers. It must be at least 1. Defaults to 20 if
// unspecified.
func WithBulkSendParallelism(b int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithTimeoutPerOperation sets the timeout per operation, where operations
// include putting providers and querying the DHT. Defaults to 5 seconds if
// unspecified.
func WithTimeoutPerOperation(t time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithProviderManagerOptions sets the options to use when instantiating
// records.ProviderManager.
func WithProviderManagerOptions(pmOpts ...records.Option) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithIPDiversityFilterLimit sets the maximum number of peers with addresses
// in the same IP group returned by GetClosestPeers.
func WithIPDiversityFilterLimit(ipDiversityFilterLimit int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

package dual

import (
	"time"

	"github.com/ipfs/go-datastore"
	"github.com/libp2p/go-libp2p-kad-dht/dual"
	pb "github.com/libp2p/go-libp2p-kad-dht/pb"
	"github.com/libp2p/go-libp2p-kad-dht/provider"
	"github.com/libp2p/go-libp2p-kad-dht/provider/keystore"
)

const (
	lanID uint8 = iota
	wanID
)

var (
	descriptors          = [2]string{"lan", "wan"}
	DefaultLoggerNameWAN = provider.DefaultLoggerName
	DefaultLoggerNameLAN = provider.DefaultLoggerName + "/" + descriptors[lanID]
)

type config struct {
	resumeCycle [2]bool
	keystore    keystore.Keystore
	datastores  [2]datastore.Batching

	reprovideInterval [2]time.Duration // [0] = LAN, [1] = WAN
	maxReprovideDelay [2]time.Duration

	offlineDelay                     [2]time.Duration
	connectivityCheckOnlineInterval  [2]time.Duration
	connectivityCheckOfflineInterval [2]time.Duration

	sendProviderRecordTimeout [2]time.Duration

	maxWorkers               [2]int
	dedicatedPeriodicWorkers [2]int
	dedicatedBurstWorkers    [2]int
	maxProvideConnsPerWorker [2]int

	msgSenders  [2]pb.MessageSender
	loggerNames [2]string
}

type Option func(opt *config) error

// getOpts creates a config and applies Options to it.
func getOpts(opts []Option, d *dual.DHT) (config, error) {
	_ = "STUB: not implemented"
	return *new(config), nil
}

// Apply options

// Resolve defaults

// Validate config

func withResumeCycle(resume bool, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithResumeCycle(resume bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithResumeCycleLAN(resume bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithResumeCycleWAN(resume bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithKeystore(ks keystore.Keystore) Option { _ = "STUB: not implemented"; return *new(Option) }

func withDatastore(ds datastore.Batching, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDatastore(ds datastore.Batching) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDatastoreLAN(ds datastore.Batching) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDatastoreWAN(ds datastore.Batching) Option { _ = "STUB: not implemented"; return *new(Option) }

func withReprovideInterval(reprovideInterval time.Duration, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithReprovideInterval sets the reprovide interval for both the LAN and
// WAN providers. See [provider.WithReprovideInterval] for the no-schedule
// (burst-only) semantics when set to 0.
func WithReprovideInterval(reprovideInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithReprovideIntervalLAN sets the reprovide interval for the LAN
// provider. See [provider.WithReprovideInterval] for the no-schedule
// (burst-only) semantics when set to 0.
func WithReprovideIntervalLAN(reprovideInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithReprovideIntervalWAN sets the reprovide interval for the WAN
// provider. See [provider.WithReprovideInterval] for the no-schedule
// (burst-only) semantics when set to 0.
func WithReprovideIntervalWAN(reprovideInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withMaxReprovideDelay(maxReprovideDelay time.Duration, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxReprovideDelay(maxReprovideDelay time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxReprovideDelayLAN(maxReprovideDelay time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxReprovideDelayWAN(maxReprovideDelay time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withOfflineDelay(offlineDelay time.Duration, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithOfflineDelay(offlineDelay time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithOfflineDelayLAN(offlineDelay time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithOfflineDelayWAN(offlineDelay time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withConnectivityCheckOnlineInterval(onlineInterval time.Duration, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithConnectivityCheckOnlineInterval(onlineInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithConnectivityCheckOnlineIntervalLAN(onlineInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithConnectivityCheckOnlineIntervalWAN(onlineInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withConnectivityCheckOfflineInterval(offlineInterval time.Duration, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithConnectivityCheckOfflineInterval(offlineInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithConnectivityCheckOfflineIntervalLAN(offlineInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithConnectivityCheckOfflineIntervalWAN(offlineInterval time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withSendProviderRecordTimeout(timeout time.Duration, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithSendProviderRecordTimeout sets the per-peer ADD_PROVIDER RPC timeout
// for both the LAN and WAN providers. See
// [provider.WithSendProviderRecordTimeout].
func WithSendProviderRecordTimeout(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithSendProviderRecordTimeoutLAN sets the per-peer ADD_PROVIDER RPC timeout
// for the LAN provider. See [provider.WithSendProviderRecordTimeout].
func WithSendProviderRecordTimeoutLAN(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithSendProviderRecordTimeoutWAN sets the per-peer ADD_PROVIDER RPC timeout
// for the WAN provider. See [provider.WithSendProviderRecordTimeout].
func WithSendProviderRecordTimeoutWAN(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withMaxWorkers(maxWorkers int, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxWorkers(maxWorkers int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxWorkersLAN(maxWorkers int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxWorkersWAN(maxWorkers int) Option { _ = "STUB: not implemented"; return *new(Option) }

func withDedicatedPeriodicWorkers(dedicatedPeriodicWorkers int, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDedicatedPeriodicWorkers(dedicatedPeriodicWorkers int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDedicatedPeriodicWorkersLAN(dedicatedPeriodicWorkers int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDedicatedPeriodicWorkersWAN(dedicatedPeriodicWorkers int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withDedicatedBurstWorkers(dedicatedBurstWorkers int, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDedicatedBurstWorkers(dedicatedBurstWorkers int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDedicatedBurstWorkersLAN(dedicatedBurstWorkers int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDedicatedBurstWorkersWAN(dedicatedBurstWorkers int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withMaxProvideConnsPerWorker(maxProvideConnsPerWorker int, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxProvideConnsPerWorker(maxProvideConnsPerWorker int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxProvideConnsPerWorkerLAN(maxProvideConnsPerWorker int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxProvideConnsPerWorkerWAN(maxProvideConnsPerWorker int) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func withMessageSender(msgSender pb.MessageSender, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMessageSenderLAN(msgSender pb.MessageSender) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMessageSenderWAN(msgSender pb.MessageSender) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithLoggerName sets the go-log logger names for both the WAN and LAN DHT
// providers.
//
// The logger for the WAN Provider will be set to loggerName, and the logger
// for the LAN Provider will be set to loggerName + DefaultLoggerNameLANSuffix.
func WithLoggerName(loggerName string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLoggerNameLAN(loggerName string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLoggerNameWAN(loggerName string) Option { _ = "STUB: not implemented"; return *new(Option) }

func withLoggerName(loggerName string, dhts ...uint8) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

package crawler

import (
	"time"

	"github.com/libp2p/go-libp2p-kad-dht/amino"
	pb "github.com/libp2p/go-libp2p-kad-dht/pb"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/protocol"
)

// Option DHT Crawler option type.
type Option func(*options) error

type options struct {
	protocols        []protocol.ID
	parallelism      int
	connectTimeout   time.Duration
	perMsgTimeout    time.Duration
	msgSenderBuilder func(h host.Host, protos []protocol.ID) pb.MessageSenderWithDisconnect
}

// defaults are the default crawler options. This option will be automatically
// prepended to any options you pass to the crawler constructor.
var defaults = func(o *options) error {
	o.protocols = amino.Protocols
	o.parallelism = 1000
	o.connectTimeout = time.Second * 5
	o.perMsgTimeout = time.Second * 5

	return nil
}

// WithProtocols defines the ordered set of protocols the crawler will use to talk to other nodes
func WithProtocols(protocols []protocol.ID) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithParallelism defines the number of queries that can be issued in parallel
func WithParallelism(parallelism int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithMsgTimeout defines the amount of time a single DHT message is allowed to take before it's deemed failed
func WithMsgTimeout(timeout time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithConnectTimeout defines the time for peer connection before timing out
func WithConnectTimeout(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithCustomMessageSender configures the pb.MessageSender of the IpfsDHT to use the
// custom implementation of the pb.MessageSender
func WithCustomMessageSender(messageSenderBuilder func(h host.Host, protos []protocol.ID) pb.MessageSenderWithDisconnect) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

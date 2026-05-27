package dht

import (
	"github.com/libp2p/go-libp2p/core/event"
	"github.com/libp2p/go-libp2p/core/peer"
)

func (dht *IpfsDHT) startNetworkSubscriber() error { _ = "STUB: not implemented"; return nil }

// register for event bus notifications of when peers successfully complete identification in order to update
// the routing table

// register for event bus protocol ID changes in order to update the routing table

// register for event bus notifications for when our local address/addresses change so we can
// advertise those to the network

// we want to know when we are disconnecting from other peers.

// register for event bus local routability changes in order to trigger switching between client and server modes
// only register for events if the DHT is operating in ModeAuto

// when our address changes, we should proactively tell our closest peers about it so
// we become discoverable quickly. The Identify protocol will push a signed peer record
// with our new address to all peers we are connected to. However, we might not necessarily be connected
// to our closet peers & so in the true spirit of Zen, searching for ourself in the network really is the best way
// to to forge connections with those matter.

// something has gone really wrong if we get an event we did not subscribe to

// something has gone really wrong if we get an event for another type

func handlePeerChangeEvent(dht *IpfsDHT, p peer.ID) { _ = "STUB: not implemented"; return }

func handleLocalReachabilityChangedEvent(dht *IpfsDHT, e event.EvtLocalReachabilityChanged) {
	_ = "STUB: not implemented"
	return
}

// NOTE: the mode will be printed out as a decimal.

// validRTPeer returns true if the peer supports the DHT protocol and false otherwise. Supporting the DHT protocol means
// supporting the primary protocols, we do not want to add peers that are speaking obsolete secondary protocols to our
// routing table
func (dht *IpfsDHT) validRTPeer(p peer.ID) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

package routing

import (
	"net/netip"
	"sync"
	"time"
)

// Peer represents a host reachable at one or more addresses.
type Peer struct {
	Host      string
	Addresses []netip.Addr
	Metadata  PeerMetadata
}

// PeerMetadata contains additional information for the peer.
type PeerMetadata struct {
	RegistryPort uint16
}

// Iterator maintains track of peers for a given lookup.
type Iterator struct {
	acquired    map[string]any
	peers       map[string]Peer
	usage       map[string]int
	exhaustedCh chan any
	readyCh     chan any
	lastUpdate  time.Time
	mx          sync.RWMutex
	closed      bool
}

func NewIterator() *Iterator { _ = "STUB: not implemented"; return nil }

// TimeSinceUpdate returns the duration since the last update.
func (it *Iterator) TimeSinceUpdate() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// Count returns the amount of peers in the iterator.
func (it *Iterator) Count() int { _ = "STUB: not implemented"; return 0 }

// Add adds a peer to the iterator.
// If iterator was previously empty the iterator will become ready.
func (it *Iterator) Add(peer Peer) { _ = "STUB: not implemented"; return }

// Remove removes a peer from the iterator.
// If the iterator is empty the iterator will become not ready.
func (it *Iterator) Remove(peer Peer) { _ = "STUB: not implemented"; return }

// Acquire gets the least used peer in the iterator.
// If all peers have been acquired the iterator becomes not ready.
func (it *Iterator) Acquire() (Peer, bool) { _ = "STUB: not implemented"; return *new(Peer), false }

// If empty or all peers have been acquired.

// Select the least used peer.

// No longer ready if all peers have been acquired.

// Release returns a peer to the iterator to be used again.
// If the iterator is not ready it will becom ready again.
func (it *Iterator) Release(peer Peer) { _ = "STUB: not implemented"; return }

// Open indicates that the iterator is updating.
// Will always reset the exhausted state.
func (it *Iterator) Open() { _ = "STUB: not implemented"; return }

// Close indicates that the iterator is not updating.
// If there are not peers the iterator becomes exhausted.
func (it *Iterator) Close() { _ = "STUB: not implemented"; return }

// Ready returns a channel that closes when the iterator is ready.
func (it *Iterator) Ready() chan any { _ = "STUB: not implemented"; return nil }

// Exhausted returns a channel that closes when the iterator is exhausted.
func (it *Iterator) Exhausted() chan any { _ = "STUB: not implemented"; return nil }

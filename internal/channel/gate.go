package channel

import "sync"

// Gate implements a syncrhonization mechanism that enables switching state and waiting for a specific one.
type Gate struct {
	waiters []chan<- any
	state   bool
	mu      sync.RWMutex
}

// NewGate returns a new gate that is closed.
func NewGate() *Gate { _ = "STUB: not implemented"; return nil }

// State returns true when the gate is open and false when closed.
func (g *Gate) State() bool { _ = "STUB: not implemented"; return false }

// Open opens the gate and informs any waiters.
func (g *Gate) Open() {
	_ = "STUB: not implemented"

	// Close closes the gate and informs any waiters.
	return
}

func (g *Gate) Close() { _ = "STUB: not implemented"; return }

func (g *Gate) set(state bool) { _ = "STUB: not implemented"; return }

// WaitFor returns a channel that will block until the state is achieved.
// Channel is not reusable, function should be called ones per use.
func (g *Gate) WaitFor(state bool) <-chan any { _ = "STUB: not implemented"; return nil }

package routing

import (
	"context"
	"sync"
	"sync/atomic"
)

var _ Router = &MemoryRouter{}

type MemoryRouter struct {
	resolver map[string][]Peer
	self     Peer
	ready    atomic.Bool
	mx       sync.RWMutex
}

func NewMemoryRouter(resolver map[string][]Peer, self Peer) *MemoryRouter {
	_ = "STUB: not implemented"
	return nil
}

func (m *MemoryRouter) SetReadiness(ready bool) { _ = "STUB: not implemented"; return }

func (m *MemoryRouter) Ready(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (m *MemoryRouter) Lookup(ctx context.Context, key string, count int) (*Iterator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *MemoryRouter) Advertise(ctx context.Context, keys []string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *MemoryRouter) Withdraw(ctx context.Context, keys []string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *MemoryRouter) Add(key string, peer Peer) { _ = "STUB: not implemented"; return }

func (m *MemoryRouter) Delete(key string, peer Peer) { _ = "STUB: not implemented"; return }

func (m *MemoryRouter) Get(key string) ([]Peer, bool) { _ = "STUB: not implemented"; return nil, false }

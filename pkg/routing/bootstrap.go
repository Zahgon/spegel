package routing

import (
	"context"
	"net"
	"net/http"
	"sync"

	"github.com/libp2p/go-libp2p/core/peer"
)

// Bootstrapper resolves peers to bootstrap with for the P2P router.
type Bootstrapper interface {
	// Run starts the bootstrap process. Should be blocking even if not needed.
	Run(ctx context.Context, addrInfo peer.AddrInfo) error
	// Get returns a list of peers that should be used as bootstrap nodes.
	// If the peer ID is empty it will be resolved.
	// If the address is missing a port the P2P router port will be used.
	Get(ctx context.Context) ([]peer.AddrInfo, error)
}

var _ Bootstrapper = &StaticBootstrapper{}

type StaticBootstrapper struct {
	peers []peer.AddrInfo
	mx    sync.RWMutex
}

func NewStaticBootstrapperFromStrings(peerStrs []string) (*StaticBootstrapper, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewStaticBootstrapper(peers []peer.AddrInfo) *StaticBootstrapper {
	_ = "STUB: not implemented"
	return nil
}

func (b *StaticBootstrapper) Run(ctx context.Context, addrInfo peer.AddrInfo) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *StaticBootstrapper) Get(ctx context.Context) ([]peer.AddrInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (b *StaticBootstrapper) Add(peer peer.AddrInfo) { _ = "STUB: not implemented"; return }

var _ Bootstrapper = &DNSBootstrapper{}

type DNSBootstrapper struct {
	resolver *net.Resolver
	host     string
}

func NewDNSBootstrapper(host string) *DNSBootstrapper { _ = "STUB: not implemented"; return nil }

func (b *DNSBootstrapper) Run(ctx context.Context, addrInfo peer.AddrInfo) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *DNSBootstrapper) Get(ctx context.Context) ([]peer.AddrInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ Bootstrapper = &HTTPBootstrapper{}

type HTTPBootstrapper struct {
	httpClient *http.Client
	addr       string
	peer       string
}

func NewHTTPBootstrapper(addr, peer string) *HTTPBootstrapper {
	_ = "STUB: not implemented"
	return nil
}

func (bs *HTTPBootstrapper) Run(ctx context.Context, addrInfo peer.AddrInfo) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:errcheck // ignore

func (bs *HTTPBootstrapper) Get(ctx context.Context) ([]peer.AddrInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

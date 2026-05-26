package routing

import (
	"context"
	"net/netip"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/hashicorp/golang-lru/v2/expirable"
	cid "github.com/ipfs/go-cid"
	"github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p-kad-dht/provider"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	ma "github.com/multiformats/go-multiaddr"

	"github.com/spegel-org/spegel/internal/channel"
	"github.com/spegel-org/spegel/internal/option"
)

const (
	lookupCacheTTL = 5 * time.Second
)

type P2PRouterConfig struct {
	DataDir           string
	Libp2pOpts        []libp2p.Option
	AdvertiseTTL      time.Duration
	MaxReprovideDelay time.Duration
}

type P2PRouterOption = option.Option[P2PRouterConfig]

func WithLibP2POptions(opts ...libp2p.Option) P2PRouterOption {
	_ = "STUB: not implemented"
	return *new(P2PRouterOption)
}

func WithDataDir(dataDir string) P2PRouterOption {
	_ = "STUB: not implemented"
	return *new(P2PRouterOption)
}

func WithAdvertiseTTL(ttl time.Duration) P2PRouterOption {
	_ = "STUB: not implemented"
	return *new(P2PRouterOption)
}

func WithMaxReprovideDelay(delay time.Duration) P2PRouterOption {
	_ = "STUB: not implemented"
	return *new(P2PRouterOption)
}

var _ Router = &P2PRouter{}

type P2PRouter struct {
	bootstrapper     Bootstrapper
	host             host.Host
	kdht             *dht.IpfsDHT
	prov             *provider.SweepingProvider
	lookupGroup      *singleflight.Group
	lookupCache      *expirable.LRU[string, *Iterator]
	connectivityGate *channel.Gate
	protocols        []ma.Multiaddr
	registryPort     uint16
}

func NewP2PRouter(ctx context.Context, addr string, bs Bootstrapper, registryPortStr string, opts ...P2PRouterOption) (*P2PRouter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *P2PRouter) Host() host.Host { _ = "STUB: not implemented"; return *new(host.Host) }

func (r *P2PRouter) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (r *P2PRouter) Ready(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (r *P2PRouter) Lookup(ctx context.Context, key string, count int) (*Iterator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Do not refresh if recently run or count is already met.

// Open iterator to run refresh.

// Skip self if found in provider store.

//nolint: errcheck // Impossible to be another type.

type LookupResult struct {
	Peer     Peer
	Duration time.Duration
}

// Measure returns a list of time results containing the time it took to find each peer.
func (r *P2PRouter) Measure(ctx context.Context, key string) ([]LookupResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *P2PRouter) Advertise(ctx context.Context, keys []string) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *P2PRouter) Withdraw(ctx context.Context, keys []string) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *P2PRouter) ListPeers() ([]Peer, error) { _ = "STUB: not implemented"; return nil, nil }

func (r *P2PRouter) LocalAddresses() ([]netip.Addr, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func toIPAddrs(addrs []ma.Multiaddr) ([]netip.Addr, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func listenMultiaddrs(addr string) ([]ma.Multiaddr, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func protocolsFromAddrs(addrs []ma.Multiaddr) []ma.Multiaddr { _ = "STUB: not implemented"; return nil }

func createCid(key string) (cid.Cid, error) { _ = "STUB: not implemented"; return *new(cid.Cid), nil }

func addrsEqual(a1, a2 []ma.Multiaddr) bool { _ = "STUB: not implemented"; return false }

func bootstrapPeers(ctx context.Context, bs Bootstrapper, kdht *dht.IpfsDHT, protocols []ma.Multiaddr) error {
	_ = "STUB: not implemented"
	// Attempt to connect to bootstrap peers.
	return nil
}

// If ID is not empty and match it is self.

// Add protocol from host listener if missing.

// Refresh routing table.

func loadOrCreatePrivateKey(ctx context.Context, dataDir string) (crypto.PrivKey, error) {
	_ = "STUB: not implemented"
	return *new(crypto.PrivKey), nil
}

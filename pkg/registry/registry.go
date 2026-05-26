package registry

import (
	"context"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-logr/logr"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"github.com/spegel-org/spegel/internal/option"
	"github.com/spegel-org/spegel/internal/resilient"
	"github.com/spegel-org/spegel/pkg/httpx"
	"github.com/spegel-org/spegel/pkg/oci"
	"github.com/spegel-org/spegel/pkg/routing"
)

const (
	HeaderSpegelMirrored = "X-Spegel-Mirrored"
	HandlerAttrKey       = "handler"
	RegistryAttrKey      = "registry"
)

type RegistryConfig struct {
	OCIClient      *oci.Client
	Username       string
	Password       string
	Filters        []oci.Filter
	ResolveTimeout time.Duration
	ResolveRetries int
}

type RegistryOption = option.Option[RegistryConfig]

func WithResolveRetries(resolveRetries int) RegistryOption {
	_ = "STUB: not implemented"
	return *new(RegistryOption)
}

func WithRegistryFilters(filters []oci.Filter) RegistryOption {
	_ = "STUB: not implemented"
	return *new(RegistryOption)
}

func WithResolveTimeout(resolveTimeout time.Duration) RegistryOption {
	_ = "STUB: not implemented"
	return *new(RegistryOption)
}

func WithOCIClient(ociClient *oci.Client) RegistryOption {
	_ = "STUB: not implemented"
	return *new(RegistryOption)
}

func WithBasicAuth(username, password string) RegistryOption {
	_ = "STUB: not implemented"
	return *new(RegistryOption)
}

type Statistics struct {
	MirrorLastSuccess atomic.Int64
}

type Registry struct {
	bufferPool     *sync.Pool
	hedger         *resilient.Hedger
	ociStore       oci.Store
	ociClient      *oci.Client
	router         routing.Router
	username       string
	password       string
	filters        []oci.Filter
	resolveTimeout time.Duration
	resolveRetries int
	stats          Statistics
}

func NewRegistry(ociStore oci.Store, router routing.Router, opts ...RegistryOption) (*Registry, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *Registry) Handler(log logr.Logger) *httpx.ServeMux { _ = "STUB: not implemented"; return nil }

func (r *Registry) Stats() *Statistics { _ = "STUB: not implemented"; return nil }

func (r *Registry) readyHandler(rw httpx.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (r *Registry) livenessHandler(rw httpx.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (r *Registry) registryHandler(rw httpx.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

// Check basic authentication

// Quickly return 200 for /v2 to indicate that registry supports v2.

// Parse out path components from request.

// Request with mirror header are proxied.

// If content is present locally we should skip the mirroring and just serve it.

// Serve registry endpoints.

// This should never happen as it would be caught when parsing the path.

func (r *Registry) mirrorHandler(ctx context.Context, dist oci.DistributionPath, rw httpx.ResponseWriter) {
	_ = "STUB: not implemented"
	return
}

// Set max duration for non blob requests.

// Lookup peers for the given key.

// Retry requests until success or timeout.

// Copy the data to the response writer.
//nolint: errcheck // Ignore

type mirrorErrorDetails struct {
	Attempts int `json:"attempts"`
}

type fetchResponse struct {
	rc   io.ReadCloser
	desc ocispec.Descriptor
	peer routing.Peer
}

type fetchFailure struct {
	err  error
	peer routing.Peer
}

func (r *Registry) raceFetch(ctx context.Context, iterator *routing.Iterator, dist oci.DistributionPath) (fetchResponse, error) {
	_ = "STUB: not implemented"
	return *new(fetchResponse), nil
}

// We only want to return early when there are no inflight requests.

// Remove context to indicate fetch is not inflight.

// Remove context so successful request is not cancelled.

func (r *Registry) manifestHandler(ctx context.Context, dist oci.DistributionPath, rw httpx.ResponseWriter) {
	_ = "STUB: not implemented"
	return
}

func (r *Registry) blobHandler(ctx context.Context, dist oci.DistributionPath, rw httpx.ResponseWriter) {
	_ = "STUB: not implemented"
	return
}

func fetchChannel(ctx context.Context, hedger *resilient.Hedger, iterator *routing.Iterator) (<-chan any, chan<- bool) {
	_ = "STUB: not implemented"
	return nil, nil
}

// We dont want to trigger fetch more than want hedger would.

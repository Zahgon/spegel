package oci

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"github.com/spegel-org/spegel/internal/option"
)

const (
	HeaderDockerDigest = "Docker-Content-Digest"
	HeaderNamespace    = "OCI-Namespace"
)

type ClientConfig struct {
	TLSClientConfig *tls.Config
}

type ClientOption = option.Option[ClientConfig]

func WithTLS(rootCAs *x509.CertPool, certificates []tls.Certificate) ClientOption {
	_ = "STUB: not implemented"
	return *new(ClientOption)
}

type Client struct {
	httpClient *http.Client
	tokenCache sync.Map
}

func NewClient(opts ...ClientOption) (*Client, error) { _ = "STUB: not implemented"; return nil, nil }

type CommonConfig struct {
	Mirror   *url.URL
	Header   http.Header
	Username string
	Password string
}

type PullConfig struct {
	CommonConfig
	Platform ocispec.Platform
}

type PullOption = option.Option[PullConfig]

func WithPullMirror(mirror *url.URL) PullOption { _ = "STUB: not implemented"; return *new(PullOption) }

func WithPullHeader(header http.Header) PullOption {
	_ = "STUB: not implemented"
	return *new(PullOption)
}

func WithPullBasicAuth(username, password string) PullOption {
	_ = "STUB: not implemented"
	return *new(PullOption)
}

func WithPullPlatform(platform ocispec.Platform) PullOption {
	_ = "STUB: not implemented"
	return *new(PullOption)
}

type FetchOption = option.Option[CommonConfig]

func WithFetchMirror(mirror *url.URL) FetchOption {
	_ = "STUB: not implemented"
	return *new(FetchOption)
}

func WithFetchHeader(k, v string) FetchOption { _ = "STUB: not implemented"; return *new(FetchOption) }

func WithFetchBasicAuth(username, password string) FetchOption {
	_ = "STUB: not implemented"
	return *new(FetchOption)
}

type PullMetric struct {
	Digest        digest.Digest
	ContentType   string
	ContentLength int64
	Duration      time.Duration
}

func (c *Client) Pull(ctx context.Context, img Image, opts ...PullOption) ([]PullMetric, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Right now we are just discarding the contents because we do not have a writable store.

func (c *Client) Fetch(ctx context.Context, dist DistributionPath, opts ...FetchOption) (io.ReadCloser, ocispec.Descriptor, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser), *new(ocispec.Descriptor), nil
}

//nolint: errcheck // We know it will be a string.

// Handle optional headers for blobs.

func getBearerToken(ctx context.Context, client *http.Client, repository, wwwAuth string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func DescriptorFromHeader(header http.Header) (ocispec.Descriptor, error) {
	_ = "STUB: not implemented"
	return *new(ocispec.Descriptor), nil
}

func WriteDescriptorToHeader(desc ocispec.Descriptor, header http.Header) {
	_ = "STUB: not implemented"
	return
}

package web

import (
	"embed"
	"html/template"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"github.com/go-logr/logr"

	"github.com/spegel-org/spegel/internal/option"
	"github.com/spegel-org/spegel/pkg/httpx"
	"github.com/spegel-org/spegel/pkg/oci"
	"github.com/spegel-org/spegel/pkg/registry"
	"github.com/spegel-org/spegel/pkg/routing"
)

//go:embed templates/*
var templatesFS embed.FS

type WebConfig struct {
	OCIClient *oci.Client
	Filters   []oci.Filter
}

type WebOption = option.Option[WebConfig]

func WithOCIClient(ociClient *oci.Client) WebOption {
	_ = "STUB: not implemented"
	return *new(WebOption)
}

func WithRegistryFilters(filters []oci.Filter) WebOption {
	_ = "STUB: not implemented"
	return *new(WebOption)
}

type Web struct {
	mirror    *url.URL
	router    *routing.P2PRouter
	ociClient *oci.Client
	ociStore  oci.Store
	tmpls     *template.Template
	reg       *registry.Registry
	filters   []oci.Filter
}

func NewWeb(router *routing.P2PRouter, ociStore oci.Store, reg *registry.Registry, mirror *url.URL, opts ...WebOption) (*Web, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (w *Web) Handler(log logr.Logger) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

func (w *Web) indexHandler(rw httpx.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

type LibP2P struct {
	ID string `json:"id"`
}

type Metadata struct {
	LibP2P LibP2P `json:"libp2p"`
}

func (w *Web) metaDataHandler(rw httpx.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

type statsData struct {
	LocalAddresses    []netip.Addr
	Images            []oci.Image
	Peers             []routing.Peer
	MirrorLastSuccess time.Duration
}

func (w *Web) statsHandler(rw httpx.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

type pullResult struct {
	Identifier string
	Type       string
	Size       int64
	Duration   time.Duration
}

type measureResult struct {
	LookupResults []routing.LookupResult
	PullResults   []pullResult
	PeerDuration  time.Duration
	PullDuration  time.Duration
	PullSize      int64
}

func (w *Web) measureHandler(rw httpx.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	// Parse image name.
	return
}

// Pull the image and measure performance.

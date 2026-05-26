package oci

import (
	"context"
	"io"
	"sync"

	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

var _ Store = &Memory{}

type Memory struct {
	descs  map[digest.Digest]ocispec.Descriptor
	blobs  map[digest.Digest][]byte
	tags   map[string]digest.Digest
	images []Image
	mx     sync.RWMutex
}

func NewMemory() *Memory { _ = "STUB: not implemented"; return nil }

func (m *Memory) Name() string { _ = "STUB: not implemented"; return "" }

func (m *Memory) Subscribe(ctx context.Context) (<-chan OCIEvent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Memory) ListImages(ctx context.Context) ([]Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Memory) ListContent(ctx context.Context) ([][]Reference, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Memory) Resolve(ctx context.Context, ref string) (digest.Digest, error) {
	_ = "STUB: not implemented"
	return *new(digest.Digest), nil
}

func (m *Memory) Descriptor(ctx context.Context, dgst digest.Digest) (ocispec.Descriptor, error) {
	_ = "STUB: not implemented"
	return *new(ocispec.Descriptor), nil
}

func (m *Memory) Open(ctx context.Context, dgst digest.Digest) (io.ReadSeekCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadSeekCloser), nil
}

func (m *Memory) AddImage(img Image) { _ = "STUB: not implemented"; return }

func (m *Memory) Write(desc ocispec.Descriptor, b []byte) error {
	_ = "STUB: not implemented"
	return nil
}

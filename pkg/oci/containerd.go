package oci

import (
	"context"
	"io"
	"net/url"

	"github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/core/events"
	"github.com/go-logr/logr"
	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"github.com/spegel-org/spegel/internal/option"
)

const (
	backupDir       = "_backup"
	listImageFilter = `name~="^.+/"`
)

type ContainerdConfig struct {
	ContentPath string
}

type ContainerdOption = option.Option[ContainerdConfig]

func WithContentPath(path string) ContainerdOption {
	_ = "STUB: not implemented"
	return *new(ContainerdOption)
}

var _ Store = &Containerd{}

type Containerd struct {
	client       *client.Client
	mediaTypeIdx *lru.Cache[digest.Digest, string]
	contentPath  string
}

func NewContainerd(ctx context.Context, sock, namespace string, opts ...ContainerdOption) (*Containerd, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Containerd) Close() error { _ = "STUB: not implemented"; return nil }

func (c *Containerd) Name() string { _ = "STUB: not implemented"; return "" }

func (c *Containerd) ListImages(ctx context.Context) ([]Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Remove duplicate digest images that already have tags.

func (c *Containerd) ListContent(ctx context.Context) ([][]Reference, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Containerd) Resolve(ctx context.Context, ref string) (digest.Digest, error) {
	_ = "STUB: not implemented"
	return *new(digest.Digest), nil
}

func (c *Containerd) Descriptor(ctx context.Context, dgst digest.Digest) (ocispec.Descriptor, error) {
	_ = "STUB: not implemented"
	return *new(ocispec.Descriptor), nil
}

func (c *Containerd) Open(ctx context.Context, dgst digest.Digest) (io.ReadSeekCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadSeekCloser), nil
}

func (c *Containerd) Subscribe(ctx context.Context) (<-chan OCIEvent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Populate the content index.

// Required so that the event channel closes in case containerd is restarted.

func (c *Containerd) handleEvent(ctx context.Context, envelope events.Envelope, contentIdx map[digest.Digest][]Reference) ([]OCIEvent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Just advertise the image if it is a tag reference.

// Walk the image to index its content.

// Just advertise the image if it is a tag reference.

// Advertise deletion of images content if it no longer exists.

// Delete events are sent before garbage collection is run.

// Create delete events for contents that has been removed.

func contentLabelsToReferences(l map[string]string, dgst digest.Digest) ([]Reference, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Refer to containerd registry configuration documentation for more information about required configuration.
// https://github.com/containerd/containerd/blob/main/docs/cri/config.md#registry-configuration
// https://github.com/containerd/containerd/blob/main/docs/hosts.md#registry-configuration---examples
func AddMirrorConfiguration(ctx context.Context, configPath string, mirroredRegistries, mirrorTargets []string, resolveTags, prependExisting bool, username, password string) error {
	_ = "STUB: not implemented"
	return nil
}

// Parse and verify mirror urls.

// Backup and clear configgurrationn.

// Write mirror configuration

// If we are prepending we also want to keep files like certificates that may be referenced.

func CleanupMirrorConfiguration(ctx context.Context, configPath string) error {
	_ = "STUB: not implemented"
	return nil
}

// If backup directory does not exist it means mirrors was never configured or cleanup has already run.

// Remove everything except _backup

// Move content from backup directory

// Remove backup directory to indicate that cleanup has been run.

func backupConfig(log logr.Logger, configPath string) error { _ = "STUB: not implemented"; return nil }

func clearConfig(configPath string) error { _ = "STUB: not implemented"; return nil }

func templateHosts(parsedMirrorRegistry url.URL, parsedMirrorTargets []url.URL, capabilities []string, username, password string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func existingHosts(configPath string, parsedMirrorRegistry url.URL) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func dirExists(path string) (bool, error) { _ = "STUB: not implemented"; return false, nil }

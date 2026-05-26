package oci

import (
	digest "github.com/opencontainers/go-digest"

	"github.com/spegel-org/spegel/internal/option"
)

const (
	DefaultRegistry  = "docker.io"
	DefaultNamespace = "library"
	DefaultTag       = "latest"
)

type Image struct {
	Reference
}

func NewImage(registry, repository, tag string, dgst digest.Digest) (Image, error) {
	_ = "STUB: not implemented"
	return *new(Image), nil
}

// TagName returns the full tag reference string if tag is set.
func (i Image) TagName() (string, bool) { _ = "STUB: not implemented"; return "", false }

// DistributionPath returns the distribution path for the images top layer.
func (i Image) DistributionPath(scheme, method string) (DistributionPath, error) {
	_ = "STUB: not implemented"
	return *new(DistributionPath), nil
}

type ParseImageConfig struct {
	Digest        digest.Digest
	RequireDigest bool
	Strict        bool
}

type ParseImageOption = option.Option[ParseImageConfig]

// WithDigest adds an additional digest outside of the parsed string.
func WithDigest(dgst digest.Digest) ParseImageOption {
	_ = "STUB: not implemented"
	return *new(ParseImageOption)
}

// AllowTagOnly disables enforcement of digest in parsed image.
func AllowTagOnly() ParseImageOption { _ = "STUB: not implemented"; return *new(ParseImageOption) }

// AllowDefaults disables strict validation of image references and appends defaults.
func AllowDefaults() ParseImageOption { _ = "STUB: not implemented"; return *new(ParseImageOption) }

// ParseImage parses the image reference.
func ParseImage(s string, opts ...ParseImageOption) (Image, error) {
	_ = "STUB: not implemented"
	return *new(Image), nil
}

func parseImage(s string) (string, string, string, digest.Digest, error) {
	_ = "STUB: not implemented"
	return "", "", "", *new(digest.Digest), nil
}

func isRegistry(s string) (bool, error) { _ = "STUB: not implemented"; return false, nil }

// When parsing IPV6 URLs square brackets are not enforced.
// https://github.com/golang/go/issues/75223

// Single label domains without port that are not localhost is not a registry.

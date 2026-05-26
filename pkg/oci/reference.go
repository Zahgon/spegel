package oci

import (
	"github.com/opencontainers/go-digest"
)

// Reference represents the lowest level of reference to OCI content.
type Reference struct {
	Registry   string
	Repository string
	Tag        string
	Digest     digest.Digest
}

func (r Reference) String() string { _ = "STUB: not implemented"; return "" }

// Validate checks that the contents of the reference is valid.
func (r Reference) Validate() error { _ = "STUB: not implemented"; return nil }

// Identifier returns the digest if set or alternatively if not the full image reference with the tag.
func (r Reference) Identifier() string { _ = "STUB: not implemented"; return "" }

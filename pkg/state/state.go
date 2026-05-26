package state

import (
	"context"

	"github.com/spegel-org/spegel/internal/option"
	"github.com/spegel-org/spegel/pkg/oci"
	"github.com/spegel-org/spegel/pkg/routing"
)

type TrackerConfig struct {
	Filters []oci.Filter
}

type TrackerOption = option.Option[TrackerConfig]

func WithRegistryFilters(filters []oci.Filter) TrackerOption {
	_ = "STUB: not implemented"
	return *new(TrackerOption)
}

func Track(ctx context.Context, ociStore oci.Store, router routing.Router, opts ...TrackerOption) error {
	_ = "STUB: not implemented"
	return nil
}

// Start subscribing to not miss events.

// Initial advertisement of all content.

// TODO(phillebaba): Apply filtering on parent image tag.

// Watch for OCI events.

func handleEvent(ctx context.Context, router routing.Router, event oci.OCIEvent, filters []oci.Filter) error {
	_ = "STUB: not implemented"
	return nil
}

func allReferencesMatchFilter(refs []oci.Reference, filters []oci.Filter) bool {
	_ = "STUB: not implemented"
	return false
}

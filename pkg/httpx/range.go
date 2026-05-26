package httpx

import (
	"net/http"
)

// Expected unit of range and content range headers.
const RangeUnit = "bytes"

// Range represents a range header.
// Both start and end are optional to support parsing without known content size.
type Range struct {
	Start *int64 `json:"start"`
	End   *int64 `json:"end"`
}

// ParseRangeHeader parses header according to RFC 9110.
func ParseRangeHeader(header http.Header) (*Range, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Validate checks the content of range.
func (rng Range) Validate() error { _ = "STUB: not implemented"; return nil }

// String returns range content as formatted header value.
func (rng Range) String() string { _ = "STUB: not implemented"; return "" }

// Clone returns a deep copy of the range.
func (rng *Range) Clone() *Range { _ = "STUB: not implemented"; return nil }

// ContentRange represents a content range header.
type ContentRange struct {
	Start int64
	End   int64
	Size  int64
}

// ContentRangeFromRange returns a content range from a given range and content size.
// Start and end are normalized based on the given size and verified to be within bounds.
func ContentRangeFromRange(rng Range, size int64) (ContentRange, error) {
	_ = "STUB: not implemented"
	return *new(ContentRange), nil
}

// Suffix length range.

// Offset with unknown size.

// Known start and end range.

// String returns content range content as formatted header value.
func (crng ContentRange) String() string { _ = "STUB: not implemented"; return "" }

// Length returns the byte size of the content within the range.
// This should not be confused with size which is the total size of the content.
func (crng ContentRange) Length() int64 { _ = "STUB: not implemented"; return 0 }

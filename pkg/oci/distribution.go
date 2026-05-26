package oci

import (
	"net/http"
	"net/url"
	"regexp"

	"github.com/spegel-org/spegel/pkg/httpx"
)

var (
	repoRegexStr        = `([a-z0-9]+(?:(?:\.|_|__|-+)[a-z0-9]+)*(?:\/[a-z0-9]+(?:(?:\.|_|__|-+)[a-z0-9]+)*)*)`
	tagRegexStr         = `([a-zA-Z0-9_][a-zA-Z0-9._-]{0,127})`
	repoRegex           = regexp.MustCompile(`^` + repoRegexStr + `$`)
	tagRegex            = regexp.MustCompile(`^` + tagRegexStr + `$`)
	manifestRegexTag    = regexp.MustCompile(`/v2/` + repoRegexStr + `/manifests/` + tagRegexStr + `$`)
	manifestRegexDigest = regexp.MustCompile(`/v2/` + repoRegexStr + `/manifests/(.*)`)
	blobsRegexDigest    = regexp.MustCompile(`/v2/` + repoRegexStr + `/blobs/(.*)`)
)

// DistributionKind represents the kind of content.
type DistributionKind string

const (
	DistributionKindManifest = "manifests"
	DistributionKindBlob     = "blobs"
)

// DistributionPath contains the individual parameters from a OCI distribution spec request.
type DistributionPath struct {
	Reference
	Range  *httpx.Range
	Scheme string
	Method string
	Kind   DistributionKind
}

func NewDistributionPath(ref Reference, kind DistributionKind, scheme, method string, rng *httpx.Range) (DistributionPath, error) {
	_ = "STUB: not implemented"
	return *new(DistributionPath), nil
}

// Validate returns an error if parameter combinations are incorrect.
func (d DistributionPath) Validate() error { _ = "STUB: not implemented"; return nil }

// URL returns the reconstructed URL containing the path and query parameters.
func (d DistributionPath) URL() *url.URL { _ = "STUB: not implemented"; return nil }

// Clone returns a deep copy of the distribution path.
func (d DistributionPath) Clone() DistributionPath {
	_ = "STUB: not implemented"
	return *new(DistributionPath)
}

// ParseDistributionPath gets the parameters from a URL which conforms with the OCI distribution spec.
// It returns a distribution path which contains all the individual parameters.
// https://github.com/opencontainers/distribution-spec/blob/main/spec.md
func ParseDistributionPath(req *http.Request) (DistributionPath, error) {
	_ = "STUB: not implemented"
	return *new(DistributionPath), nil
}

var _ httpx.ResponseError = &DistributionError{}

type DistributionErrorCode string

const (
	ErrCodeBlobUnknown         DistributionErrorCode = "BLOB_UNKNOWN"
	ErrCodeBlobUploadInvalid   DistributionErrorCode = "BLOB_UPLOAD_INVALID"
	ErrCodeBlobUploadUnknown   DistributionErrorCode = "BLOB_UPLOAD_UNKNOWN"
	ErrCodeDigestInvalid       DistributionErrorCode = "DIGEST_INVALID"
	ErrCodeManifestBlobUnknown DistributionErrorCode = "MANIFEST_BLOB_UNKNOWN"
	ErrCodeManifestInvalid     DistributionErrorCode = "MANIFEST_INVALID"
	ErrCodeManifestUnknown     DistributionErrorCode = "MANIFEST_UNKNOWN"
	ErrCodeNameInvalid         DistributionErrorCode = "NAME_INVALID"
	ErrCodeNameUnknown         DistributionErrorCode = "NAME_UNKNOWN"
	ErrCodeSizeInvalid         DistributionErrorCode = "SIZE_INVALID"
	ErrCodeUnauthorized        DistributionErrorCode = "UNAUTHORIZED"
	ErrCodeDenied              DistributionErrorCode = "DENIED"
	ErrCodeUnsupported         DistributionErrorCode = "UNSUPPORTED"
	ErrCodeTooManyRequests     DistributionErrorCode = "TOOMANYREQUESTS"
)

type DistributionError struct {
	Code    DistributionErrorCode `json:"code"`
	Detail  any                   `json:"detail,omitempty"`
	Message string                `json:"message,omitempty"`
}

func NewDistributionError(code DistributionErrorCode, message string, detail any) *DistributionError {
	_ = "STUB: not implemented"
	return nil
}

func (e *DistributionError) Error() string { _ = "STUB: not implemented"; return "" }

func (e *DistributionError) ResponseBody() ([]byte, string, error) {
	_ = "STUB: not implemented"
	return nil, "", nil
}

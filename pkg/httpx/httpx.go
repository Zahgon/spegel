package httpx

import (
	"io"
	"net/http"
)

// BaseClient returns a http client with reasonable defaults set.
func BaseClient() *http.Client { _ = "STUB: not implemented"; return nil }

// BaseTransport returns a http transport with reasonable defaults set.
func BaseTransport() *http.Transport { _ = "STUB: not implemented"; return nil }

const (
	// MaxReadBytes is the maximum amount of bytes read when draining a response or reading error message.
	MaxReadBytes = 512 * 1024
)

// DrainAndCloses empties the body buffer before closing the body.
func DrainAndClose(rc io.ReadCloser) error { _ = "STUB: not implemented"; return nil }

package httpx

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
)

type ResponseWriter interface {
	http.ResponseWriter
	WriteError(statusCode int, err error)
	Error() error
	Status() int
	Size() int64
	SetAttrs(key string, value any)
	HeadersWritten() bool
}

var (
	_ http.ResponseWriter = &response{}
	_ http.Flusher        = &response{}
	_ http.Hijacker       = &response{}
	_ io.ReaderFrom       = &response{}
	_ ResponseWriter      = &response{}
)

type response struct {
	http.ResponseWriter
	error       error
	attrs       map[string]any
	method      string
	status      int
	size        int64
	wroteHeader bool
}

func (r *response) WriteHeader(statusCode int) { _ = "STUB: not implemented"; return }

func (r *response) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (r *response) WriteError(statusCode int, err error) { _ = "STUB: not implemented"; return }

func (r *response) Flush() {
	_ = "STUB: not implemented"
	// nolint: errcheck // No method to throw the error.
	return
}

func (r *response) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	_ = "STUB: not implemented"
	//nolint: errcheck // No method to throw the error.
	return *new(net.Conn), nil, nil
}

func (r *response) ReadFrom(rd io.Reader) (int64, error) { _ = "STUB: not implemented"; return 0, nil }

func (r *response) Unwrap() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

func (r *response) Status() int { _ = "STUB: not implemented"; return 0 }

func (r *response) Error() error { _ = "STUB: not implemented"; return nil }

func (r *response) Size() int64 { _ = "STUB: not implemented"; return 0 }

func (r *response) SetAttrs(key string, value any) { _ = "STUB: not implemented"; return }

func (r *response) HeadersWritten() bool { _ = "STUB: not implemented"; return false }

// NewRecorder returns a response writer using a recorder along with the recorder.
func NewRecorder() (ResponseWriter, *httptest.ResponseRecorder) {
	_ = "STUB: not implemented"
	return *new(ResponseWriter), nil
}

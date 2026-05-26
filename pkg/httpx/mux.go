package httpx

import (
	"net/http"

	"github.com/go-logr/logr"
)

type HandlerFunc func(rw ResponseWriter, req *http.Request)

type ServeMux struct {
	mux *http.ServeMux
	log logr.Logger
}

func NewServeMux(log logr.Logger) *ServeMux { _ = "STUB: not implemented"; return nil }

func (s *ServeMux) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (s *ServeMux) Handle(pattern string, handler HandlerFunc) { _ = "STUB: not implemented"; return }

// Ignore logging requests to readyz and livez to reduce log noise

func GetClientIP(req *http.Request) string { _ = "STUB: not implemented"; return "" }

func metricsFriendlyPath(pattern string) string { _ = "STUB: not implemented"; return "" }

package web

import (
	"github.com/spegel-org/spegel/pkg/httpx"
)

var _ httpx.ResponseError = &HTMLResponseError{}

type HTMLResponseError struct {
	error
}

func NewHTMLResponseError(err error) *HTMLResponseError { _ = "STUB: not implemented"; return nil }

func (e *HTMLResponseError) ResponseBody() ([]byte, string, error) {
	_ = "STUB: not implemented"
	return nil, "", nil
}

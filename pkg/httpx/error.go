package httpx

type ResponseError interface {
	error
	ResponseBody() ([]byte, string, error)
}

var _ ResponseError = &BasicResponseError{}

type BasicResponseError struct {
	Body string
}

func NewBasicResponseError(body string) *BasicResponseError { _ = "STUB: not implemented"; return nil }

func (e *BasicResponseError) Error() string { _ = "STUB: not implemented"; return "" }

func (e *BasicResponseError) ResponseBody() ([]byte, string, error) {
	_ = "STUB: not implemented"
	return nil, "", nil
}

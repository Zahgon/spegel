package httpx

import (
	"net/http"
)

type StatusError struct {
	Message       string
	ExpectedCodes []int
	StatusCode    int
}

func (e *StatusError) Error() string { _ = "STUB: not implemented"; return "" }

func CheckResponseStatus(resp *http.Response, expectedCodes ...int) error {
	_ = "STUB: not implemented"
	return nil
}

func getErrorMessage(resp *http.Response) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

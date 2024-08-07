package transport

import (
	"errors"
	"net/http"
)

var ErrUnsupportedRequest = errors.New("unsupported request")

type Transport interface {
	Do(req *http.Request) (*http.Response, error)
}

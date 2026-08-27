package httperr

import (
	"errors"
	"net/http"
)

type HTTPError struct {
	Message    string
	HTTPStatus int
	Internal   error
}

func New(message string, status int) *HTTPError {
	return &HTTPError{Message: message, HTTPStatus: status}
}

func (e *HTTPError) Error() string { return e.Message }

func (e *HTTPError) Wrap(err error) *HTTPError {
	cp := *e
	cp.Internal = err
	return &cp
}

func (e *HTTPError) Unwrap() error { return e.Internal }

func From(err error) *HTTPError {
	if err == nil {
		return nil
	}
	var he *HTTPError
	if errors.As(err, &he) {
		return he
	}
	return &HTTPError{
		Message:    "Something went wrong",
		HTTPStatus: http.StatusInternalServerError,
		Internal:   err,
	}
}

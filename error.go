package httpx

import (
	"encoding/json"
	"net/http"
)

type HTTPError struct {
	StatusCode int    `json:"statusCode,omitempty"`
	Message    string `json:"message,omitempty"`
}

func NewHTTPError(statusCode int, msg string) *HTTPError {
	return &HTTPError{StatusCode: statusCode, Message: msg}
}

func (err *HTTPError) Error() string {
	return err.Message
}

func Error(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	if httpErr, ok := err.(*HTTPError); ok {
		code = httpErr.StatusCode
	}
	http.Error(w, err.Error(), code)
}

func ErrorJSON(w http.ResponseWriter, err error) error {
	h := w.Header()
	h.Del("Content-Length")
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")

	encoder := json.NewEncoder(w)

	if httpErr, ok := err.(*HTTPError); ok {
		w.WriteHeader(httpErr.StatusCode)
		return encoder.Encode(httpErr)
	}

	w.WriteHeader(http.StatusInternalServerError)
	return encoder.Encode(HTTPError{
		StatusCode: http.StatusInternalServerError,
		Message:    err.Error(),
	})
}

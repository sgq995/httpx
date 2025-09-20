package main

import (
	"errors"
	"net/http"

	"segoqu.com/httpx/schema"
)

type requestBody struct {
	Secret string `json:"secret"`
}

func (r *requestBody) Validate() error {
	if r.Secret != "test" {
		return errors.New(`body: expected secret == "test"`)
	}
	return nil
}

func nop(w http.ResponseWriter, r *http.Request) {}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /example/{$}", nop)
	mux.Handle("POST /example/{$}", schema.Validate(
		http.HandlerFunc(nop),
		schema.WithErrorHandler(schema.JSONErrorHandler),
		schema.WithBody(schema.NewJSONValidator[*requestBody]()),
	))

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	server.ListenAndServe()
}

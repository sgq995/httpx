package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type RequestValidator func(r *http.Request) error

func PathValue(name string, validators ...Validator[string]) RequestValidator {
	return func(r *http.Request) error {
		value := r.PathValue(name)

		var errs []error
		for _, validate := range validators {
			errs = append(errs, FieldError(name, validate(value)))
		}

		return errors.Join(errs...)
	}
}

func FormValue(name string, validators ...Validator[string]) RequestValidator {
	return func(r *http.Request) error {
		value := r.FormValue(name)

		var errs []error
		for _, validate := range validators {
			errs = append(errs, FieldError(name, validate(value)))
		}

		return errors.Join(errs...)
	}
}

func Body(validate Validator[[]byte]) RequestValidator {
	return func(r *http.Request) error {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return fmt.Errorf("body: %w", err)
		}
		r.Body = io.NopCloser(bytes.NewBuffer(body))
		return validate(body)
	}
}

type ErrorHandler func(w http.ResponseWriter, r *http.Request, errs []error)

func DefaultErrorHandler(w http.ResponseWriter, r *http.Request, errs []error) {
	err := errors.Join(errs...)
	http.Error(w, err.Error(), http.StatusBadRequest)
}

func JSONErrorHandler(w http.ResponseWriter, r *http.Request, errs []error) {
	h := w.Header()
	h.Del("Content-Length")
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusBadRequest)

	e := []string{}
	for _, err := range errs {
		e = append(e, err.Error())
	}

	json.NewEncoder(w).Encode(map[string]any{
		"errors": e,
	})
}

type validatorMiddleware struct {
	validators  []RequestValidator
	handleError ErrorHandler
}

type option func(*validatorMiddleware)

func Validate(next http.Handler, options ...option) http.Handler {
	m := validatorMiddleware{}

	for _, opt := range options {
		opt(&m)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var errs []error
		for _, validate := range m.validators {
			if err := validate(r); err != nil {
				errs = append(errs, err)
			}
		}

		if len(errs) == 0 {
			next.ServeHTTP(w, r)
			return
		}

		if m.handleError == nil {
			DefaultErrorHandler(w, r, errs)
			return
		}

		m.handleError(w, r, errs)
	})
}

func WithErrorHandler(handleError ErrorHandler) option {
	return func(vm *validatorMiddleware) {
		vm.handleError = handleError
	}
}

func WithPathValue(name string, validators ...Validator[string]) option {
	return func(vm *validatorMiddleware) {
		vm.validators = append(vm.validators, PathValue(name, validators...))
	}
}

func WithFormValue(name string, validators ...Validator[string]) option {
	return func(vm *validatorMiddleware) {
		vm.validators = append(vm.validators, FormValue(name, validators...))
	}
}

func WithBody(validate Validator[[]byte]) option {
	return func(vm *validatorMiddleware) {
		vm.validators = append(vm.validators, Body(validate))
	}
}

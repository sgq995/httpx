package schema

import (
	"encoding/json"
	"fmt"
)

func ValidateMinLength(value string, min int) error {
	if len(value) < min {
		return fmt.Errorf("min length is %d", min)
	}

	return nil
}

func ValidateMaxLength(value string, max int) error {
	if len(value) > max {
		return fmt.Errorf("max length is %d", max)
	}

	return nil
}

func ValidateLength(value string, length int) error {
	if len(value) != length {
		return fmt.Errorf("length should be %d", length)
	}

	return nil
}

type ValueObject interface {
	Validate() error
}

func ValidateJSON[T ValueObject](value []byte) error {
	var v T
	err := json.Unmarshal(value, &v)
	if err != nil {
		return err
	}
	return v.Validate()
}

type Validator[T any] func(value T) error

func NewMinLengthValidator(min int) Validator[string] {
	return func(value string) error {
		return ValidateMinLength(value, min)
	}
}

func NewMaxLengthValidator(max int) Validator[string] {
	return func(value string) error {
		return ValidateMaxLength(value, max)
	}
}

func NewLengthValidator(length int) Validator[string] {
	return func(value string) error {
		return ValidateLength(value, length)
	}
}

func NewJSONValidator[T ValueObject]() Validator[[]byte] {
	return ValidateJSON[T]
}

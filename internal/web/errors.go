package web

import (
	"errors"
	"fmt"
)

// BusinessError is the Go equivalent of the Java BusinessException.
type BusinessError struct {
	Code    int
	Message string
	Err     error
}

func (e *BusinessError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *BusinessError) Unwrap() error { return e.Err }

func NewBusiness(message string) *BusinessError {
	return &BusinessError{Code: ResultErrorCode, Message: message}
}

func NewBusinessCode(code int, message string) *BusinessError {
	return &BusinessError{Code: code, Message: message}
}

func WrapBusiness(message string, err error) *BusinessError {
	return &BusinessError{Code: ResultErrorCode, Message: message, Err: err}
}

// AsBusiness extracts a BusinessError from an error chain.
func AsBusiness(err error) (*BusinessError, bool) {
	var be *BusinessError
	if errors.As(err, &be) {
		return be, true
	}
	return nil, false
}

func MustBusiness(err error) error {
	if err == nil {
		return nil
	}
	return err
}

func Errorf(format string, args ...any) *BusinessError {
	return NewBusiness(fmt.Sprintf(format, args...))
}

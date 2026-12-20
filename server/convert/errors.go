package convert

import "errors"

type TransientError struct {
	Message string
	Err     error
}

func (e *TransientError) Error() string {
	return e.Message
}

func (e *TransientError) Unwrap() error {
	return e.Err
}

type PermanentError struct {
	Message string
	Err     error
}

func (e *PermanentError) Error() string {
	return e.Message
}

func (e *PermanentError) Unwrap() error {
	return e.Err
}

func IsTransient(err error) bool {
	var transient *TransientError
	return errors.As(err, &transient)
}

func IsPermanent(err error) bool {
	var permanent *PermanentError
	return errors.As(err, &permanent)
}

func transient(message string, err error) error {
	return &TransientError{Message: message, Err: err}
}

func permanent(message string, err error) error {
	return &PermanentError{Message: message, Err: err}
}

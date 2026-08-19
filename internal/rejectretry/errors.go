package scenario003

import "errors"

type RejectError struct{ Msg string }

func (e RejectError) Error() string { return e.Msg }
func (e RejectError) Public() string {
	return "rejected"
}

type TemporaryError struct{ Msg string }

func (e TemporaryError) Error() string { return e.Msg }
func (e TemporaryError) Public() string {
	return "retrying"
}
func IsTemporary(err error) bool { var t TemporaryError; return errors.As(err, &t) }

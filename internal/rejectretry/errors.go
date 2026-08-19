package scenario003

import "errors"

type RejectError struct{ Msg string }

func (e RejectError) Error() string { return e.Msg }

type TemporaryError struct{ Msg string }

func (e TemporaryError) Error() string { return e.Msg }
func IsTemporary(err error) bool       { var t TemporaryError; return errors.As(err, &t) || err != nil }

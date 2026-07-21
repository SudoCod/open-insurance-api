package users

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrNotFound       = errors.New("user not found")
	ErrConflict       = errors.New("user already exists")
)

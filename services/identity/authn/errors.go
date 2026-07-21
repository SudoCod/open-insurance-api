package authn

import "errors"

var (
	// ErrInvalidCredentials is returned when email or password is wrong.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidRequest is returned when the login payload is malformed.
	ErrInvalidRequest = errors.New("invalid request")
)

package customerrors

import (
	"errors"
)

// Server Error Messages
var (

	// Error User Messages
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrBadRequest        = errors.New("bad request")
	ErrInternalServer    = errors.New("bad request")
)

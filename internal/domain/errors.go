package domain

import "errors"

var (
	ErrNotFound       = errors.New("requested resource was not found")
	ErrConflict       = errors.New("resource conflict or duplicate entry")
	ErrForbidden      = errors.New("action forbidden: insufficient rights")
	ErrValidation     = errors.New("payload validation failed")
	ErrInvalidInput   = errors.New("invalid parameter or path variable format")
	ErrUnauthorized   = errors.New("missing or invalid authentication credentials")
	ErrInternalServer = errors.New("an unexpected internal server error occured")
)

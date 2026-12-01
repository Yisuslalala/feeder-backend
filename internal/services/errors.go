package services

import "errors"

var (
	ErrMacAddressRequired  = errors.New("mac_address is required")
	ErrInvalidMacAddress   = errors.New("invalid mac_address")
	ErrFeederAlreadyExists = errors.New("feeder already exists")
	ErrEmailAlreadyExists  = errors.New("email already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrHouseIDRequired     = errors.New("house_id is required")
	ErrHouseNotFound       = errors.New("house not found")
)

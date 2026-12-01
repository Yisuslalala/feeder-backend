package repositories

import "errors"

var (
	ErrDuplicate           = errors.New("duplicate record")
	ErrForeignKeyViolation = errors.New("referenced record does not exist")
)

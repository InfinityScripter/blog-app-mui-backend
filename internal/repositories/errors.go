// Package repositories holds the errors that every repository returns.
package repositories

import (
	"errors"
)

var (
	// ErrNotFound means that the row does not exist.
	ErrNotFound = errors.New("not found")
	// ErrDuplicate means that a unique index refused the row.
	ErrDuplicate = errors.New("duplicate key")
)

package domain

import "errors"

// Domain sentinel errors. Boundary layers (HTTP handlers, repositories, clients)
// match these with errors.Is and map them to their transport- or storage-
// specific representations — never by comparing error strings.
var (
	// ErrTodoNotFound is returned when a Todo cannot be located by its identifier.
	ErrTodoNotFound = errors.New("todo not found")
	// ErrEmptyTitle is returned when a Todo is constructed or updated without a title.
	ErrEmptyTitle = errors.New("todo title must not be empty")
	// ErrInvalidStatus is returned when a Todo is given an unrecognized status.
	ErrInvalidStatus = errors.New("todo status is invalid")
)

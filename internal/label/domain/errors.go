package domain

import "errors"

// Domain sentinel errors. Boundary layers (repositories, and later HTTP handlers
// and clients) match these with errors.Is and map them to their storage- or
// transport-specific representations — never by comparing error strings.
var (
	// ErrLabelNotFound is returned when a Label cannot be located by its identifier.
	ErrLabelNotFound = errors.New("label not found")
	// ErrEmptyName is returned when a Label is constructed or updated without a name.
	ErrEmptyName = errors.New("label name must not be empty")
	// ErrInvalidColour is returned when a Label is given a malformed colour.
	ErrInvalidColour = errors.New("label colour is invalid")
)

package domain

import (
	"strings"

	"github.com/google/uuid"
)

// NewLabel constructs a valid Label, enforcing the domain invariants: the name
// must be non-empty (after trimming) and the colour must be a well-formed hex
// RGB value. It returns a domain sentinel error (ErrEmptyName, ErrInvalidColour)
// when an invariant is violated.
//
// Unlike NewTodo, a Label carries no timestamps, so no clock is injected.
func NewLabel(name string, colour Colour) (Label, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Label{}, ErrEmptyName
	}
	if !colour.Valid() {
		return Label{}, ErrInvalidColour
	}

	return Label{
		ID:     uuid.New(),
		Name:   name,
		Colour: colour,
	}, nil
}

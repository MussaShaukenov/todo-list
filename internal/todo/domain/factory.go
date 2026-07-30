package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// NewTodo constructs a valid Todo, applying defaults and enforcing the domain
// invariants: the title must be non-empty and the status must be recognized.
// A blank status defaults to StatusTodo. It returns a domain sentinel error
// (ErrEmptyTitle, ErrInvalidStatus) when an invariant is violated.
//
// now is passed in rather than read from the clock inside the constructor so
// callers stay deterministic and testable.
func NewTodo(title, description string, status Status, now time.Time) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Todo{}, ErrEmptyTitle
	}

	if status == "" {
		status = StatusTodo
	}
	if !status.Valid() {
		return Todo{}, ErrInvalidStatus
	}

	return Todo{
		ID:          uuid.New(),
		Title:       title,
		Description: description,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

package domain

import (
	"strings"
	"time"
)

// TodoUpdate carries the fields that may be changed on an existing Todo. Each
// field is a pointer so that nil means "leave unchanged", letting callers apply
// partial updates without confusing an omitted field with an explicit zero value.
type TodoUpdate struct {
	Title       *string
	Description *string
	Status      *Status
}

// Apply mutates t in place with the non-nil fields of u, re-enforcing the same
// invariants as NewTodo (non-empty trimmed title, recognized status) and
// stamping UpdatedAt to now. It returns a domain sentinel (ErrEmptyTitle,
// ErrInvalidStatus) when an update would violate an invariant, leaving t
// unchanged in that case.
//
// now is injected rather than read from the clock so callers stay deterministic.
func (t *Todo) Apply(u TodoUpdate, now time.Time) error {
	next := *t

	if u.Title != nil {
		title := strings.TrimSpace(*u.Title)
		if title == "" {
			return ErrEmptyTitle
		}
		next.Title = title
	}
	if u.Description != nil {
		next.Description = *u.Description
	}
	if u.Status != nil {
		if !u.Status.Valid() {
			return ErrInvalidStatus
		}
		next.Status = *u.Status
	}

	next.UpdatedAt = now
	*t = next
	return nil
}

// Package domain holds the Todo bounded context's core entities and rules.
// It has no dependencies on transport, storage, or framework packages so the
// domain model stays pure and reusable across handlers, services, and repos.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Status is the lifecycle state of a Todo. It is a distinct string type rather
// than a bare string so invalid states cannot flow through the system silently
// and so switch statements over it can be exhaustively reasoned about.
type Status string

const (
	// StatusTodo is the initial state of a newly created Todo.
	StatusTodo Status = "todo"
	// StatusInProgress marks a Todo that is actively being worked on.
	StatusInProgress Status = "in_progress"
	// StatusDone marks a completed Todo.
	StatusDone Status = "done"
)

// Valid reports whether s is a recognized Status.
func (s Status) Valid() bool {
	switch s {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

// String implements fmt.Stringer.
func (s Status) String() string {
	return string(s)
}

// Todo is the core entity of the todo list. The zero value is not a usable Todo;
// construct one via NewTodo so invariants (non-empty title, valid status,
// populated timestamps) hold from the moment it exists.
type Todo struct {
	ID          uuid.UUID
	Title       string
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

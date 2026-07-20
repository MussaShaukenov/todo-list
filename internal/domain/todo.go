package domain

import (
	"time"
)

// TodoStatus represents the status of a todo item.
type TodoStatus string

const (
	// TodoStatusPending represents a pending todo.
	TodoStatusPending TodoStatus = "pending"
	// TodoStatusCompleted represents a completed todo.
	TodoStatusCompleted TodoStatus = "completed"
)

// Todo represents a todo item in the system.
type Todo struct {
	ID          int64
	Title       string
	Description string
	Status      TodoStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

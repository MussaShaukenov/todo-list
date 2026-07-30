package repository

import (
	"context"
	"sort"
	"sync"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
)

// Memory is a concurrency-safe, in-memory implementation of service.Repository.
// It keeps Todos in a map keyed by their UUID id, guarded by a sync.RWMutex so
// reads may proceed in parallel while writes are serialized. It exists as a
// drop-in alternative to Postgres for tests and for running the service without
// a database; it mirrors the same storage contract, including mapping absent
// lookups to domain.ErrTodoNotFound.
//
// UUID generation and timestamp stamping are owned upstream by domain.NewTodo
// and the service (as with the Postgres repo); Create here persists an already
// constructed Todo rather than minting identifiers, so both repositories satisfy
// the service.Repository port identically.
type Memory struct {
	mu    sync.RWMutex
	items map[uuid.UUID]domain.Todo
}

// NewMemory returns an empty in-memory repository ready for use.
func NewMemory() *Memory {
	return &Memory{items: make(map[uuid.UUID]domain.Todo)}
}

// Create stores td. A todo with the same id overwrites the existing entry,
// matching the Postgres repo's INSERT-by-service-generated-id semantics where
// id collisions are not expected in normal operation.
func (r *Memory) Create(_ context.Context, td domain.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[td.ID] = td
	return nil
}

// GetByID returns the Todo with the given id, or domain.ErrTodoNotFound if no
// such Todo exists.
func (r *Memory) GetByID(_ context.Context, id uuid.UUID) (domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	td, ok := r.items[id]
	if !ok {
		return domain.Todo{}, domain.ErrTodoNotFound
	}
	return td, nil
}

// List returns all stored Todos, newest first (by CreatedAt, id as tiebreaker),
// matching the Postgres repo's deterministic ordering.
func (r *Memory) List(_ context.Context) ([]domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Todo, 0, len(r.items))
	for _, td := range r.items {
		out = append(out, td)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID.String() > out[j].ID.String()
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// Update replaces the stored Todo with the same id as td, returning
// domain.ErrTodoNotFound if it is absent.
func (r *Memory) Update(_ context.Context, td domain.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[td.ID]; !ok {
		return domain.ErrTodoNotFound
	}
	r.items[td.ID] = td
	return nil
}

// Delete removes the Todo with the given id, returning domain.ErrTodoNotFound
// if it is absent.
func (r *Memory) Delete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return domain.ErrTodoNotFound
	}
	delete(r.items, id)
	return nil
}

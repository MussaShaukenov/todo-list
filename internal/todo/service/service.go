// Package service holds the Todo application logic: it orchestrates the domain
// model and a repository behind a context-first API, keeping business rules out
// of both the HTTP transport layer and the storage layer.
package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
)

// Repository is the storage port the service depends on. It is declared here, on
// the consumer side, so the service owns the abstraction it needs and storage
// implementations depend inward. Implementations must map their driver-specific
// "no rows" condition to domain.ErrTodoNotFound before returning.
type Repository interface {
	Create(ctx context.Context, td domain.Todo) error
	GetByID(ctx context.Context, id uuid.UUID) (domain.Todo, error)
	List(ctx context.Context) ([]domain.Todo, error)
	Update(ctx context.Context, td domain.Todo) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// Clock supplies the current time. Injecting it keeps the service deterministic
// under test; production wiring passes time.Now.
type Clock func() time.Time

// Service implements the Todo CRUD use cases.
type Service struct {
	repo  Repository
	clock Clock
}

// New constructs a Service. clock may be nil, in which case time.Now is used.
func New(repo Repository, clock Clock) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{repo: repo, clock: clock}
}

// Create builds and persists a new Todo. It returns the domain sentinels from
// NewTodo (ErrEmptyTitle, ErrInvalidStatus) on invalid input.
func (s *Service) Create(ctx context.Context, title, description string, status domain.Status) (domain.Todo, error) {
	td, err := domain.NewTodo(title, description, status, s.clock().UTC())
	if err != nil {
		return domain.Todo{}, err
	}
	if err := s.repo.Create(ctx, td); err != nil {
		return domain.Todo{}, err
	}
	return td, nil
}

// Get returns a single Todo by id, or domain.ErrTodoNotFound if none exists.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (domain.Todo, error) {
	return s.repo.GetByID(ctx, id)
}

// List returns all Todos.
func (s *Service) List(ctx context.Context) ([]domain.Todo, error) {
	return s.repo.List(ctx)
}

// Update applies a partial change to an existing Todo and persists it. It
// returns domain.ErrTodoNotFound if the Todo does not exist, or the update
// invariant sentinels (ErrEmptyTitle, ErrInvalidStatus) on invalid input.
func (s *Service) Update(ctx context.Context, id uuid.UUID, u domain.TodoUpdate) (domain.Todo, error) {
	td, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Todo{}, err
	}
	if err := td.Apply(u, s.clock().UTC()); err != nil {
		return domain.Todo{}, err
	}
	if err := s.repo.Update(ctx, td); err != nil {
		return domain.Todo{}, err
	}
	return td, nil
}

// Delete removes a Todo by id, returning domain.ErrTodoNotFound if it is absent.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

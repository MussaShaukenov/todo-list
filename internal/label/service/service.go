// Package service holds the Label application logic: it orchestrates the domain
// model and a repository behind a context-first API, keeping business rules out
// of both the transport and storage layers. It also owns the storage port both
// the Postgres and in-memory repositories satisfy.
package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/label/domain"
)

// Repository is the storage port the service depends on. It is declared here, on
// the consumer side, so the service owns the abstraction it needs and storage
// implementations depend inward. Implementations must map their driver-specific
// "no rows" condition to domain.ErrLabelNotFound before returning.
//
// The final three methods model the many-to-many task<->label association: a
// task may carry many labels and a label many tasks. Assign is idempotent, and
// deleting a label (via Delete) removes its associations without touching the
// tasks themselves.
type Repository interface {
	Create(ctx context.Context, lb domain.Label) error
	GetByID(ctx context.Context, id uuid.UUID) (domain.Label, error)
	List(ctx context.Context) ([]domain.Label, error)
	Update(ctx context.Context, lb domain.Label) error
	Delete(ctx context.Context, id uuid.UUID) error

	// Assign associates a label with a task. It is idempotent: assigning an
	// already-associated pair is a no-op, not an error.
	Assign(ctx context.Context, taskID, labelID uuid.UUID) error
	// Unassign removes the association between a task and a label. Removing an
	// absent association is a no-op, not an error.
	Unassign(ctx context.Context, taskID, labelID uuid.UUID) error
	// ListByTask returns the labels associated with a task, newest label first.
	ListByTask(ctx context.Context, taskID uuid.UUID) ([]domain.Label, error)
}

// Service implements the Label use cases and its task-association management.
type Service struct {
	repo Repository
}

// New constructs a Service over the given repository.
func New(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create builds and persists a new Label. It returns the domain sentinels from
// NewLabel (ErrEmptyName, ErrInvalidColour) on invalid input.
func (s *Service) Create(ctx context.Context, name string, colour domain.Colour) (domain.Label, error) {
	lb, err := domain.NewLabel(name, colour)
	if err != nil {
		return domain.Label{}, err
	}
	if err := s.repo.Create(ctx, lb); err != nil {
		return domain.Label{}, err
	}
	return lb, nil
}

// Get returns a single Label by id, or domain.ErrLabelNotFound if none exists.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (domain.Label, error) {
	return s.repo.GetByID(ctx, id)
}

// List returns all Labels.
func (s *Service) List(ctx context.Context) ([]domain.Label, error) {
	return s.repo.List(ctx)
}

// Delete removes a Label by id, returning domain.ErrLabelNotFound if it is
// absent. Its task associations are removed as part of deletion; the tasks
// themselves are left intact.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// Assign associates a label with a task. It is idempotent.
func (s *Service) Assign(ctx context.Context, taskID, labelID uuid.UUID) error {
	return s.repo.Assign(ctx, taskID, labelID)
}

// Unassign removes the association between a task and a label.
func (s *Service) Unassign(ctx context.Context, taskID, labelID uuid.UUID) error {
	return s.repo.Unassign(ctx, taskID, labelID)
}

// LabelsForTask returns the labels associated with a task.
func (s *Service) LabelsForTask(ctx context.Context, taskID uuid.UUID) ([]domain.Label, error) {
	return s.repo.ListByTask(ctx, taskID)
}

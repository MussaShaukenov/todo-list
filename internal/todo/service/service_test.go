package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
	"github.com/MussaShaukenov/todo-list/internal/todo/service"
)

// fakeRepo is an in-memory service.Repository for exercising the service layer
// without a database. It mirrors the storage contract: absent lookups return
// domain.ErrTodoNotFound.
type fakeRepo struct {
	items map[uuid.UUID]domain.Todo
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: make(map[uuid.UUID]domain.Todo)}
}

func (r *fakeRepo) Create(_ context.Context, td domain.Todo) error {
	r.items[td.ID] = td
	return nil
}

func (r *fakeRepo) GetByID(_ context.Context, id uuid.UUID) (domain.Todo, error) {
	td, ok := r.items[id]
	if !ok {
		return domain.Todo{}, domain.ErrTodoNotFound
	}
	return td, nil
}

func (r *fakeRepo) List(_ context.Context) ([]domain.Todo, error) {
	out := make([]domain.Todo, 0, len(r.items))
	for _, td := range r.items {
		out = append(out, td)
	}
	return out, nil
}

func (r *fakeRepo) Update(_ context.Context, td domain.Todo) error {
	if _, ok := r.items[td.ID]; !ok {
		return domain.ErrTodoNotFound
	}
	r.items[td.ID] = td
	return nil
}

func (r *fakeRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.items[id]; !ok {
		return domain.ErrTodoNotFound
	}
	delete(r.items, id)
	return nil
}

func fixedClock(t time.Time) service.Clock {
	return func() time.Time { return t }
}

func TestServiceCRUD(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	svc := service.New(newFakeRepo(), fixedClock(now))

	created, err := svc.Create(ctx, "Write tests", "for the service", domain.StatusTodo)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Title != "Write tests" || created.Status != domain.StatusTodo {
		t.Fatalf("unexpected created todo: %+v", created)
	}

	got, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("get returned wrong todo: %+v", got)
	}

	later := now.Add(time.Hour)
	svc = service.New(repoWith(created), fixedClock(later))
	newTitle := "Write more tests"
	status := domain.StatusDone
	updated, err := svc.Update(ctx, created.ID, domain.TodoUpdate{
		Title:  &newTitle,
		Status: &status,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != newTitle || updated.Status != domain.StatusDone {
		t.Fatalf("update did not apply: %+v", updated)
	}
	if !updated.UpdatedAt.Equal(later) {
		t.Fatalf("UpdatedAt = %v, want %v", updated.UpdatedAt, later)
	}
	if !updated.CreatedAt.Equal(now) {
		t.Fatalf("CreatedAt should be unchanged, got %v", updated.CreatedAt)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, domain.ErrTodoNotFound) {
		t.Fatalf("expected ErrTodoNotFound after delete, got %v", err)
	}
}

func TestServiceUpdateInvalidStatus(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	base, err := domain.NewTodo("Task", "", domain.StatusTodo, now)
	if err != nil {
		t.Fatalf("new todo: %v", err)
	}
	svc := service.New(repoWith(base), fixedClock(now))

	bad := domain.Status("archived")
	if _, err := svc.Update(ctx, base.ID, domain.TodoUpdate{Status: &bad}); !errors.Is(err, domain.ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}
}

func TestServiceGetMissing(t *testing.T) {
	svc := service.New(newFakeRepo(), fixedClock(time.Now()))
	if _, err := svc.Get(context.Background(), uuid.New()); !errors.Is(err, domain.ErrTodoNotFound) {
		t.Fatalf("expected ErrTodoNotFound, got %v", err)
	}
}

// repoWith returns a fakeRepo pre-populated with the given todos.
func repoWith(todos ...domain.Todo) *fakeRepo {
	r := newFakeRepo()
	for _, td := range todos {
		r.items[td.ID] = td
	}
	return r
}

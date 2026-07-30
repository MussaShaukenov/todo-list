package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
	"github.com/MussaShaukenov/todo-list/internal/todo/repository"
	"github.com/MussaShaukenov/todo-list/internal/todo/service"
)

// Memory must satisfy the storage port the service depends on.
var _ service.Repository = (*repository.Memory)(nil)

// newTodo builds a persisted-shape Todo the way the service would before handing
// it to the repository: id and timestamps already populated.
func newTodo(t *testing.T, title string, created time.Time) domain.Todo {
	t.Helper()
	td, err := domain.NewTodo(title, "", domain.StatusTodo, created)
	if err != nil {
		t.Fatalf("NewTodo(%q): %v", title, err)
	}
	return td
}

func TestMemoryCreateGet(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)

	td := newTodo(t, "Write store", now)
	if err := repo.Create(ctx, td); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.GetByID(ctx, td.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != td {
		t.Fatalf("GetByID returned %+v, want %+v", got, td)
	}
}

func TestMemoryListNewestFirst(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	base := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)

	older := newTodo(t, "older", base)
	newer := newTodo(t, "newer", base.Add(time.Hour))
	if err := repo.Create(ctx, older); err != nil {
		t.Fatalf("Create older: %v", err)
	}
	if err := repo.Create(ctx, newer); err != nil {
		t.Fatalf("Create newer: %v", err)
	}

	got, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("List returned %d todos, want 2", len(got))
	}
	if got[0].ID != newer.ID || got[1].ID != older.ID {
		t.Fatalf("List not newest-first: got %q then %q", got[0].Title, got[1].Title)
	}
}

func TestMemoryListEmpty(t *testing.T) {
	got, err := repository.NewMemory().List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("List on empty store returned %d todos, want 0", len(got))
	}
}

func TestMemoryUpdate(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)

	td := newTodo(t, "before", now)
	if err := repo.Create(ctx, td); err != nil {
		t.Fatalf("Create: %v", err)
	}

	td.Title = "after"
	td.Status = domain.StatusDone
	td.UpdatedAt = now.Add(time.Minute)
	if err := repo.Update(ctx, td); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := repo.GetByID(ctx, td.ID)
	if err != nil {
		t.Fatalf("GetByID after update: %v", err)
	}
	if got.Title != "after" || got.Status != domain.StatusDone {
		t.Fatalf("Update not persisted: got %+v", got)
	}
}

func TestMemoryDelete(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	td := newTodo(t, "doomed", time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC))
	if err := repo.Create(ctx, td); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := repo.Delete(ctx, td.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, td.ID); !errors.Is(err, domain.ErrTodoNotFound) {
		t.Fatalf("GetByID after delete = %v, want ErrTodoNotFound", err)
	}
}

func TestMemoryNotFound(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	missing := uuid.New()

	if _, err := repo.GetByID(ctx, missing); !errors.Is(err, domain.ErrTodoNotFound) {
		t.Fatalf("GetByID(missing) = %v, want ErrTodoNotFound", err)
	}
	if err := repo.Update(ctx, domain.Todo{ID: missing}); !errors.Is(err, domain.ErrTodoNotFound) {
		t.Fatalf("Update(missing) = %v, want ErrTodoNotFound", err)
	}
	if err := repo.Delete(ctx, missing); !errors.Is(err, domain.ErrTodoNotFound) {
		t.Fatalf("Delete(missing) = %v, want ErrTodoNotFound", err)
	}
}

// TestMemoryConcurrent exercises the RWMutex under the race detector: many
// goroutines create, read, and delete concurrently. The assertion is simply
// that no data race or panic occurs (run with -race).
func TestMemoryConcurrent(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	base := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)

	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			td := newTodo(t, "concurrent", base)
			if err := repo.Create(ctx, td); err != nil {
				t.Errorf("Create: %v", err)
				return
			}
			if _, err := repo.GetByID(ctx, td.ID); err != nil {
				t.Errorf("GetByID: %v", err)
			}
			if _, err := repo.List(ctx); err != nil {
				t.Errorf("List: %v", err)
			}
			if err := repo.Delete(ctx, td.ID); err != nil {
				t.Errorf("Delete: %v", err)
			}
		}()
	}
	wg.Wait()

	got, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("store not empty after balanced create/delete: %d remain", len(got))
	}
}

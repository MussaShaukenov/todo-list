package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/label/domain"
	"github.com/MussaShaukenov/todo-list/internal/label/repository"
	"github.com/MussaShaukenov/todo-list/internal/label/service"
)

// Memory must satisfy the storage port the service depends on.
var _ service.Repository = (*repository.Memory)(nil)

// newLabel builds a persisted-shape Label the way the service would before
// handing it to the repository: id already populated.
func newLabel(t *testing.T, name string) domain.Label {
	t.Helper()
	lb, err := domain.NewLabel(name, "#4CAF50")
	if err != nil {
		t.Fatalf("NewLabel(%q): %v", name, err)
	}
	return lb
}

func TestMemoryCreateGet(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()

	lb := newLabel(t, "urgent")
	if err := repo.Create(ctx, lb); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.GetByID(ctx, lb.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != lb {
		t.Fatalf("GetByID returned %+v, want %+v", got, lb)
	}
}

func TestMemoryListByName(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()

	b := newLabel(t, "beta")
	a := newLabel(t, "alpha")
	if err := repo.Create(ctx, b); err != nil {
		t.Fatalf("Create beta: %v", err)
	}
	if err := repo.Create(ctx, a); err != nil {
		t.Fatalf("Create alpha: %v", err)
	}

	got, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 2 || got[0].Name != "alpha" || got[1].Name != "beta" {
		t.Fatalf("List not name-ordered: %+v", got)
	}
}

func TestMemoryNotFound(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	missing := uuid.New()

	if _, err := repo.GetByID(ctx, missing); !errors.Is(err, domain.ErrLabelNotFound) {
		t.Fatalf("GetByID(missing) = %v, want ErrLabelNotFound", err)
	}
	if err := repo.Update(ctx, domain.Label{ID: missing}); !errors.Is(err, domain.ErrLabelNotFound) {
		t.Fatalf("Update(missing) = %v, want ErrLabelNotFound", err)
	}
	if err := repo.Delete(ctx, missing); !errors.Is(err, domain.ErrLabelNotFound) {
		t.Fatalf("Delete(missing) = %v, want ErrLabelNotFound", err)
	}
}

func TestMemoryAssignListByTask(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	taskID := uuid.New()

	work := newLabel(t, "work")
	home := newLabel(t, "home")
	for _, lb := range []domain.Label{work, home} {
		if err := repo.Create(ctx, lb); err != nil {
			t.Fatalf("Create %s: %v", lb.Name, err)
		}
	}

	if err := repo.Assign(ctx, taskID, work.ID); err != nil {
		t.Fatalf("Assign work: %v", err)
	}
	if err := repo.Assign(ctx, taskID, home.ID); err != nil {
		t.Fatalf("Assign home: %v", err)
	}
	// Idempotent: re-assigning must not error or duplicate.
	if err := repo.Assign(ctx, taskID, work.ID); err != nil {
		t.Fatalf("Assign work again: %v", err)
	}

	got, err := repo.ListByTask(ctx, taskID)
	if err != nil {
		t.Fatalf("ListByTask: %v", err)
	}
	if len(got) != 2 || got[0].Name != "home" || got[1].Name != "work" {
		t.Fatalf("ListByTask = %+v, want [home work]", got)
	}
}

func TestMemoryAssignUnknownLabel(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	if err := repo.Assign(ctx, uuid.New(), uuid.New()); !errors.Is(err, domain.ErrLabelNotFound) {
		t.Fatalf("Assign(unknown label) = %v, want ErrLabelNotFound", err)
	}
}

func TestMemoryUnassign(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	taskID := uuid.New()
	lb := newLabel(t, "temp")
	if err := repo.Create(ctx, lb); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := repo.Assign(ctx, taskID, lb.ID); err != nil {
		t.Fatalf("Assign: %v", err)
	}

	if err := repo.Unassign(ctx, taskID, lb.ID); err != nil {
		t.Fatalf("Unassign: %v", err)
	}
	got, err := repo.ListByTask(ctx, taskID)
	if err != nil {
		t.Fatalf("ListByTask: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("ListByTask after unassign = %+v, want empty", got)
	}
	// Unassigning an absent pair is a no-op.
	if err := repo.Unassign(ctx, taskID, lb.ID); err != nil {
		t.Fatalf("Unassign absent = %v, want nil", err)
	}
}

// TestMemoryDeleteRemovesAssociations covers the ADM-12 acceptance criterion:
// deleting a label removes its associations while leaving the (foreign) tasks
// untouched — modelled here as the task id still being usable for other labels.
func TestMemoryDeleteRemovesAssociations(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()
	taskID := uuid.New()

	doomed := newLabel(t, "doomed")
	keep := newLabel(t, "keep")
	for _, lb := range []domain.Label{doomed, keep} {
		if err := repo.Create(ctx, lb); err != nil {
			t.Fatalf("Create %s: %v", lb.Name, err)
		}
		if err := repo.Assign(ctx, taskID, lb.ID); err != nil {
			t.Fatalf("Assign %s: %v", lb.Name, err)
		}
	}

	if err := repo.Delete(ctx, doomed.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	got, err := repo.ListByTask(ctx, taskID)
	if err != nil {
		t.Fatalf("ListByTask: %v", err)
	}
	if len(got) != 1 || got[0].ID != keep.ID {
		t.Fatalf("ListByTask after delete = %+v, want only keep", got)
	}
}

// TestMemoryConcurrent exercises the RWMutex under the race detector: many
// goroutines create, read, assign, and delete concurrently. The assertion is
// simply that no data race or panic occurs (run with -race).
func TestMemoryConcurrent(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemory()

	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			taskID := uuid.New()
			lb := newLabel(t, "concurrent")
			if err := repo.Create(ctx, lb); err != nil {
				t.Errorf("Create: %v", err)
				return
			}
			if err := repo.Assign(ctx, taskID, lb.ID); err != nil {
				t.Errorf("Assign: %v", err)
			}
			if _, err := repo.ListByTask(ctx, taskID); err != nil {
				t.Errorf("ListByTask: %v", err)
			}
			if _, err := repo.List(ctx); err != nil {
				t.Errorf("List: %v", err)
			}
			if err := repo.Delete(ctx, lb.ID); err != nil {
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

package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
)

func TestNewTodo(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)

	t.Run("valid todo", func(t *testing.T) {
		td, err := domain.NewTodo("  Buy milk  ", "2%", domain.StatusInProgress, now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if td.Title != "Buy milk" {
			t.Errorf("title not trimmed: got %q", td.Title)
		}
		if td.Status != domain.StatusInProgress {
			t.Errorf("status = %q, want %q", td.Status, domain.StatusInProgress)
		}
		if td.ID.String() == "00000000-0000-0000-0000-000000000000" {
			t.Error("ID should be a generated non-zero UUID")
		}
		if td.CreatedAt != now || td.UpdatedAt != now {
			t.Errorf("timestamps not set to now")
		}
	})

	t.Run("blank status defaults to todo", func(t *testing.T) {
		td, err := domain.NewTodo("Task", "", "", now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if td.Status != domain.StatusTodo {
			t.Errorf("status = %q, want %q", td.Status, domain.StatusTodo)
		}
	})

	t.Run("empty title rejected", func(t *testing.T) {
		_, err := domain.NewTodo("   ", "", domain.StatusTodo, now)
		if !errors.Is(err, domain.ErrEmptyTitle) {
			t.Errorf("err = %v, want ErrEmptyTitle", err)
		}
	})

	t.Run("invalid status rejected", func(t *testing.T) {
		_, err := domain.NewTodo("Task", "", domain.Status("archived"), now)
		if !errors.Is(err, domain.ErrInvalidStatus) {
			t.Errorf("err = %v, want ErrInvalidStatus", err)
		}
	})
}

func TestStatusValid(t *testing.T) {
	valid := []domain.Status{domain.StatusTodo, domain.StatusInProgress, domain.StatusDone}
	for _, s := range valid {
		if !s.Valid() {
			t.Errorf("%q should be valid", s)
		}
	}
	if domain.Status("nope").Valid() {
		t.Error("unknown status should be invalid")
	}
}

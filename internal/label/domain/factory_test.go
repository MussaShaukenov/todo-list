package domain_test

import (
	"errors"
	"testing"

	"github.com/MussaShaukenov/todo-list/internal/label/domain"
)

func TestNewLabel(t *testing.T) {
	t.Run("valid label", func(t *testing.T) {
		lb, err := domain.NewLabel("  urgent  ", "#4CAF50")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if lb.Name != "urgent" {
			t.Errorf("name not trimmed: got %q", lb.Name)
		}
		if lb.Colour != domain.Colour("#4CAF50") {
			t.Errorf("colour = %q, want %q", lb.Colour, "#4CAF50")
		}
		if lb.ID.String() == "00000000-0000-0000-0000-000000000000" {
			t.Error("ID should be a generated non-zero UUID")
		}
	})

	t.Run("empty name rejected", func(t *testing.T) {
		_, err := domain.NewLabel("   ", "#4CAF50")
		if !errors.Is(err, domain.ErrEmptyName) {
			t.Errorf("err = %v, want ErrEmptyName", err)
		}
	})

	t.Run("invalid colour rejected", func(t *testing.T) {
		for _, bad := range []domain.Colour{"", "green", "#GGGGGG", "#123", "4CAF50", "#4CAF50 "} {
			if _, err := domain.NewLabel("tag", bad); !errors.Is(err, domain.ErrInvalidColour) {
				t.Errorf("NewLabel colour %q: err = %v, want ErrInvalidColour", bad, err)
			}
		}
	})
}

func TestColourValid(t *testing.T) {
	valid := []domain.Colour{"#000000", "#FFFFFF", "#4caf50", "#1A2b3C"}
	for _, c := range valid {
		if !c.Valid() {
			t.Errorf("%q should be valid", c)
		}
	}
	invalid := []domain.Colour{"", "#fff", "#1234567", "red", "123456", "#12345g"}
	for _, c := range invalid {
		if c.Valid() {
			t.Errorf("%q should be invalid", c)
		}
	}
}

// Package domain holds the Label bounded context's core entities and rules.
// A Label is a flat tag (name + colour) that can be attached to many Todos, and
// a Todo may carry many Labels. Like the Todo domain, this package depends on no
// transport, storage, or framework code so the model stays pure and reusable
// across services and repositories.
package domain

import "github.com/google/uuid"

// Label is the core entity of the labelling system: a flat, reusable tag that
// can be attached to any number of Todos. The zero value is not a usable Label;
// construct one via NewLabel so its invariants (non-empty name, valid colour)
// hold from the moment it exists.
type Label struct {
	ID     uuid.UUID
	Name   string
	Colour Colour
}

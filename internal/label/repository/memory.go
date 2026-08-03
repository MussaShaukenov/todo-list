package repository

import (
	"context"
	"sort"
	"sync"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/label/domain"
)

// Memory is a concurrency-safe, in-memory implementation of service.Repository.
// It keeps Labels in a map keyed by their UUID id and the many-to-many
// task<->label associations in a nested set (taskID -> set of labelIDs), all
// guarded by a single sync.RWMutex so reads may proceed in parallel while writes
// are serialized. It exists as a drop-in alternative to Postgres for tests and
// for running the service without a database, mirroring the same storage
// contract including mapping absent lookups to domain.ErrLabelNotFound.
type Memory struct {
	mu     sync.RWMutex
	items  map[uuid.UUID]domain.Label
	byTask map[uuid.UUID]map[uuid.UUID]struct{}
}

// NewMemory returns an empty in-memory repository ready for use.
func NewMemory() *Memory {
	return &Memory{
		items:  make(map[uuid.UUID]domain.Label),
		byTask: make(map[uuid.UUID]map[uuid.UUID]struct{}),
	}
}

// Create stores lb. A label with the same id overwrites the existing entry,
// matching the Postgres repo's INSERT-by-service-generated-id semantics where
// id collisions are not expected in normal operation.
func (r *Memory) Create(_ context.Context, lb domain.Label) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[lb.ID] = lb
	return nil
}

// GetByID returns the Label with the given id, or domain.ErrLabelNotFound if no
// such Label exists.
func (r *Memory) GetByID(_ context.Context, id uuid.UUID) (domain.Label, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lb, ok := r.items[id]
	if !ok {
		return domain.Label{}, domain.ErrLabelNotFound
	}
	return lb, nil
}

// List returns all stored Labels, ordered by name (id as tiebreaker) so results
// are deterministic, matching the Postgres repo's ORDER BY.
func (r *Memory) List(_ context.Context) ([]domain.Label, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Label, 0, len(r.items))
	for _, lb := range r.items {
		out = append(out, lb)
	}
	sortLabels(out)
	return out, nil
}

// Update replaces the stored Label with the same id as lb, returning
// domain.ErrLabelNotFound if it is absent.
func (r *Memory) Update(_ context.Context, lb domain.Label) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[lb.ID]; !ok {
		return domain.ErrLabelNotFound
	}
	r.items[lb.ID] = lb
	return nil
}

// Delete removes the Label with the given id along with all of its task
// associations, returning domain.ErrLabelNotFound if the label is absent. The
// tasks referenced by those associations are not stored here and are therefore
// untouched, matching the Postgres repo's ON DELETE CASCADE on the join table.
func (r *Memory) Delete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return domain.ErrLabelNotFound
	}
	delete(r.items, id)
	for taskID, labels := range r.byTask {
		delete(labels, id)
		if len(labels) == 0 {
			delete(r.byTask, taskID)
		}
	}
	return nil
}

// Assign associates a label with a task. It is idempotent: re-assigning an
// existing pair is a no-op. The label must exist; an unknown label id yields
// domain.ErrLabelNotFound.
func (r *Memory) Assign(_ context.Context, taskID, labelID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[labelID]; !ok {
		return domain.ErrLabelNotFound
	}
	labels, ok := r.byTask[taskID]
	if !ok {
		labels = make(map[uuid.UUID]struct{})
		r.byTask[taskID] = labels
	}
	labels[labelID] = struct{}{}
	return nil
}

// Unassign removes the association between a task and a label. Removing an
// absent association is a no-op, not an error.
func (r *Memory) Unassign(_ context.Context, taskID, labelID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	labels, ok := r.byTask[taskID]
	if !ok {
		return nil
	}
	delete(labels, labelID)
	if len(labels) == 0 {
		delete(r.byTask, taskID)
	}
	return nil
}

// ListByTask returns the labels associated with a task, ordered by name, or an
// empty slice if the task has none.
func (r *Memory) ListByTask(_ context.Context, taskID uuid.UUID) ([]domain.Label, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	labels := r.byTask[taskID]
	out := make([]domain.Label, 0, len(labels))
	for labelID := range labels {
		if lb, ok := r.items[labelID]; ok {
			out = append(out, lb)
		}
	}
	sortLabels(out)
	return out, nil
}

// sortLabels orders labels by name, using the id string as a stable tiebreaker
// so repeated calls return the same order.
func sortLabels(labels []domain.Label) {
	sort.Slice(labels, func(i, j int) bool {
		if labels[i].Name == labels[j].Name {
			return labels[i].ID.String() < labels[j].ID.String()
		}
		return labels[i].Name < labels[j].Name
	})
}

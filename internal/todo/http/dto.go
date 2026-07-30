package http

import (
	"time"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
)

// createTodoRequest is the body accepted by POST /todos.
type createTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// updateTodoRequest is the body accepted by PATCH /todos/{id}. Every field is a
// pointer so an omitted key means "leave unchanged" rather than "set to zero".
type updateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

// toDomain converts the wire update into a domain.TodoUpdate.
func (r updateTodoRequest) toDomain() domain.TodoUpdate {
	u := domain.TodoUpdate{
		Title:       r.Title,
		Description: r.Description,
	}
	if r.Status != nil {
		s := domain.Status(*r.Status)
		u.Status = &s
	}
	return u
}

// todoResponse is the JSON representation of a Todo returned to clients. It is a
// distinct DTO so the wire contract can evolve independently of the domain entity.
type todoResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func newTodoResponse(td domain.Todo) todoResponse {
	return todoResponse{
		ID:          td.ID.String(),
		Title:       td.Title,
		Description: td.Description,
		Status:      td.Status.String(),
		CreatedAt:   td.CreatedAt,
		UpdatedAt:   td.UpdatedAt,
	}
}

func newTodoResponses(tds []domain.Todo) []todoResponse {
	out := make([]todoResponse, 0, len(tds))
	for _, td := range tds {
		out = append(out, newTodoResponse(td))
	}
	return out
}

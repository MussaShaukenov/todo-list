// Package http adapts the Todo service to a REST/JSON transport. Handlers parse
// and validate requests, map to and from domain types, and translate domain
// sentinels to HTTP status codes via writeError; all business logic stays in the
// service layer.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
)

// errBadRequest signals a malformed request (bad JSON, unknown fields, invalid
// path parameter). It is mapped to 400 by writeError. Wrap it with %w to attach
// a specific message.
var errBadRequest = errors.New("bad request")

// TodoService is the subset of the application service the handler depends on.
// Declaring it here keeps the transport layer decoupled from the concrete
// *service.Service.
type TodoService interface {
	Create(ctx context.Context, title, description string, status domain.Status) (domain.Todo, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Todo, error)
	List(ctx context.Context) ([]domain.Todo, error)
	Update(ctx context.Context, id uuid.UUID, u domain.TodoUpdate) (domain.Todo, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// Handler serves the Todo REST endpoints.
type Handler struct {
	svc TodoService
}

// NewHandler constructs a Handler over the given service.
func NewHandler(svc TodoService) *Handler {
	return &Handler{svc: svc}
}

// Routes registers the Todo endpoints on a ServeMux using Go 1.22 method+path
// patterns and returns it. Mounting is left to the caller so the composition
// root controls the final URL prefix and any surrounding middleware.
func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", h.create)
	mux.HandleFunc("GET /todos", h.list)
	mux.HandleFunc("GET /todos/{id}", h.get)
	mux.HandleFunc("PATCH /todos/{id}", h.update)
	mux.HandleFunc("DELETE /todos/{id}", h.delete)
	return mux
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createTodoRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	td, err := h.svc.Create(r.Context(), req.Title, req.Description, domain.Status(req.Status))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newTodoResponse(td))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	todos, err := h.svc.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newTodoResponses(todos))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, err)
		return
	}

	td, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newTodoResponse(td))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req updateTodoRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	td, err := h.svc.Update(r.Context(), id, req.toDomain())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newTodoResponse(td))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseIDParam extracts and parses the {id} path parameter as a UUID, returning
// a wrapped errBadRequest on a malformed value.
func parseIDParam(r *http.Request) (uuid.UUID, error) {
	raw := r.PathValue("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: invalid todo id %q", errBadRequest, raw)
	}
	return id, nil
}

// decodeJSON strictly decodes the request body into v. Unknown fields are
// rejected (DisallowUnknownFields) and only a single JSON value is accepted, so
// malformed or ambiguous payloads fail with a wrapped errBadRequest.
func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%w: %v", errBadRequest, err)
	}
	if dec.More() {
		return fmt.Errorf("%w: body must contain a single JSON object", errBadRequest)
	}
	return nil
}

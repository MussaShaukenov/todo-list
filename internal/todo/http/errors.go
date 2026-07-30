package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
)

// errorResponse is the JSON error contract shared with the frontend. Its shape
// ({error, message}) must not change unilaterally: every field is consumed by
// clients. error is a stable machine-readable code; message is human-readable.
type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// writeError maps an error to its HTTP status and the errorResponse contract.
// Every domain sentinel gets an explicit branch here; unrecognized errors fall
// through to 500 without leaking their detail to the client.
func writeError(w http.ResponseWriter, err error) {
	var (
		status = http.StatusInternalServerError
		code   = "internal_error"
		msg    = "an unexpected error occurred"
	)

	switch {
	case errors.Is(err, domain.ErrTodoNotFound):
		status, code, msg = http.StatusNotFound, "not_found", "todo not found"
	case errors.Is(err, domain.ErrEmptyTitle):
		status, code, msg = http.StatusBadRequest, "empty_title", "todo title must not be empty"
	case errors.Is(err, domain.ErrInvalidStatus):
		status, code, msg = http.StatusBadRequest, "invalid_status", "todo status is invalid"
	case errors.Is(err, errBadRequest):
		status, code, msg = http.StatusBadRequest, "bad_request", err.Error()
	}

	writeJSON(w, status, errorResponse{Error: code, Message: msg})
}

// writeJSON serializes v as the response body with the given status. A JSON
// encoding failure after the header is written cannot be recovered, so it is
// swallowed here rather than double-writing the header.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

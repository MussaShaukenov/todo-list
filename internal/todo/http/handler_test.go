package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
	todohttp "github.com/MussaShaukenov/todo-list/internal/todo/http"
)

// fakeService is a scriptable todohttp.TodoService. Each method returns the
// configured value/error, letting a test drive the handler down a specific
// branch (e.g. inject domain.ErrTodoNotFound to assert the 404 mapping) without
// a service or database behind it.
type fakeService struct {
	createFn func(ctx context.Context, title, description string, status domain.Status) (domain.Todo, error)
	getFn    func(ctx context.Context, id uuid.UUID) (domain.Todo, error)
	listFn   func(ctx context.Context) ([]domain.Todo, error)
	updateFn func(ctx context.Context, id uuid.UUID, u domain.TodoUpdate) (domain.Todo, error)
	deleteFn func(ctx context.Context, id uuid.UUID) error
}

func (f *fakeService) Create(ctx context.Context, title, description string, status domain.Status) (domain.Todo, error) {
	return f.createFn(ctx, title, description, status)
}

func (f *fakeService) Get(ctx context.Context, id uuid.UUID) (domain.Todo, error) {
	return f.getFn(ctx, id)
}

func (f *fakeService) List(ctx context.Context) ([]domain.Todo, error) {
	return f.listFn(ctx)
}

func (f *fakeService) Update(ctx context.Context, id uuid.UUID, u domain.TodoUpdate) (domain.Todo, error) {
	return f.updateFn(ctx, id, u)
}

func (f *fakeService) Delete(ctx context.Context, id uuid.UUID) error {
	return f.deleteFn(ctx, id)
}

// sampleTodo returns a fully-populated Todo for success-path assertions.
func sampleTodo() domain.Todo {
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return domain.Todo{
		ID:          uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Title:       "write tests",
		Description: "cover the handlers",
		Status:      domain.StatusTodo,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}
}

// do routes req through the real Handler mux and returns the recorded response.
func do(svc todohttp.TodoService, req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	todohttp.NewHandler(svc).Routes().ServeHTTP(rr, req)
	return rr
}

func TestCreate_Success(t *testing.T) {
	want := sampleTodo()
	svc := &fakeService{
		createFn: func(_ context.Context, title, description string, status domain.Status) (domain.Todo, error) {
			if title != "write tests" || description != "cover the handlers" || status != domain.StatusTodo {
				t.Errorf("service got title=%q desc=%q status=%q", title, description, status)
			}
			return want, nil
		},
	}

	body := `{"title":"write tests","description":"cover the handlers","status":"todo"}`
	req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(body))
	rr := do(svc, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body: %s)", rr.Code, http.StatusCreated, rr.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got["id"] != want.ID.String() || got["title"] != want.Title {
		t.Errorf("response body = %v, want id/title of %v", got, want)
	}
}

func TestCreate_EmptyTitle_400(t *testing.T) {
	svc := &fakeService{
		createFn: func(_ context.Context, _, _ string, _ domain.Status) (domain.Todo, error) {
			return domain.Todo{}, domain.ErrEmptyTitle
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":""}`))
	rr := do(svc, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
	assertErrorCode(t, rr, "empty_title")
}

func TestCreate_MalformedJSON_400(t *testing.T) {
	svc := &fakeService{
		createFn: func(_ context.Context, _, _ string, _ domain.Status) (domain.Todo, error) {
			t.Fatal("service should not be called on malformed JSON")
			return domain.Todo{}, nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":`))
	rr := do(svc, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
	assertErrorCode(t, rr, "bad_request")
}

func TestCreate_UnknownField_400(t *testing.T) {
	svc := &fakeService{
		createFn: func(_ context.Context, _, _ string, _ domain.Status) (domain.Todo, error) {
			t.Fatal("service should not be called when body has unknown fields")
			return domain.Todo{}, nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":"x","bogus":1}`))
	rr := do(svc, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
	assertErrorCode(t, rr, "bad_request")
}

func TestList_Success(t *testing.T) {
	want := sampleTodo()
	svc := &fakeService{
		listFn: func(_ context.Context) ([]domain.Todo, error) {
			return []domain.Todo{want}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/todos", nil)
	rr := do(svc, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
	var got []map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != 1 || got[0]["id"] != want.ID.String() {
		t.Errorf("response body = %v, want single todo %v", got, want.ID)
	}
}

func TestGet_Success(t *testing.T) {
	want := sampleTodo()
	svc := &fakeService{
		getFn: func(_ context.Context, id uuid.UUID) (domain.Todo, error) {
			if id != want.ID {
				t.Errorf("service got id %v, want %v", id, want.ID)
			}
			return want, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/todos/"+want.ID.String(), nil)
	rr := do(svc, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
	var got map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got["title"] != want.Title {
		t.Errorf("response title = %v, want %v", got["title"], want.Title)
	}
}

func TestGet_NotFound_404(t *testing.T) {
	svc := &fakeService{
		getFn: func(_ context.Context, _ uuid.UUID) (domain.Todo, error) {
			return domain.Todo{}, domain.ErrTodoNotFound
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/todos/"+uuid.NewString(), nil)
	rr := do(svc, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNotFound)
	}
	assertErrorCode(t, rr, "not_found")
}

func TestGet_BadID_400(t *testing.T) {
	svc := &fakeService{
		getFn: func(_ context.Context, _ uuid.UUID) (domain.Todo, error) {
			t.Fatal("service should not be called for an unparseable id")
			return domain.Todo{}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/todos/not-a-uuid", nil)
	rr := do(svc, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
	assertErrorCode(t, rr, "bad_request")
}

func TestUpdate_Success(t *testing.T) {
	want := sampleTodo()
	want.Title = "updated"
	svc := &fakeService{
		updateFn: func(_ context.Context, id uuid.UUID, u domain.TodoUpdate) (domain.Todo, error) {
			if id != want.ID {
				t.Errorf("service got id %v, want %v", id, want.ID)
			}
			if u.Title == nil || *u.Title != "updated" {
				t.Errorf("service got update %+v, want title 'updated'", u)
			}
			return want, nil
		},
	}

	body := `{"title":"updated"}`
	req := httptest.NewRequest(http.MethodPatch, "/todos/"+want.ID.String(), strings.NewReader(body))
	rr := do(svc, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rr.Code, http.StatusOK, rr.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got["title"] != "updated" {
		t.Errorf("response title = %v, want 'updated'", got["title"])
	}
}

func TestUpdate_NotFound_404(t *testing.T) {
	svc := &fakeService{
		updateFn: func(_ context.Context, _ uuid.UUID, _ domain.TodoUpdate) (domain.Todo, error) {
			return domain.Todo{}, domain.ErrTodoNotFound
		},
	}

	req := httptest.NewRequest(http.MethodPatch, "/todos/"+uuid.NewString(), strings.NewReader(`{"title":"x"}`))
	rr := do(svc, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNotFound)
	}
	assertErrorCode(t, rr, "not_found")
}

func TestUpdate_InvalidBody_400(t *testing.T) {
	svc := &fakeService{
		updateFn: func(_ context.Context, _ uuid.UUID, _ domain.TodoUpdate) (domain.Todo, error) {
			t.Fatal("service should not be called on malformed JSON")
			return domain.Todo{}, nil
		},
	}

	req := httptest.NewRequest(http.MethodPatch, "/todos/"+uuid.NewString(), strings.NewReader(`{"title":`))
	rr := do(svc, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
	assertErrorCode(t, rr, "bad_request")
}

func TestDelete_Success_204(t *testing.T) {
	id := uuid.New()
	svc := &fakeService{
		deleteFn: func(_ context.Context, got uuid.UUID) error {
			if got != id {
				t.Errorf("service got id %v, want %v", got, id)
			}
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/todos/"+id.String(), nil)
	rr := do(svc, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNoContent)
	}
	if rr.Body.Len() != 0 {
		t.Errorf("expected empty body on 204, got %q", rr.Body)
	}
}

func TestDelete_NotFound_404(t *testing.T) {
	svc := &fakeService{
		deleteFn: func(_ context.Context, _ uuid.UUID) error {
			return domain.ErrTodoNotFound
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/todos/"+uuid.NewString(), nil)
	rr := do(svc, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNotFound)
	}
	assertErrorCode(t, rr, "not_found")
}

// assertErrorCode checks that the response body is the {error,message} contract
// with the expected machine-readable error code.
func assertErrorCode(t *testing.T, rr *httptest.ResponseRecorder, wantCode string) {
	t.Helper()
	var body struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v (raw: %s)", err, rr.Body)
	}
	if body.Error != wantCode {
		t.Errorf("error code = %q, want %q (message: %q)", body.Error, wantCode, body.Message)
	}
}

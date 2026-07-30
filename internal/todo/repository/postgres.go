// Package repository provides the Postgres-backed storage for Todos. It is the
// only layer that speaks SQL and pgx; it maps driver errors to domain sentinels
// so raw pgx errors never leak past this boundary.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MussaShaukenov/todo-list/internal/todo/domain"
)

// Postgres is a pgx-backed implementation of service.Repository.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres wraps a connection pool as a Postgres repository.
func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

const columns = `id, title, description, status, created_at, updated_at`

// Create inserts a new Todo.
func (r *Postgres) Create(ctx context.Context, td domain.Todo) error {
	const query = `INSERT INTO todos (` + columns + `)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.pool.Exec(ctx, query,
		td.ID, td.Title, td.Description, td.Status.String(), td.CreatedAt, td.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert todo: %w", err)
	}
	return nil
}

// GetByID loads a single Todo, mapping the driver's no-rows condition to
// domain.ErrTodoNotFound.
func (r *Postgres) GetByID(ctx context.Context, id uuid.UUID) (domain.Todo, error) {
	const query = `SELECT ` + columns + ` FROM todos WHERE id = $1`
	td, err := scanTodo(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Todo{}, domain.ErrTodoNotFound
		}
		return domain.Todo{}, fmt.Errorf("get todo: %w", err)
	}
	return td, nil
}

// List returns all Todos, newest first.
func (r *Postgres) List(ctx context.Context) ([]domain.Todo, error) {
	const query = `SELECT ` + columns + ` FROM todos ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	defer rows.Close()

	todos := make([]domain.Todo, 0)
	for rows.Next() {
		td, err := scanTodo(rows)
		if err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}
		todos = append(todos, td)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate todos: %w", err)
	}
	return todos, nil
}

// Update persists changes to an existing Todo, mapping a zero-row result to
// domain.ErrTodoNotFound.
func (r *Postgres) Update(ctx context.Context, td domain.Todo) error {
	const query = `UPDATE todos
		SET title = $2, description = $3, status = $4, updated_at = $5
		WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query,
		td.ID, td.Title, td.Description, td.Status.String(), td.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update todo: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrTodoNotFound
	}
	return nil
}

// Delete removes a Todo by id, mapping a zero-row result to
// domain.ErrTodoNotFound.
func (r *Postgres) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM todos WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrTodoNotFound
	}
	return nil
}

// scanner is satisfied by both pgx.Row and pgx.Rows, letting a single scan
// helper serve GetByID and List.
type scanner interface {
	Scan(dest ...any) error
}

func scanTodo(row scanner) (domain.Todo, error) {
	var (
		td     domain.Todo
		status string
	)
	if err := row.Scan(
		&td.ID, &td.Title, &td.Description, &status, &td.CreatedAt, &td.UpdatedAt,
	); err != nil {
		return domain.Todo{}, err
	}
	td.Status = domain.Status(status)
	return td, nil
}

// Package repository provides the Postgres-backed storage for Labels and their
// task associations. It is the only layer that speaks SQL and pgx; it maps
// driver errors to domain sentinels so raw pgx errors never leak past this
// boundary.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MussaShaukenov/todo-list/internal/label/domain"
)

// pgForeignKeyViolation is the SQLSTATE code Postgres returns when an INSERT
// violates a foreign key constraint (class 23, "integrity constraint
// violation"). We compare the raw code rather than depend on the pgerrcode
// module for a single constant.
const pgForeignKeyViolation = "23503"

// Postgres is a pgx-backed implementation of service.Repository.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres wraps a connection pool as a Postgres repository.
func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

const columns = `id, name, colour`

// Create inserts a new Label.
func (r *Postgres) Create(ctx context.Context, lb domain.Label) error {
	const query = `INSERT INTO labels (` + columns + `) VALUES ($1, $2, $3)`
	_, err := r.pool.Exec(ctx, query, lb.ID, lb.Name, lb.Colour.String())
	if err != nil {
		return fmt.Errorf("insert label: %w", err)
	}
	return nil
}

// GetByID loads a single Label, mapping the driver's no-rows condition to
// domain.ErrLabelNotFound.
func (r *Postgres) GetByID(ctx context.Context, id uuid.UUID) (domain.Label, error) {
	const query = `SELECT ` + columns + ` FROM labels WHERE id = $1`
	lb, err := scanLabel(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Label{}, domain.ErrLabelNotFound
		}
		return domain.Label{}, fmt.Errorf("get label: %w", err)
	}
	return lb, nil
}

// List returns all Labels, ordered by name.
func (r *Postgres) List(ctx context.Context) ([]domain.Label, error) {
	const query = `SELECT ` + columns + ` FROM labels ORDER BY name ASC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list labels: %w", err)
	}
	defer rows.Close()

	return collectLabels(rows)
}

// Update persists changes to an existing Label, mapping a zero-row result to
// domain.ErrLabelNotFound.
func (r *Postgres) Update(ctx context.Context, lb domain.Label) error {
	const query = `UPDATE labels SET name = $2, colour = $3 WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, lb.ID, lb.Name, lb.Colour.String())
	if err != nil {
		return fmt.Errorf("update label: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrLabelNotFound
	}
	return nil
}

// Delete removes a Label by id, mapping a zero-row result to
// domain.ErrLabelNotFound. Associated rows in task_labels are removed by the
// join table's ON DELETE CASCADE, which references labels but not todos, so the
// tasks themselves are untouched.
func (r *Postgres) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM labels WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete label: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrLabelNotFound
	}
	return nil
}

// Assign associates a label with a task. It is idempotent via ON CONFLICT DO
// NOTHING on the composite primary key, so re-assigning an existing pair is a
// no-op. The join table's foreign key onto labels maps a missing label to
// domain.ErrLabelNotFound.
func (r *Postgres) Assign(ctx context.Context, taskID, labelID uuid.UUID) error {
	const query = `INSERT INTO task_labels (task_id, label_id)
		VALUES ($1, $2)
		ON CONFLICT (task_id, label_id) DO NOTHING`
	_, err := r.pool.Exec(ctx, query, taskID, labelID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
			return domain.ErrLabelNotFound
		}
		return fmt.Errorf("assign label: %w", err)
	}
	return nil
}

// Unassign removes the association between a task and a label. Removing an
// absent association is a no-op, not an error.
func (r *Postgres) Unassign(ctx context.Context, taskID, labelID uuid.UUID) error {
	const query = `DELETE FROM task_labels WHERE task_id = $1 AND label_id = $2`
	_, err := r.pool.Exec(ctx, query, taskID, labelID)
	if err != nil {
		return fmt.Errorf("unassign label: %w", err)
	}
	return nil
}

// ListByTask returns the labels associated with a task, ordered by name.
func (r *Postgres) ListByTask(ctx context.Context, taskID uuid.UUID) ([]domain.Label, error) {
	const query = `SELECT ` + prefixedColumns + `
		FROM labels l
		JOIN task_labels tl ON tl.label_id = l.id
		WHERE tl.task_id = $1
		ORDER BY l.name ASC`
	rows, err := r.pool.Query(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("list labels by task: %w", err)
	}
	defer rows.Close()

	return collectLabels(rows)
}

// prefixedColumns is the column list qualified with the labels alias for joins.
const prefixedColumns = `l.id, l.name, l.colour`

// collectLabels scans every row of rs into a slice of Labels.
func collectLabels(rs pgx.Rows) ([]domain.Label, error) {
	labels := make([]domain.Label, 0)
	for rs.Next() {
		lb, err := scanLabel(rs)
		if err != nil {
			return nil, fmt.Errorf("scan label: %w", err)
		}
		labels = append(labels, lb)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("iterate labels: %w", err)
	}
	return labels, nil
}

// scanner is satisfied by both pgx.Row and pgx.Rows, letting a single scan
// helper serve the single-row and multi-row queries.
type scanner interface {
	Scan(dest ...any) error
}

func scanLabel(row scanner) (domain.Label, error) {
	var (
		lb     domain.Label
		colour string
	)
	if err := row.Scan(&lb.ID, &lb.Name, &colour); err != nil {
		return domain.Label{}, err
	}
	lb.Colour = domain.Colour(colour)
	return lb, nil
}

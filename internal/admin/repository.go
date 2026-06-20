package admin

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type FirmRow struct {
	ID        uuid.UUID
	Name      string
	Status    string
	UserCount int64
	CreatedAt time.Time
}

// ListFirms returns every firm with its employee count.
func (r *Repository) ListFirms(ctx context.Context) ([]FirmRow, error) {
	const query = `
		SELECT f.id, f.name, f.status, COUNT(u.id) AS user_count, f.created_at
		FROM firms f
		LEFT JOIN users u ON u.firm_id = f.id
		GROUP BY f.id
		ORDER BY f.created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []FirmRow
	for rows.Next() {
		var row FirmRow
		if err := rows.Scan(&row.ID, &row.Name, &row.Status, &row.UserCount, &row.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, row)
	}

	return out, rows.Err()
}

// CreateFirm inserts a new (empty) firm and returns it.
func (r *Repository) CreateFirm(ctx context.Context, name string) (*FirmRow, error) {
	const query = `
		INSERT INTO firms (name)
		VALUES ($1)
		RETURNING id, name, status, created_at
	`

	var row FirmRow
	if err := r.db.QueryRow(ctx, query, name).Scan(
		&row.ID, &row.Name, &row.Status, &row.CreatedAt,
	); err != nil {
		return nil, err
	}
	row.UserCount = 0
	return &row, nil
}

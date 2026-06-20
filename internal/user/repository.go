package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrEmailTaken   = errors.New("email already registered")
	ErrRoleNotFound = errors.New("role not found")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Row is a user as stored, with its (first) role name resolved.
type Row struct {
	ID          uuid.UUID
	Name        string
	Email       string
	Status      string
	Role        *string
	LastLoginAt *time.Time
	CreatedAt   time.Time
}

func (r *Repository) ListByFirm(ctx context.Context, firmID uuid.UUID) ([]Row, error) {
	const query = `
		SELECT u.id, u.name, u.email, u.status,
		       (SELECT r.name
		          FROM user_roles ur
		          JOIN roles r ON r.id = ur.role_id
		         WHERE ur.user_id = u.id
		         ORDER BY r.name
		         LIMIT 1) AS role,
		       u.last_login_at, u.created_at
		FROM users u
		WHERE u.firm_id = $1
		ORDER BY u.created_at DESC
	`

	rows, err := r.db.Query(ctx, query, firmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Row
	for rows.Next() {
		var row Row
		if err := rows.Scan(
			&row.ID, &row.Name, &row.Email, &row.Status,
			&row.Role, &row.LastLoginAt, &row.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}

	return out, rows.Err()
}

// Create inserts a user into the given firm and assigns a role, in one
// transaction. Returns ErrRoleNotFound / ErrEmailTaken for the obvious cases.
func (r *Repository) Create(
	ctx context.Context,
	firmID uuid.UUID,
	email string,
	passwordHash string,
	name string,
	roleName string,
) (*Row, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var roleID uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id FROM roles WHERE name = $1`, roleName).Scan(&roleID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}

	var row Row
	err = tx.QueryRow(ctx, `
		INSERT INTO users (firm_id, email, password_hash, name)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, status, last_login_at, created_at
	`, firmID, email, passwordHash, name).Scan(
		&row.ID, &row.Name, &row.Email, &row.Status, &row.LastLoginAt, &row.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`,
		row.ID, roleID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	row.Role = &roleName
	return &row, nil
}

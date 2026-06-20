package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	const query = `
		SELECT u.id, u.firm_id, u.email, u.password_hash, u.name, u.status, u.last_login_at,
		       COALESCE(ARRAY_AGG(rl.name) FILTER (WHERE rl.name IS NOT NULL), ARRAY[]::text[]) AS roles
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles rl ON rl.id = ur.role_id
		WHERE u.email = $1
		GROUP BY u.id
		LIMIT 1
	`

	var user User

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.FirmID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.Status,
		&user.LastLoginAt,
		&user.Roles,
	)

	if err != nil {
		return nil, errors.New("user not found")
	}

	return &user, nil
}

func (r *Repository) CreateSession(
	ctx context.Context,
	userID uuid.UUID,
	firmID uuid.UUID,
	tokenHash string,
	expiresAt time.Time,
) error {
	const query = `
		INSERT INTO sessions (
			id, user_id, firm_id, token_hash, expires_at, created_at
		)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`

	_, err := r.db.Exec(
		ctx,
		query,
		uuid.New(),
		userID,
		firmID,
		tokenHash,
		expiresAt,
	)

	return err
}

func (r *Repository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	const query = `
		UPDATE users
		SET last_login_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, userID)

	return err
}

// CreateFirmWithUser creates a firm and its first user in a single transaction.
// users.firm_id is NOT NULL, so a user can't exist without a firm — both rows
// must be created together or not at all. A duplicate email (unique violation)
// is translated into ErrEmailTaken.
func (r *Repository) CreateFirmWithUser(
	ctx context.Context,
	firmName string,
	email string,
	passwordHash string,
	name string,
) (*User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) // no-op if the tx already committed

	var firmID uuid.UUID
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO firms (name) VALUES ($1) RETURNING id`,
		firmName,
	).Scan(&firmID); err != nil {
		return nil, err
	}

	const insertUser = `
		INSERT INTO users (firm_id, email, password_hash, name)
		VALUES ($1, $2, $3, $4)
		RETURNING id, firm_id, email, password_hash, name, status, last_login_at
	`

	var user User
	err = tx.QueryRow(ctx, insertUser, firmID, email, passwordHash, name).Scan(
		&user.ID,
		&user.FirmID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.Status,
		&user.LastLoginAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &user, nil
}

// FindSessionUser resolves an active (non-expired, non-revoked) session token
// hash to its user, including role names. Used by the auth middleware on every
// protected request.
func (r *Repository) FindSessionUser(ctx context.Context, tokenHash string) (*User, error) {
	const query = `
		SELECT u.id, u.firm_id, u.email, u.name, u.status,
		       COALESCE(ARRAY_AGG(rl.name) FILTER (WHERE rl.name IS NOT NULL), ARRAY[]::text[]) AS roles
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles rl ON rl.id = ur.role_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > NOW()
		GROUP BY u.id
		LIMIT 1
	`

	var user User
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&user.ID,
		&user.FirmID,
		&user.Email,
		&user.Name,
		&user.Status,
		&user.Roles,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// EnsureSuperAdmin idempotently creates the platform firm, the superadmin user
// (if the email is not already taken), and the SuperAdmin role assignment.
// Existing accounts are left untouched (no password reset).
func (r *Repository) EnsureSuperAdmin(
	ctx context.Context,
	email string,
	passwordHash string,
	name string,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`INSERT INTO firms (id, name, status) VALUES ($1, 'Ledgerly Platform', 'active')
		 ON CONFLICT (id) DO NOTHING`,
		PlatformFirmID,
	); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO users (firm_id, email, password_hash, name, status)
		 VALUES ($1, $2, $3, $4, 'active')
		 ON CONFLICT (email) DO NOTHING`,
		PlatformFirmID, email, passwordHash, name,
	); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id)
		 SELECT u.id, rl.id FROM users u, roles rl
		 WHERE u.email = $1 AND rl.name = $2
		 ON CONFLICT (user_id, role_id) DO NOTHING`,
		email, RoleSuperAdmin,
	); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

package engagement

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrClientNotFound     = errors.New("client not found in firm")
	ErrEngagementNotFound = errors.New("engagement not found")
	ErrUserNotFound       = errors.New("user not found in firm")
	ErrTaskNotFound       = errors.New("task not found")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type Row struct {
	ID          uuid.UUID
	Name        string
	ClientID    uuid.UUID
	ClientName  string
	Status      string
	FiscalYear  *int
	PeriodStart *time.Time
	PeriodEnd   *time.Time
	PartnerName string
	ManagerName string
	TeamCount   int
	CreatedAt   time.Time
}

type TeamRow struct {
	UserID uuid.UUID
	Name   string
	Email  string
	Role   string
}

type CreateParams struct {
	FirmID      uuid.UUID
	ClientID    uuid.UUID
	Name        string
	PeriodStart *time.Time
	PeriodEnd   *time.Time
	FiscalYear  *int
	PartnerID   *uuid.UUID
	ManagerID   *uuid.UUID
	CreatedBy   uuid.UUID
}

const engagementSelect = `
	SELECT e.id, e.name, e.client_id, c.name,
	       e.status, e.fiscal_year, e.period_start, e.period_end,
	       COALESCE(p.name, ''), COALESCE(m.name, ''),
	       (SELECT COUNT(*) FROM engagement_team t WHERE t.engagement_id = e.id),
	       e.created_at
	FROM engagements e
	JOIN clients c ON c.id = e.client_id
	LEFT JOIN users p ON p.id = e.partner_id
	LEFT JOIN users m ON m.id = e.manager_id`

func scanEngagement(scan func(dest ...any) error) (Row, error) {
	var row Row
	err := scan(
		&row.ID, &row.Name, &row.ClientID, &row.ClientName,
		&row.Status, &row.FiscalYear, &row.PeriodStart, &row.PeriodEnd,
		&row.PartnerName, &row.ManagerName, &row.TeamCount, &row.CreatedAt,
	)
	return row, err
}

func (r *Repository) ListByFirm(ctx context.Context, firmID uuid.UUID) ([]Row, error) {
	rows, err := r.db.Query(ctx, engagementSelect+` WHERE e.firm_id = $1 ORDER BY e.created_at DESC`, firmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Row
	for rows.Next() {
		row, err := scanEngagement(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, firmID, id uuid.UUID) (*Row, error) {
	row, err := scanEngagement(
		r.db.QueryRow(ctx, engagementSelect+` WHERE e.firm_id = $1 AND e.id = $2`, firmID, id).Scan,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrEngagementNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// Create inserts an engagement only if the client belongs to the firm; otherwise
// ErrClientNotFound. Optional params (dates, fiscal year, partner, manager) are
// passed as interface{} so nil becomes SQL NULL.
func (r *Repository) Create(ctx context.Context, p CreateParams) (*Row, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const insert = `
		INSERT INTO engagements (firm_id, client_id, name, period_start, period_end, fiscal_year, partner_id, manager_id, created_by, status)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, 'draft'
		WHERE EXISTS (SELECT 1 FROM clients WHERE id = $2 AND firm_id = $1)
		RETURNING id`

	var id uuid.UUID
	err = tx.QueryRow(ctx, insert,
		p.FirmID, p.ClientID, p.Name,
		nullable(p.PeriodStart), nullable(p.PeriodEnd), nullable(p.FiscalYear),
		nullableID(p.PartnerID), nullableID(p.ManagerID), p.CreatedBy,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrClientNotFound
	}
	if err != nil {
		return nil, err
	}

	// Auto-generate from the firm's templates (seeded with defaults on first use).
	if err := seedFirmTemplates(ctx, tx, p.FirmID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO document_requests (engagement_id, title, description, status, created_by)
		SELECT $1, title, description, 'not_requested', $2
		FROM pbc_templates WHERE firm_id = $3 ORDER BY sort_order`,
		id, p.CreatedBy, p.FirmID,
	); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO engagement_audit_tasks (engagement_id, title, description, status, priority, created_by)
		SELECT $1, procedure, 'Area: ' || audit_area, 'todo', 'medium', $2
		FROM audit_program_templates WHERE firm_id = $3 ORDER BY sort_order`,
		id, p.CreatedBy, p.FirmID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetByID(ctx, p.FirmID, id)
}

func (r *Repository) ListTeam(ctx context.Context, engagementID uuid.UUID) ([]TeamRow, error) {
	const query = `
		SELECT t.user_id, u.name, u.email, t.role_in_engagement
		FROM engagement_team t
		JOIN users u ON u.id = t.user_id
		WHERE t.engagement_id = $1
		ORDER BY t.created_at`

	rows, err := r.db.Query(ctx, query, engagementID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TeamRow
	for rows.Next() {
		var tr TeamRow
		if err := rows.Scan(&tr.UserID, &tr.Name, &tr.Email, &tr.Role); err != nil {
			return nil, err
		}
		out = append(out, tr)
	}
	return out, rows.Err()
}

// AssignTeam adds (or re-roles) a firm user on an engagement. Validates that both
// the engagement and the user belong to the firm.
func (r *Repository) AssignTeam(ctx context.Context, firmID, engagementID, userID uuid.UUID, role string) (*TeamRow, error) {
	var exists bool
	if err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM engagements WHERE id = $1 AND firm_id = $2)`,
		engagementID, firmID,
	).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrEngagementNotFound
	}

	tr := TeamRow{UserID: userID, Role: role}
	if err := r.db.QueryRow(ctx,
		`SELECT name, email FROM users WHERE id = $1 AND firm_id = $2`,
		userID, firmID,
	).Scan(&tr.Name, &tr.Email); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if _, err := r.db.Exec(ctx,
		`INSERT INTO engagement_team (engagement_id, user_id, role_in_engagement)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (engagement_id, user_id) DO UPDATE SET role_in_engagement = EXCLUDED.role_in_engagement`,
		engagementID, userID, role,
	); err != nil {
		return nil, err
	}

	return &tr, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, firmID, id uuid.UUID, status string) (*Row, error) {
	tag, err := r.db.Exec(ctx,
		`UPDATE engagements SET status = $3, updated_at = NOW() WHERE id = $2 AND firm_id = $1`,
		firmID, id, status,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrEngagementNotFound
	}
	return r.GetByID(ctx, firmID, id)
}

// nullable returns nil (SQL NULL) for a nil pointer, else the dereferenced value.
func nullable[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullableID(p *uuid.UUID) any {
	if p == nil {
		return nil
	}
	return *p
}

type DocumentRow struct {
	ID          uuid.UUID
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
}

func (r *Repository) ListDocuments(ctx context.Context, firmID, engagementID uuid.UUID) ([]DocumentRow, error) {
	const query = `
		SELECT d.id, d.title, COALESCE(d.description, ''), d.status, d.created_at
		FROM document_requests d
		JOIN engagements e ON e.id = d.engagement_id
		WHERE d.engagement_id = $1 AND e.firm_id = $2
		ORDER BY d.created_at, d.title`

	rows, err := r.db.Query(ctx, query, engagementID, firmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DocumentRow
	for rows.Next() {
		var d DocumentRow
		if err := rows.Scan(&d.ID, &d.Title, &d.Description, &d.Status, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

type TaskRow struct {
	ID           uuid.UUID
	Title        string
	Description  string
	Status       string
	Priority     string
	AssignedToID string // "" if unassigned
	AssignedName string
	DueDate      *time.Time
	CreatedAt    time.Time
}

const taskSelect = `
	SELECT t.id, t.title, COALESCE(t.description, ''), t.status, t.priority,
	       COALESCE(t.assigned_to::text, ''), COALESCE(a.name, ''), t.due_date, t.created_at
	FROM engagement_audit_tasks t
	JOIN engagements e ON e.id = t.engagement_id
	LEFT JOIN users a ON a.id = t.assigned_to`

func scanTask(scan func(dest ...any) error) (TaskRow, error) {
	var t TaskRow
	err := scan(
		&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.AssignedToID, &t.AssignedName, &t.DueDate, &t.CreatedAt,
	)
	return t, err
}

func (r *Repository) ListTasks(ctx context.Context, firmID, engagementID uuid.UUID) ([]TaskRow, error) {
	rows, err := r.db.Query(ctx,
		taskSelect+` WHERE t.engagement_id = $1 AND e.firm_id = $2 ORDER BY t.created_at, t.title`,
		engagementID, firmID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TaskRow
	for rows.Next() {
		t, err := scanTask(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repository) GetTask(ctx context.Context, firmID, taskID uuid.UUID) (*TaskRow, error) {
	t, err := scanTask(r.db.QueryRow(ctx, taskSelect+` WHERE t.id = $1 AND e.firm_id = $2`, taskID, firmID).Scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) CreateTask(ctx context.Context, firmID, engagementID uuid.UUID, title, description string, assignedTo *uuid.UUID, dueDate *time.Time, priority string, createdBy uuid.UUID) (*TaskRow, error) {
	const insert = `
		INSERT INTO engagement_audit_tasks (engagement_id, title, description, assigned_to, due_date, priority, status, created_by)
		SELECT $1, $2, $3, $4, $5, $6, 'todo', $7
		WHERE EXISTS (SELECT 1 FROM engagements WHERE id = $1 AND firm_id = $8)
		RETURNING id`

	var id uuid.UUID
	err := r.db.QueryRow(ctx, insert,
		engagementID, title, description, nullableID(assignedTo), nullable(dueDate), priority, createdBy, firmID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrEngagementNotFound
	}
	if err != nil {
		return nil, err
	}
	return r.GetTask(ctx, firmID, id)
}

func (r *Repository) UpdateTask(ctx context.Context, firmID, taskID uuid.UUID, assignedTo *uuid.UUID, dueDate *time.Time, priority, status string) (*TaskRow, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE engagement_audit_tasks t
		SET assigned_to = $3, due_date = $4, priority = $5, status = $6, updated_at = NOW()
		FROM engagements e
		WHERE t.id = $2 AND e.id = t.engagement_id AND e.firm_id = $1`,
		firmID, taskID, nullableID(assignedTo), nullable(dueDate), priority, status,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrTaskNotFound
	}
	return r.GetTask(ctx, firmID, taskID)
}

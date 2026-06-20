package workingpaper

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound           = errors.New("working paper not found")
	ErrEngagementNotFound = errors.New("engagement not found in firm")
	ErrAttachmentNotFound = errors.New("attachment not found")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type Row struct {
	ID             uuid.UUID
	EngagementID   uuid.UUID
	EngagementName string
	Reference      string
	Title          string
	Objective      string
	Procedure      string
	Finding        string
	Conclusion     string
	Status         string
	PreparedByName string
	PreparedAt     *time.Time
	ReviewedByName string
	ReviewedAt     *time.Time
	LockedAt       *time.Time
	CreatedAt      time.Time
}

type AttachmentRow struct {
	ID        uuid.UUID
	FileName  string
	MimeType  string
	SizeBytes int64
	CreatedAt time.Time
}

const wpSelect = `
	SELECT wp.id, wp.engagement_id, eng.name,
	       COALESCE(wp.reference, ''), wp.title,
	       COALESCE(wp.objective, ''), COALESCE(wp.procedure, ''), COALESCE(wp.finding, ''), COALESCE(wp.conclusion, ''),
	       wp.status,
	       COALESCE(pb.name, ''), wp.prepared_at,
	       COALESCE(rb.name, ''), wp.reviewed_at,
	       wp.locked_at, wp.created_at
	FROM working_papers wp
	JOIN engagements eng ON eng.id = wp.engagement_id
	LEFT JOIN users pb ON pb.id = wp.prepared_by
	LEFT JOIN users rb ON rb.id = wp.reviewed_by`

func scanWP(scan func(dest ...any) error) (Row, error) {
	var r Row
	err := scan(
		&r.ID, &r.EngagementID, &r.EngagementName,
		&r.Reference, &r.Title,
		&r.Objective, &r.Procedure, &r.Finding, &r.Conclusion,
		&r.Status,
		&r.PreparedByName, &r.PreparedAt,
		&r.ReviewedByName, &r.ReviewedAt,
		&r.LockedAt, &r.CreatedAt,
	)
	return r, err
}

func (r *Repository) query(ctx context.Context, where string, args ...any) ([]Row, error) {
	rows, err := r.db.Query(ctx, wpSelect+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Row
	for rows.Next() {
		row, err := scanWP(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repository) ListByFirm(ctx context.Context, firmID uuid.UUID) ([]Row, error) {
	return r.query(ctx, ` WHERE eng.firm_id = $1 ORDER BY wp.created_at DESC`, firmID)
}

func (r *Repository) ListByEngagement(ctx context.Context, firmID, engagementID uuid.UUID) ([]Row, error) {
	return r.query(ctx, ` WHERE eng.firm_id = $1 AND wp.engagement_id = $2 ORDER BY wp.created_at DESC`, firmID, engagementID)
}

func (r *Repository) GetByID(ctx context.Context, firmID, id uuid.UUID) (*Row, error) {
	row, err := scanWP(r.db.QueryRow(ctx, wpSelect+` WHERE eng.firm_id = $1 AND wp.id = $2`, firmID, id).Scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

type CreateParams struct {
	FirmID       uuid.UUID
	EngagementID uuid.UUID
	Reference    string
	Title        string
	Objective    string
	Procedure    string
	Finding      string
	Conclusion   string
}

func (r *Repository) Create(ctx context.Context, p CreateParams) (*Row, error) {
	const insert = `
		INSERT INTO working_papers (engagement_id, reference, title, objective, procedure, finding, conclusion, status)
		SELECT $1, $2, $3, $4, $5, $6, $7, 'draft'
		WHERE EXISTS (SELECT 1 FROM engagements WHERE id = $1 AND firm_id = $8)
		RETURNING id`

	var id uuid.UUID
	err := r.db.QueryRow(ctx, insert,
		p.EngagementID, p.Reference, p.Title, p.Objective, p.Procedure, p.Finding, p.Conclusion, p.FirmID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrEngagementNotFound
	}
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, p.FirmID, id)
}

func (r *Repository) Update(ctx context.Context, firmID, id uuid.UUID, reference, title, objective, procedure, finding, conclusion string) (*Row, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE working_papers wp
		SET reference = $3, title = $4, objective = $5, procedure = $6, finding = $7, conclusion = $8, updated_at = NOW()
		FROM engagements e
		WHERE wp.id = $2 AND e.id = wp.engagement_id AND e.firm_id = $1`,
		firmID, id, reference, title, objective, procedure, finding, conclusion,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, firmID, id)
}

// UpdateStatus sets the status and records sign-off metadata (prepared/reviewed
// actor + timestamp, or lock timestamp) depending on the target status.
func (r *Repository) UpdateStatus(ctx context.Context, firmID, id, actorID uuid.UUID, status string) (*Row, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE working_papers wp SET
			status      = $4,
			prepared_by = CASE WHEN $4 = 'prepared' THEN $3 ELSE wp.prepared_by END,
			prepared_at = CASE WHEN $4 = 'prepared' THEN NOW() ELSE wp.prepared_at END,
			reviewed_by = CASE WHEN $4 = 'reviewed' THEN $3 ELSE wp.reviewed_by END,
			reviewed_at = CASE WHEN $4 = 'reviewed' THEN NOW() ELSE wp.reviewed_at END,
			locked_at   = CASE WHEN $4 = 'locked' THEN NOW() ELSE wp.locked_at END,
			updated_at  = NOW()
		FROM engagements e
		WHERE wp.id = $2 AND e.id = wp.engagement_id AND e.firm_id = $1`,
		firmID, id, actorID, status,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, firmID, id)
}

func (r *Repository) ListAttachments(ctx context.Context, wpID uuid.UUID) ([]AttachmentRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, file_name, COALESCE(mime_type, ''), COALESCE(size_bytes, 0), created_at
		FROM working_paper_attachments
		WHERE working_paper_id = $1
		ORDER BY created_at DESC`, wpID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AttachmentRow
	for rows.Next() {
		var a AttachmentRow
		if err := rows.Scan(&a.ID, &a.FileName, &a.MimeType, &a.SizeBytes, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) AddAttachment(ctx context.Context, wpID, uploadedBy uuid.UUID, fileName, storageKey, mimeType string, size int64) (*AttachmentRow, error) {
	var a AttachmentRow
	err := r.db.QueryRow(ctx, `
		INSERT INTO working_paper_attachments (working_paper_id, file_name, storage_key, mime_type, size_bytes, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, file_name, COALESCE(mime_type, ''), COALESCE(size_bytes, 0), created_at`,
		wpID, fileName, storageKey, mimeType, size, uploadedBy,
	).Scan(&a.ID, &a.FileName, &a.MimeType, &a.SizeBytes, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) AttachmentForDownload(ctx context.Context, firmID, attachmentID uuid.UUID) (name, key, mime string, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT att.file_name, att.storage_key, COALESCE(att.mime_type, '')
		FROM working_paper_attachments att
		JOIN working_papers wp ON wp.id = att.working_paper_id
		JOIN engagements e ON e.id = wp.engagement_id
		WHERE att.id = $1 AND e.firm_id = $2`,
		attachmentID, firmID,
	).Scan(&name, &key, &mime)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", ErrAttachmentNotFound
	}
	return name, key, mime, err
}

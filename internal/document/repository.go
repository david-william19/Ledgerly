package document

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRequestNotFound = errors.New("document request not found")
	ErrFileNotFound    = errors.New("file not found")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type FileRow struct {
	ID        uuid.UUID
	Version   int
	FileName  string
	MimeType  string
	SizeBytes int64
	CreatedAt time.Time
}

// RequestInFirm reports whether a document request belongs to the given firm
// (via its engagement).
func (r *Repository) RequestInFirm(ctx context.Context, firmID, requestID uuid.UUID) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM document_requests d
			JOIN engagements e ON e.id = d.engagement_id
			WHERE d.id = $1 AND e.firm_id = $2
		)`, requestID, firmID).Scan(&ok)
	return ok, err
}

func (r *Repository) ListFiles(ctx context.Context, requestID uuid.UUID) ([]FileRow, error) {
	const query = `
		SELECT id, version, file_name, COALESCE(mime_type, ''), COALESCE(size_bytes, 0), created_at
		FROM document_files
		WHERE document_request_id = $1
		ORDER BY version DESC`

	rows, err := r.db.Query(ctx, query, requestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []FileRow
	for rows.Next() {
		var f FileRow
		if err := rows.Scan(&f.ID, &f.Version, &f.FileName, &f.MimeType, &f.SizeBytes, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// AddFile inserts a new file version (never overwrites — version = max+1) and
// moves the request to "uploaded", atomically.
func (r *Repository) AddFile(ctx context.Context, requestID, uploadedBy uuid.UUID, fileName, storageKey, mimeType string, size int64) (*FileRow, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var f FileRow
	if err := tx.QueryRow(ctx, `
		INSERT INTO document_files (document_request_id, version, file_name, storage_key, mime_type, size_bytes, uploaded_by)
		VALUES ($1, (SELECT COALESCE(MAX(version), 0) + 1 FROM document_files WHERE document_request_id = $1), $2, $3, $4, $5, $6)
		RETURNING id, version, file_name, COALESCE(mime_type, ''), COALESCE(size_bytes, 0), created_at`,
		requestID, fileName, storageKey, mimeType, size, uploadedBy,
	).Scan(&f.ID, &f.Version, &f.FileName, &f.MimeType, &f.SizeBytes, &f.CreatedAt); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx,
		`UPDATE document_requests SET status = 'uploaded', updated_at = NOW() WHERE id = $1`,
		requestID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, firmID, requestID uuid.UUID, status string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE document_requests SET status = $3, updated_at = NOW()
		WHERE id = $2
		  AND EXISTS (SELECT 1 FROM engagements e WHERE e.id = document_requests.engagement_id AND e.firm_id = $1)`,
		firmID, requestID, status,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRequestNotFound
	}
	return nil
}

// FileForDownload returns the file's name, storage key and mime type if it
// belongs to the firm.
func (r *Repository) FileForDownload(ctx context.Context, firmID, fileID uuid.UUID) (name, key, mime string, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT f.file_name, f.storage_key, COALESCE(f.mime_type, '')
		FROM document_files f
		JOIN document_requests d ON d.id = f.document_request_id
		JOIN engagements e ON e.id = d.engagement_id
		WHERE f.id = $1 AND e.firm_id = $2`,
		fileID, firmID,
	).Scan(&name, &key, &mime)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", ErrFileNotFound
	}
	return name, key, mime, err
}

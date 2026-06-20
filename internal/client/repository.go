package client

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

type Row struct {
	ID            uuid.UUID
	Name          string
	LegalName     string
	TaxID         string
	Industry      string
	ContactPerson string
	ContactEmail  string
	ContactPhone  string
	Status        string
	CreatedAt     time.Time
}

// selectColumns coalesces nullable text to '' so callers always get strings.
const selectColumns = `
	id, name,
	COALESCE(legal_name, ''), COALESCE(tax_id, ''), COALESCE(industry, ''),
	COALESCE(contact_person, ''), COALESCE(contact_email, ''), COALESCE(contact_phone, ''),
	status, created_at`

func (r *Repository) ListByFirm(ctx context.Context, firmID uuid.UUID) ([]Row, error) {
	query := `SELECT ` + selectColumns + ` FROM clients WHERE firm_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, firmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Row
	for rows.Next() {
		var row Row
		if err := rows.Scan(
			&row.ID, &row.Name, &row.LegalName, &row.TaxID, &row.Industry,
			&row.ContactPerson, &row.ContactEmail, &row.ContactPhone, &row.Status, &row.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}

	return out, rows.Err()
}

func (r *Repository) Create(ctx context.Context, firmID, createdBy uuid.UUID, req CreateClientRequest) (*Row, error) {
	query := `
		INSERT INTO clients (firm_id, name, legal_name, tax_id, industry, contact_person, contact_email, contact_phone, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING ` + selectColumns

	var row Row
	if err := r.db.QueryRow(ctx, query,
		firmID, req.Name, req.LegalName, req.TaxID, req.Industry,
		req.ContactPerson, req.ContactEmail, req.ContactPhone, createdBy,
	).Scan(
		&row.ID, &row.Name, &row.LegalName, &row.TaxID, &row.Industry,
		&row.ContactPerson, &row.ContactEmail, &row.ContactPhone, &row.Status, &row.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &row, nil
}

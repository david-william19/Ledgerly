package client

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, firmID uuid.UUID) ([]ClientResponse, error) {
	rows, err := s.repo.ListByFirm(ctx, firmID)
	if err != nil {
		return nil, err
	}

	out := make([]ClientResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toResponse(row))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, firmID, createdBy uuid.UUID, req CreateClientRequest) (*ClientResponse, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.LegalName = strings.TrimSpace(req.LegalName)
	req.TaxID = strings.TrimSpace(req.TaxID)
	req.Industry = strings.TrimSpace(req.Industry)
	req.ContactPerson = strings.TrimSpace(req.ContactPerson)
	req.ContactEmail = strings.ToLower(strings.TrimSpace(req.ContactEmail))
	req.ContactPhone = strings.TrimSpace(req.ContactPhone)

	row, err := s.repo.Create(ctx, firmID, createdBy, req)
	if err != nil {
		return nil, err
	}

	resp := toResponse(*row)
	return &resp, nil
}

func toResponse(row Row) ClientResponse {
	return ClientResponse{
		ID:            row.ID.String(),
		Name:          row.Name,
		LegalName:     row.LegalName,
		TaxID:         row.TaxID,
		Industry:      row.Industry,
		ContactPerson: row.ContactPerson,
		ContactEmail:  row.ContactEmail,
		ContactPhone:  row.ContactPhone,
		Status:        row.Status,
		CreatedAt:     row.CreatedAt,
	}
}

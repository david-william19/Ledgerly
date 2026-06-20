package user

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// allowedRoles are the MVP roles a user can be created with (MVP §6).
var allowedRoles = map[string]bool{
	"AdminFirm": true,
	"Partner":   true,
	"Manager":   true,
	"Senior":    true,
	"Junior":    true,
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, firmID uuid.UUID) ([]UserResponse, error) {
	rows, err := s.repo.ListByFirm(ctx, firmID)
	if err != nil {
		return nil, err
	}

	out := make([]UserResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toResponse(row))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, firmID uuid.UUID, req CreateUserRequest) (*UserResponse, error) {
	if !allowedRoles[req.Role] {
		return nil, ErrRoleNotFound
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	row, err := s.repo.Create(
		ctx,
		firmID,
		strings.ToLower(strings.TrimSpace(req.Email)),
		string(passwordHash),
		strings.TrimSpace(req.Name),
		req.Role,
	)
	if err != nil {
		return nil, err
	}

	resp := toResponse(*row)
	return &resp, nil
}

func toResponse(row Row) UserResponse {
	role := ""
	if row.Role != nil {
		role = *row.Role
	}
	return UserResponse{
		ID:          row.ID.String(),
		Name:        row.Name,
		Email:       row.Email,
		Role:        role,
		Status:      row.Status,
		LastLoginAt: row.LastLoginAt,
		CreatedAt:   row.CreatedAt,
	}
}

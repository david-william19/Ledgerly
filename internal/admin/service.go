package admin

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"ledgerly-api/internal/user"
)

// Service provides cross-firm (platform-admin) operations. User operations are
// delegated to the user service with an explicit target firm.
type Service struct {
	repo  *Repository
	users *user.Service
}

func NewService(repo *Repository, users *user.Service) *Service {
	return &Service{repo: repo, users: users}
}

func (s *Service) ListFirms(ctx context.Context) ([]FirmResponse, error) {
	rows, err := s.repo.ListFirms(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]FirmResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toFirmResponse(row))
	}
	return out, nil
}

func (s *Service) CreateFirm(ctx context.Context, name string) (*FirmResponse, error) {
	row, err := s.repo.CreateFirm(ctx, strings.TrimSpace(name))
	if err != nil {
		return nil, err
	}
	resp := toFirmResponse(*row)
	return &resp, nil
}

func (s *Service) ListFirmUsers(ctx context.Context, firmID uuid.UUID) ([]user.UserResponse, error) {
	return s.users.List(ctx, firmID)
}

func (s *Service) CreateFirmUser(ctx context.Context, firmID uuid.UUID, req user.CreateUserRequest) (*user.UserResponse, error) {
	return s.users.Create(ctx, firmID, req)
}

func toFirmResponse(row FirmRow) FirmResponse {
	return FirmResponse{
		ID:        row.ID.String(),
		Name:      row.Name,
		Status:    row.Status,
		UserCount: int(row.UserCount),
		CreatedAt: row.CreatedAt,
	}
}

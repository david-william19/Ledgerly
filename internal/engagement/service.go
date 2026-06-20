package engagement

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid input")

var allowedStatuses = map[string]bool{
	"draft":        true,
	"planning":     true,
	"fieldwork":    true,
	"review":       true,
	"finalization": true,
	"completed":    true,
	"archived":     true,
}

var allowedRoles = map[string]bool{
	"partner": true,
	"manager": true,
	"senior":  true,
	"junior":  true,
}

var allowedTaskStatuses = map[string]bool{
	"todo":        true,
	"in_progress": true,
	"blocked":     true,
	"done":        true,
}

var allowedPriorities = map[string]bool{
	"low":    true,
	"medium": true,
	"high":   true,
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, firmID uuid.UUID) ([]EngagementResponse, error) {
	rows, err := s.repo.ListByFirm(ctx, firmID)
	if err != nil {
		return nil, err
	}
	out := make([]EngagementResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toResponse(row))
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, firmID, id uuid.UUID) (*EngagementResponse, error) {
	row, err := s.repo.GetByID(ctx, firmID, id)
	if err != nil {
		return nil, err
	}
	team, err := s.repo.ListTeam(ctx, id)
	if err != nil {
		return nil, err
	}

	resp := toResponse(*row)
	resp.Team = make([]TeamMember, 0, len(team))
	for _, t := range team {
		resp.Team = append(resp.Team, TeamMember{
			UserID: t.UserID.String(),
			Name:   t.Name,
			Email:  t.Email,
			Role:   t.Role,
		})
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, firmID, createdBy uuid.UUID, req CreateEngagementRequest) (*EngagementResponse, error) {
	clientID, err := uuid.Parse(req.ClientID)
	if err != nil {
		return nil, ErrInvalidInput
	}

	params := CreateParams{
		FirmID:     firmID,
		ClientID:   clientID,
		Name:       strings.TrimSpace(req.Name),
		FiscalYear: req.FiscalYear,
		CreatedBy:  createdBy,
	}

	if params.PartnerID, err = parseOptionalID(req.PartnerID); err != nil {
		return nil, ErrInvalidInput
	}
	if params.ManagerID, err = parseOptionalID(req.ManagerID); err != nil {
		return nil, ErrInvalidInput
	}
	if params.PeriodStart, err = parseOptionalDate(req.PeriodStart); err != nil {
		return nil, ErrInvalidInput
	}
	if params.PeriodEnd, err = parseOptionalDate(req.PeriodEnd); err != nil {
		return nil, ErrInvalidInput
	}

	row, err := s.repo.Create(ctx, params)
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	return &resp, nil
}

func (s *Service) AssignTeam(ctx context.Context, firmID, engagementID uuid.UUID, req AssignTeamRequest) (*TeamMember, error) {
	if !allowedRoles[req.Role] {
		return nil, ErrInvalidInput
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, ErrInvalidInput
	}

	tr, err := s.repo.AssignTeam(ctx, firmID, engagementID, userID, req.Role)
	if err != nil {
		return nil, err
	}
	return &TeamMember{
		UserID: tr.UserID.String(),
		Name:   tr.Name,
		Email:  tr.Email,
		Role:   tr.Role,
	}, nil
}

func (s *Service) UpdateStatus(ctx context.Context, firmID, id uuid.UUID, status string) (*EngagementResponse, error) {
	if !allowedStatuses[status] {
		return nil, ErrInvalidInput
	}
	row, err := s.repo.UpdateStatus(ctx, firmID, id, status)
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	return &resp, nil
}

func (s *Service) ListDocuments(ctx context.Context, firmID, engagementID uuid.UUID) ([]DocumentResponse, error) {
	rows, err := s.repo.ListDocuments(ctx, firmID, engagementID)
	if err != nil {
		return nil, err
	}
	out := make([]DocumentResponse, 0, len(rows))
	for _, d := range rows {
		out = append(out, DocumentResponse{
			ID:          d.ID.String(),
			Title:       d.Title,
			Description: d.Description,
			Status:      d.Status,
			CreatedAt:   d.CreatedAt,
		})
	}
	return out, nil
}

func (s *Service) ListTasks(ctx context.Context, firmID, engagementID uuid.UUID) ([]TaskResponse, error) {
	rows, err := s.repo.ListTasks(ctx, firmID, engagementID)
	if err != nil {
		return nil, err
	}
	out := make([]TaskResponse, 0, len(rows))
	for _, t := range rows {
		out = append(out, toTaskResponse(t))
	}
	return out, nil
}

func (s *Service) CreateTask(ctx context.Context, firmID, engagementID, createdBy uuid.UUID, req CreateTaskRequest) (*TaskResponse, error) {
	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}
	if !allowedPriorities[priority] {
		return nil, ErrInvalidInput
	}
	assignedTo, err := parseOptionalID(req.AssignedTo)
	if err != nil {
		return nil, ErrInvalidInput
	}
	dueDate, err := parseOptionalDate(req.DueDate)
	if err != nil {
		return nil, ErrInvalidInput
	}

	row, err := s.repo.CreateTask(ctx, firmID, engagementID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description), assignedTo, dueDate, priority, createdBy)
	if err != nil {
		return nil, err
	}
	resp := toTaskResponse(*row)
	return &resp, nil
}

func (s *Service) UpdateTask(ctx context.Context, firmID, taskID uuid.UUID, req UpdateTaskRequest) (*TaskResponse, error) {
	if !allowedPriorities[req.Priority] || !allowedTaskStatuses[req.Status] {
		return nil, ErrInvalidInput
	}
	assignedTo, err := parseOptionalID(req.AssignedTo)
	if err != nil {
		return nil, ErrInvalidInput
	}
	dueDate, err := parseOptionalDate(req.DueDate)
	if err != nil {
		return nil, ErrInvalidInput
	}

	row, err := s.repo.UpdateTask(ctx, firmID, taskID, assignedTo, dueDate, req.Priority, req.Status)
	if err != nil {
		return nil, err
	}
	resp := toTaskResponse(*row)
	return &resp, nil
}

func toTaskResponse(t TaskRow) TaskResponse {
	var assignedTo *string
	if t.AssignedToID != "" {
		id := t.AssignedToID
		assignedTo = &id
	}
	return TaskResponse{
		ID:           t.ID.String(),
		Title:        t.Title,
		Description:  t.Description,
		Status:       t.Status,
		Priority:     t.Priority,
		AssignedTo:   assignedTo,
		AssignedName: t.AssignedName,
		DueDate:      formatDate(t.DueDate),
		CreatedAt:    t.CreatedAt,
	}
}

func toResponse(row Row) EngagementResponse {
	return EngagementResponse{
		ID:          row.ID.String(),
		Name:        row.Name,
		ClientID:    row.ClientID.String(),
		ClientName:  row.ClientName,
		Status:      row.Status,
		FiscalYear:  row.FiscalYear,
		PeriodStart: formatDate(row.PeriodStart),
		PeriodEnd:   formatDate(row.PeriodEnd),
		PartnerName: row.PartnerName,
		ManagerName: row.ManagerName,
		TeamCount:   row.TeamCount,
		CreatedAt:   row.CreatedAt,
	}
}

func parseOptionalID(raw string) (*uuid.UUID, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func parseOptionalDate(raw string) (*time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

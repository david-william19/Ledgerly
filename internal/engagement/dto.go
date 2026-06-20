package engagement

import "time"

type CreateEngagementRequest struct {
	ClientID    string `json:"client_id" binding:"required,uuid"`
	Name        string `json:"name" binding:"required"`
	PeriodStart string `json:"period_start"` // optional, YYYY-MM-DD
	PeriodEnd   string `json:"period_end"`   // optional, YYYY-MM-DD
	FiscalYear  *int   `json:"fiscal_year"`
	PartnerID   string `json:"partner_id"` // optional uuid
	ManagerID   string `json:"manager_id"` // optional uuid
}

type AssignTeamRequest struct {
	UserID string `json:"user_id" binding:"required,uuid"`
	Role   string `json:"role_in_engagement" binding:"required"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type TeamMember struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role_in_engagement"`
}

type EngagementResponse struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	ClientID    string       `json:"client_id"`
	ClientName  string       `json:"client_name"`
	Status      string       `json:"status"`
	FiscalYear  *int         `json:"fiscal_year"`
	PeriodStart *string      `json:"period_start"`
	PeriodEnd   *string      `json:"period_end"`
	PartnerName string       `json:"partner_name"`
	ManagerName string       `json:"manager_name"`
	TeamCount   int          `json:"team_count"`
	Team        []TeamMember `json:"team,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
}

type ListResponse struct {
	Engagements []EngagementResponse `json:"engagements"`
}

type DocumentResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type TaskResponse struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Status       string    `json:"status"`
	Priority     string    `json:"priority"`
	AssignedTo   *string   `json:"assigned_to"`
	AssignedName string    `json:"assigned_name"`
	DueDate      *string   `json:"due_date"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	AssignedTo  string `json:"assigned_to"` // optional uuid
	DueDate     string `json:"due_date"`    // optional YYYY-MM-DD
	Priority    string `json:"priority"`    // defaults to medium
}

type UpdateTaskRequest struct {
	AssignedTo string `json:"assigned_to"` // optional uuid ("" = unassign)
	DueDate    string `json:"due_date"`    // optional YYYY-MM-DD
	Priority   string `json:"priority" binding:"required"`
	Status     string `json:"status" binding:"required"`
}

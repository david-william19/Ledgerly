package workingpaper

import "time"

type CreateRequest struct {
	EngagementID string `json:"engagement_id" binding:"required,uuid"`
	Reference    string `json:"reference"`
	Title        string `json:"title" binding:"required"`
	Objective    string `json:"objective"`
	Procedure    string `json:"procedure"`
	Finding      string `json:"finding"`
	Conclusion   string `json:"conclusion"`
}

type UpdateRequest struct {
	Reference  string `json:"reference"`
	Title      string `json:"title" binding:"required"`
	Objective  string `json:"objective"`
	Procedure  string `json:"procedure"`
	Finding    string `json:"finding"`
	Conclusion string `json:"conclusion"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type AttachmentResponse struct {
	ID        string    `json:"id"`
	FileName  string    `json:"file_name"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

type WorkingPaperResponse struct {
	ID             string               `json:"id"`
	EngagementID   string               `json:"engagement_id"`
	EngagementName string               `json:"engagement_name"`
	Reference      string               `json:"reference"`
	Title          string               `json:"title"`
	Objective      string               `json:"objective"`
	Procedure      string               `json:"procedure"`
	Finding        string               `json:"finding"`
	Conclusion     string               `json:"conclusion"`
	Status         string               `json:"status"`
	PreparedBy     string               `json:"prepared_by"`
	PreparedAt     *time.Time           `json:"prepared_at"`
	ReviewedBy     string               `json:"reviewed_by"`
	ReviewedAt     *time.Time           `json:"reviewed_at"`
	LockedAt       *time.Time           `json:"locked_at"`
	CreatedAt      time.Time            `json:"created_at"`
	Attachments    []AttachmentResponse `json:"attachments,omitempty"`
}

type ListResponse struct {
	WorkingPapers []WorkingPaperResponse `json:"working_papers"`
}

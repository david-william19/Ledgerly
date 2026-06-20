package document

import "time"

type FileResponse struct {
	ID        string    `json:"id"`
	Version   int       `json:"version"`
	FileName  string    `json:"file_name"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

type ListFilesResponse struct {
	Files []FileResponse `json:"files"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

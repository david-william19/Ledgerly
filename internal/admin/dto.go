package admin

import "time"

type FirmResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	UserCount int       `json:"user_count"`
	CreatedAt time.Time `json:"created_at"`
}

type ListFirmsResponse struct {
	Firms []FirmResponse `json:"firms"`
}

type CreateFirmRequest struct {
	Name string `json:"name" binding:"required"`
}

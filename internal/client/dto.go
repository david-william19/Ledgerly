package client

import "time"

type CreateClientRequest struct {
	Name          string `json:"name" binding:"required"`
	LegalName     string `json:"legal_name"`
	TaxID         string `json:"tax_id"`
	Industry      string `json:"industry"`
	ContactPerson string `json:"contact_person"`
	ContactEmail  string `json:"contact_email" binding:"omitempty,email"`
	ContactPhone  string `json:"contact_phone"`
}

type ClientResponse struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	LegalName     string    `json:"legal_name"`
	TaxID         string    `json:"tax_id"`
	Industry      string    `json:"industry"`
	ContactPerson string    `json:"contact_person"`
	ContactEmail  string    `json:"contact_email"`
	ContactPhone  string    `json:"contact_phone"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type ListResponse struct {
	Clients []ClientResponse `json:"clients"`
}

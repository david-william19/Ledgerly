package workingpaper

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ledgerly-api/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	principal, ok := auth.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	var engagementID *uuid.UUID
	if raw := c.Query("engagement_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid engagement_id"})
			return
		}
		engagementID = &id
	}

	items, err := h.service.List(c.Request.Context(), principal.FirmID, engagementID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, ListResponse{WorkingPapers: items})
}

func (h *Handler) Get(c *gin.Context) {
	principal, id, ok := idParam(c, "id")
	if !ok {
		return
	}
	item, err := h.service.Get(c.Request.Context(), principal.FirmID, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"working_paper": item})
}

func (h *Handler) Create(c *gin.Context) {
	principal, ok := auth.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "invalid request", "errors": err.Error()})
		return
	}
	item, err := h.service.Create(c.Request.Context(), principal.FirmID, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"working_paper": item})
}

func (h *Handler) Update(c *gin.Context) {
	principal, id, ok := idParam(c, "id")
	if !ok {
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "invalid request", "errors": err.Error()})
		return
	}
	item, err := h.service.Update(c.Request.Context(), principal.FirmID, id, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"working_paper": item})
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	principal, id, ok := idParam(c, "id")
	if !ok {
		return
	}
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "invalid request", "errors": err.Error()})
		return
	}
	item, err := h.service.UpdateStatus(c.Request.Context(), principal.FirmID, id, principal.UserID, req.Status)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"working_paper": item})
}

func (h *Handler) Upload(c *gin.Context) {
	principal, id, ok := idParam(c, "id")
	if !ok {
		return
	}
	header, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "a file field is required"})
		return
	}
	f, err := header.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not read upload"})
		return
	}
	defer f.Close()

	att, err := h.service.Upload(
		c.Request.Context(), principal.FirmID, id, principal.UserID,
		header.Filename, header.Header.Get("Content-Type"), header.Size, f,
	)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"attachment": att})
}

func (h *Handler) Download(c *gin.Context) {
	principal, ok := auth.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	attachmentID, err := uuid.Parse(c.Param("attachmentID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid attachment id"})
		return
	}
	name, mime, rc, err := h.service.OpenForDownload(c.Request.Context(), principal.FirmID, attachmentID)
	if err != nil {
		writeError(c, err)
		return
	}
	defer rc.Close()

	if mime == "" {
		mime = "application/octet-stream"
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	c.Header("Content-Type", mime)
	_, _ = io.Copy(c.Writer, rc)
}

func idParam(c *gin.Context, name string) (*auth.Principal, uuid.UUID, bool) {
	principal, ok := auth.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return nil, uuid.Nil, false
	}
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return nil, uuid.Nil, false
	}
	return principal, id, true
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "working paper not found"})
	case errors.Is(err, ErrEngagementNotFound):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "engagement not found in your firm"})
	case errors.Is(err, ErrAttachmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "attachment not found"})
	case errors.Is(err, ErrLocked):
		c.JSON(http.StatusConflict, gin.H{"message": "working paper is locked"})
	case errors.Is(err, ErrInvalidStatus):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "invalid status"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}
}

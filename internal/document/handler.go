package document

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

func (h *Handler) ListFiles(c *gin.Context) {
	principal, requestID, ok := h.context(c, "requestID")
	if !ok {
		return
	}
	files, err := h.service.ListFiles(c.Request.Context(), principal.FirmID, requestID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, ListFilesResponse{Files: files})
}

func (h *Handler) Upload(c *gin.Context) {
	principal, requestID, ok := h.context(c, "requestID")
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

	file, err := h.service.Upload(
		c.Request.Context(), principal.FirmID, requestID, principal.UserID,
		header.Filename, header.Header.Get("Content-Type"), header.Size, f,
	)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"file": file})
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	principal, requestID, ok := h.context(c, "requestID")
	if !ok {
		return
	}
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "invalid request", "errors": err.Error()})
		return
	}
	if err := h.service.UpdateStatus(c.Request.Context(), principal.FirmID, requestID, req.Status); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": req.Status})
}

func (h *Handler) Download(c *gin.Context) {
	principal, ok := auth.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	fileID, err := uuid.Parse(c.Param("fileID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid file id"})
		return
	}

	name, mime, rc, err := h.service.OpenForDownload(c.Request.Context(), principal.FirmID, fileID)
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

// context resolves the principal and a UUID path param, writing the right error
// response and returning ok=false on failure.
func (h *Handler) context(c *gin.Context, param string) (*auth.Principal, uuid.UUID, bool) {
	principal, ok := auth.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return nil, uuid.Nil, false
	}
	id, err := uuid.Parse(c.Param(param))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return nil, uuid.Nil, false
	}
	return principal, id, true
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrRequestNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "document request not found"})
	case errors.Is(err, ErrFileNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "file not found"})
	case errors.Is(err, ErrInvalidStatus):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "invalid status"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}
}

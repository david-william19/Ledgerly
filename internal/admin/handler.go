package admin

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ledgerly-api/internal/user"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListFirms(c *gin.Context) {
	firms, err := h.service.ListFirms(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, ListFirmsResponse{Firms: firms})
}

func (h *Handler) CreateFirm(c *gin.Context) {
	var req CreateFirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "invalid request",
			"errors":  err.Error(),
		})
		return
	}

	firm, err := h.service.CreateFirm(c.Request.Context(), req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"firm": firm})
}

func (h *Handler) ListUsers(c *gin.Context) {
	firmID, err := uuid.Parse(c.Param("firmID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid firm id"})
		return
	}

	users, err := h.service.ListFirmUsers(c.Request.Context(), firmID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *Handler) CreateUser(c *gin.Context) {
	firmID, err := uuid.Parse(c.Param("firmID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid firm id"})
		return
	}

	var req user.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "invalid request",
			"errors":  err.Error(),
		})
		return
	}

	created, err := h.service.CreateFirmUser(c.Request.Context(), firmID, req)
	if err != nil {
		switch {
		case errors.Is(err, user.ErrEmailTaken):
			c.JSON(http.StatusConflict, gin.H{"message": "email already registered"})
		case errors.Is(err, user.ErrRoleNotFound):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "invalid role"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": created})
}

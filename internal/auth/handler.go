package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "invalid request",
			"errors":  err.Error(),
		})

		return
	}

	result, err := h.service.Login(c.Request.Context(), req)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid email or password",
			})
		case errors.Is(err, ErrUserInactive):
			c.JSON(http.StatusForbidden, gin.H{
				"message": "user is inactive",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
			})
		}

		return
	}

	c.SetCookie(
		"__host-session",
		result.SessionToken,
		int(time.Until(result.ExpiresAt).Seconds()),
		"/",
		"",
		true,
		true,
	)

	c.JSON(http.StatusOK, LoginResponse{
		User: result.User,
	})
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "invalid request",
			"errors":  err.Error(),
		})

		return
	}

	user, err := h.service.Register(c.Request.Context(), req)

	if err != nil {
		switch {
		case errors.Is(err, ErrEmailTaken):
			c.JSON(http.StatusConflict, gin.H{
				"message": "email already registered",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
			})
		}

		return
	}

	c.JSON(http.StatusCreated, RegisterResponse{
		User: *user,
	})
}

// Me returns the currently authenticated user (resolved by RequireAuth).
func (h *Handler) Me(c *gin.Context) {
	principal, ok := CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		User: UserResponse{
			ID:     principal.UserID.String(),
			FirmID: principal.FirmID.String(),
			Email:  principal.Email,
			Name:   principal.Name,
			Roles:  principal.Roles,
		},
	})
}

package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, handler *Handler) {
	rg.POST("/login", handler.Login)

	rg.POST("/register", handler.Register)
}

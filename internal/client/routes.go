package client

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, handler *Handler) {
	rg.GET("", handler.List)
	rg.POST("", handler.Create)
}

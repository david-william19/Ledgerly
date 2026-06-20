package admin

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, handler *Handler) {
	rg.GET("/firms", handler.ListFirms)
	rg.POST("/firms", handler.CreateFirm)
	rg.GET("/firms/:firmID/users", handler.ListUsers)
	rg.POST("/firms/:firmID/users", handler.CreateUser)
}

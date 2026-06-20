package workingpaper

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, handler *Handler) {
	wp := rg.Group("/working-papers")
	wp.GET("", handler.List)
	wp.POST("", handler.Create)
	wp.GET("/:id", handler.Get)
	wp.PATCH("/:id", handler.Update)
	wp.PATCH("/:id/status", handler.UpdateStatus)
	wp.POST("/:id/attachments", handler.Upload)
	wp.GET("/:id/attachments/:attachmentID/download", handler.Download)
}

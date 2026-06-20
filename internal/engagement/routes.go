package engagement

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, handler *Handler) {
	rg.GET("", handler.List)
	rg.POST("", handler.Create)
	rg.GET("/:id", handler.Get)
	rg.GET("/:id/documents", handler.Documents)
	rg.GET("/:id/tasks", handler.Tasks)
	rg.POST("/:id/tasks", handler.CreateTask)
	rg.PATCH("/:id/tasks/:taskID", handler.UpdateTask)
	rg.POST("/:id/team", handler.AssignTeam)
	rg.PATCH("/:id/status", handler.UpdateStatus)
}

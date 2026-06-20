package document

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts /documents (request-scoped) and /files (download) under
// the given (already auth-protected) group.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler) {
	docs := rg.Group("/documents")
	docs.GET("/:requestID/files", handler.ListFiles)
	docs.POST("/:requestID/files", handler.Upload)
	docs.PATCH("/:requestID/status", handler.UpdateStatus)

	files := rg.Group("/files")
	files.GET("/:fileID/download", handler.Download)
}

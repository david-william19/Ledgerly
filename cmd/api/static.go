package main

import (
	"io/fs"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"ledgerly-api/web"
)

// registerFrontend serves the embedded React SPA from the Go binary.
//
// API routes (/api/...) are registered as real routes and always take
// precedence. Anything else falls through to here: existing build assets are
// served directly, and unknown paths return index.html so client-side routes
// (e.g. /dashboard) work on refresh and deep-links.
func registerFrontend(router *gin.Engine) {
	dist, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		log.Fatalf("frontend: cannot open embedded dist: %v", err)
	}

	fileServer := http.FileServer(http.FS(dist))

	router.NoRoute(func(c *gin.Context) {
		// Never serve the SPA for unmatched API paths — keep those JSON.
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
			return
		}

		reqPath := strings.TrimPrefix(c.Request.URL.Path, "/")
		if reqPath == "" {
			reqPath = "index.html"
		}

		// If the requested file doesn't exist, fall back to index.html.
		if _, statErr := fs.Stat(dist, reqPath); statErr != nil {
			c.Request.URL.Path = "/"
		}

		fileServer.ServeHTTP(c.Writer, c.Request)
	})
}

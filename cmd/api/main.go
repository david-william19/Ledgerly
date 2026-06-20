package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"ledgerly-api/internal/admin"
	"ledgerly-api/internal/auth"
	"ledgerly-api/internal/client"
	"ledgerly-api/internal/document"
	"ledgerly-api/internal/engagement"
	"ledgerly-api/internal/platform/storage"
	"ledgerly-api/internal/user"
	"ledgerly-api/internal/workingpaper"
)

func main() {
	ctx := context.Background()
	err := godotenv.Load()

	if err != nil {
		errors.New("environment not found")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authService)

	// Bootstrap the platform superadmin from env (idempotent, no-op if present).
	if email := os.Getenv("SUPERADMIN_EMAIL"); email != "" {
		password := os.Getenv("SUPERADMIN_PASSWORD")
		if password == "" {
			log.Fatal("SUPERADMIN_PASSWORD is required when SUPERADMIN_EMAIL is set")
		}
		if err := authService.EnsureSuperAdmin(ctx, email, password, "Super Admin"); err != nil {
			log.Fatalf("failed to bootstrap superadmin: %v", err)
		}
	}

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	adminRepo := admin.NewRepository(db)
	adminService := admin.NewService(adminRepo, userService)
	adminHandler := admin.NewHandler(adminService)

	clientRepo := client.NewRepository(db)
	clientService := client.NewService(clientRepo)
	clientHandler := client.NewHandler(clientService)

	engagementRepo := engagement.NewRepository(db)
	engagementService := engagement.NewService(engagementRepo)
	engagementHandler := engagement.NewHandler(engagementService)

	storagePath := os.Getenv("STORAGE_LOCAL_PATH")
	if storagePath == "" {
		storagePath = "./storage"
	}
	fileStore, err := storage.NewDisk(storagePath)
	if err != nil {
		log.Fatalf("failed to init file storage: %v", err)
	}
	documentRepo := document.NewRepository(db)
	documentService := document.NewService(documentRepo, fileStore)
	documentHandler := document.NewHandler(documentService)

	wpRepo := workingpaper.NewRepository(db)
	wpService := workingpaper.NewService(wpRepo, fileStore)
	wpHandler := workingpaper.NewHandler(wpService)

	router := gin.Default()

	api := router.Group("/api")

	// Public auth endpoints.
	auth.RegisterRoutes(api.Group("/auth"), authHandler)

	// Authenticated endpoints (require a valid session).
	protected := api.Group("")
	protected.Use(auth.RequireAuth(authService))
	protected.GET("/auth/me", authHandler.Me)
	user.RegisterRoutes(protected.Group("/users"), userHandler)
	client.RegisterRoutes(protected.Group("/clients"), clientHandler)
	engagement.RegisterRoutes(protected.Group("/engagements"), engagementHandler)
	document.RegisterRoutes(protected, documentHandler)
	workingpaper.RegisterRoutes(protected, wpHandler)

	// Platform-admin endpoints (SuperAdmin only).
	adminGroup := protected.Group("/admin")
	adminGroup.Use(auth.RequireSuperAdmin())
	admin.RegisterRoutes(adminGroup, adminHandler)

	// Serve the embedded React SPA for everything that isn't an API route.
	registerFrontend(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

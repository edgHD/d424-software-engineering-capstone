package main

import (
	"log"
	"os"
	"strings"

	"neolibreread/database"
	"neolibreread/handlers"
	"neolibreread/middleware"
	"neolibreread/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Environment configuration
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using default environment variables")
	}

	// Database initialization
	if err := database.Connect(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	if err := database.CreateTables(); err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	if err := database.CreateAdminUser(); err != nil {
		log.Fatal("Failed to create admin user:", err)
	}

	// Service layer setup with dependency injection
	userService := services.NewUserService(database.DB)
	resourceService := services.NewResourceService(database.DB)
	reportService := services.NewReportService(database.DB, resourceService)

	// Handler layer initialization
	authHandler := handlers.NewAuthHandler(userService)
	userHandler := handlers.NewUserHandler(userService)
	resourceHandler := handlers.NewResourceHandler(resourceService, userService, reportService)
	adminHandler := handlers.NewAdminHandler(userService, resourceService)

	// Router setup
	router := gin.New()

	// Global middleware stack
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.ValidationMiddleware())
	router.Use(gin.Recovery())

	// API route groups
	api := router.Group("/api")

	// Public endpoints - no authentication required
	{
		// User authentication
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)

		// Public resource access
		api.GET("/resources", resourceHandler.GetResources)
		api.GET("/resources/:id", resourceHandler.GetResource)
		api.GET("/resources/user/:username", resourceHandler.GetUserResources)
	}

	// Protected endpoints - authentication required
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		// User profile operations
		protected.GET("/users/me", userHandler.GetProfile)
		protected.PUT("/users/me/password", userHandler.ChangePassword)
		protected.DELETE("/users/me", userHandler.DeleteAccount)

		// Resource management
		protected.POST("/resources", resourceHandler.CreateResource)
		protected.PUT("/resources/:id", resourceHandler.UpdateResource)
		protected.DELETE("/resources/:id", resourceHandler.DeleteResource)

		// Report generation and management
		protected.POST("/reports", resourceHandler.GenerateReport)
		protected.GET("/reports", resourceHandler.GetReports)
		protected.GET("/reports/:id/download", resourceHandler.DownloadReport)
		protected.DELETE("/reports/:id", resourceHandler.DeleteReport)
	}

	// Admin endpoints - admin role required
	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	admin.Use(middleware.AdminMiddleware())
	{
		// User administration
		admin.GET("/users", adminHandler.GetAllUsers)
		admin.PUT("/users/:id", adminHandler.UpdateUser)
		admin.PUT("/users/:id/role", adminHandler.UpdateUserRole)
		admin.POST("/users/:id/reset-password", adminHandler.ResetUserPassword)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)
		admin.GET("/users/:username/resources", adminHandler.GetUserResources)
	}

	// System health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "neolibreread-api",
		})
	})

	// Static file serving for frontend assets
	router.Static("/_nuxt", "../.output/public/_nuxt")
	router.StaticFile("/favicon.ico", "../.output/public/favicon.ico")
	router.StaticFile("/robots.txt", "../.output/public/robots.txt")

	// Serve frontend application for all non-API routes
	router.NoRoute(func(c *gin.Context) {
		// Don't serve frontend for API routes
		if strings.HasPrefix(c.Request.URL.Path, "/api/") || strings.HasPrefix(c.Request.URL.Path, "/health") {
			c.JSON(404, gin.H{"error": "Not found"})
			return
		}
		// Serve the main frontend index.html for all other routes (SPA routing)
		c.File("../.output/public/index.html")
	})

	// Server startup
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Frontend available at: http://localhost:%s", port)
	log.Printf("API available at: http://localhost:%s/api", port)
	if err := router.Run("0.0.0.0:" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

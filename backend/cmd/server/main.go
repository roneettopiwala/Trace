package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/trace/backend/internal/handlers"
	"github.com/trace/backend/internal/services"
	"github.com/trace/backend/internal/database"
	"github.com/trace/backend/internal/models"
	repository "github.com/trace/backend/internal/repo"
	"github.com/gin-contrib/cors"

)

func main() {
	// Get port from environment or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := database.Connect()
	if err != nil{
		log.Fatalf("Failed to connect to DB: %v", err)	}
	
	db.AutoMigrate(&models.SearchCache{})

	// Initialize dependencies
	cacheRepo := repository.NewCacheRepository(db)
	searchManager := services.NewSearchManager(cacheRepo)
	searchHandler := handlers.NewSearchHandler(searchManager)

	// Setup Gin router
	router := gin.Default()


	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST"},
		AllowHeaders:     []string{"Content-Type"},
	}))

	// API routes
	api := router.Group("/api")
	{
		api.POST("/search", searchHandler.HandleSearch)
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Start server
	log.Printf("🚀 Trace backend starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}


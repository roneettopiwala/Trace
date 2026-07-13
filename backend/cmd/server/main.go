package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/trace/backend/internal/config"
	"github.com/trace/backend/internal/database"
	"github.com/trace/backend/internal/handlers"
	"github.com/trace/backend/internal/models"
	"github.com/trace/backend/internal/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	db.AutoMigrate(&models.SearchCache{})

	// Services
	resumeParser := services.NewResumeParser(cfg.ClaudeAPIKey)
	exaClient := services.NewExaClient(cfg.ExaAPIKey)
	emailGenerator := services.NewEmailGenerator(cfg.ClaudeAPIKey)

	// Handlers
	analyzeHandler := handlers.NewAnalyzeHandler(resumeParser, exaClient)
	emailHandler := handlers.NewEmailHandler(emailGenerator)

	// Router
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST"},
		AllowHeaders: []string{"Content-Type"},
	}))

	api := router.Group("/api")
	{
		api.POST("/analyze", analyzeHandler.HandleAnalyze)
		api.POST("/emails/generate", emailHandler.HandleGenerateEmails)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Printf("🚀 Trace backend starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

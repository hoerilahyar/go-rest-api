package main

import (
	"log"
	"os"

	"go-rest-api/internal/config"
	"go-rest-api/internal/routes"
	"go-rest-api/pkg/database"
)

func main() {
	// Load config
	cfg := config.LoadConfig()

	// Initialize database
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Setup router
	router := routes.SetupRouter(db, cfg.JWTSecret)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

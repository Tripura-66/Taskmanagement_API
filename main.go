package main

import (
	"log"

	"task-management-api/config"
	"task-management-api/database"
	_ "task-management-api/docs"
	"task-management-api/handlers"
	"task-management-api/routes"
)

// @title           Task Management API
// @version         1.0
// @description     A REST API backend for managing tasks built with Go (Gin), PostgreSQL (pgx), and Swagger documentation.
// @host            localhost:8080
// @BasePath        /api
// @schemes         http
func main() {
	// 1. Load configuration from .env or environment variables.
	cfg := config.Load()

	// 2. Connect to PostgreSQL using pgx connection pool.
	dbPool, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("FATAL: %v", err)
	}
	defer dbPool.Close()

	// 3. Ensure the 'tasks' table exists.
	if err := database.InitSchema(dbPool); err != nil {
		log.Fatalf("FATAL: %v", err)
	}

	// 4. Initialize handlers and Gin router.
	taskHandler := handlers.NewTaskHandler(dbPool)
	router := routes.SetupRouter(taskHandler)

	// 5. Start the HTTP server.
	address := ":" + cfg.Port
	log.Printf("INFO: Server starting on http://localhost%s", address)
	log.Printf("INFO: Swagger UI available at http://localhost%s/swagger/index.html", address)

	if err := router.Run(address); err != nil {
		log.Fatalf("FATAL: Server failed to start: %v", err)
	}
}

package main

import (
	"email-queue/api"
	"email-queue/config"
	"email-queue/db"
	"email-queue/queue"
	"email-queue/worker"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.Println("Starting Email Queue Service...")

	// Load configuration
	cfg := config.Load()
	
	// Validate SMTP configuration
	if cfg.SMTPUsername == "" || cfg.SMTPPassword == "" {
		log.Println("Warning: SMTP credentials not configured. Email sending will fail.")
		log.Println("Please set SMTP_USERNAME and SMTP_PASSWORD environment variables.")
	}

	// Initialize database
	database, err := db.NewDatabase(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize queue
	emailQueue := queue.NewInMemoryQueue(cfg.QueueSize)

	// Initialize worker pool
	workerPool := worker.NewWorkerPool(emailQueue, database, cfg)
	workerPool.Start()

	// Setup API routes
	router := api.SetupRoutes(database, emailQueue)

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := router.Run(":" + cfg.Port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	workerPool.Stop()
	log.Println("Server stopped")
}

package api

import (
	"email-queue/db"
	"email-queue/queue"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(db *db.Database, queue queue.Queue) *gin.Engine {
	r := gin.Default()
	
	handler := NewHandler(db, queue)
	
	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})
	
	// API routes
	api := r.Group("/api/v1")
	{
		api.POST("/send-email", handler.SubmitEmailJob)
		api.GET("/status/:job_id", handler.GetJobStatus)
		api.GET("/jobs", handler.ListJobs)
		api.GET("/health", handler.HealthCheck)
	}
	
	// Root health check
	r.GET("/health", handler.HealthCheck)
	
	// Welcome message
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Email Queue Service",
			"version": "1.0.0",
			"endpoints": map[string]string{
				"send_email":  "POST /api/v1/send-email",
				"job_status":  "GET /api/v1/status/{job_id}",
				"list_jobs":   "GET /api/v1/jobs?status={status}&limit={limit}",
				"health":      "GET /health",
			},
		})
	})
	
	return r
}

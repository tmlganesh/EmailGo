package api

import (
	"email-queue/db"
	"email-queue/models"
	"email-queue/queue"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	db    *db.Database
	queue queue.Queue
}

func NewHandler(db *db.Database, queue queue.Queue) *Handler {
	return &Handler{
		db:    db,
		queue: queue,
	}
}

// SubmitEmailJob handles POST /send-email
func (h *Handler) SubmitEmailJob(c *gin.Context) {
	var req models.CreateEmailJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Validate required fields
	if len(req.To) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "At least one recipient is required",
		})
		return
	}

	// Create job
	job := &models.EmailJob{
		ID:      uuid.New().String(),
		Subject: req.Subject,
		Body:    req.Body,
		HTML:    req.HTML,
		Status:  models.StatusPending,
		SendAt:  time.Now(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		MaxRetries: 3,
	}

	// Handle send_at timestamp
	if req.SendAt != nil {
		job.SendAt = *req.SendAt
		if job.SendAt.After(time.Now()) {
			job.Status = models.StatusScheduled
		}
	}

	// Marshal JSON fields
	toJSON, err := json.Marshal(req.To)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process recipients",
		})
		return
	}
	job.To = string(toJSON)

	if len(req.Attachments) > 0 {
		attachmentsJSON, err := json.Marshal(req.Attachments)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to process attachments",
			})
			return
		}
		job.Attachments = string(attachmentsJSON)
	}

	// Save to database
	err = h.db.CreateJob(job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create job",
			"details": err.Error(),
		})
		return
	}

	// If not scheduled, add to queue immediately
	if job.Status == models.StatusPending {
		err = h.queue.Enqueue(job)
		if err != nil {
			// Update status to queued for later processing
			h.db.UpdateJobStatus(job.ID, models.StatusQueued)
		}
	}

	response := models.CreateEmailJobResponse{
		JobID:  job.ID,
		Status: job.Status,
	}

	c.JSON(http.StatusCreated, response)
}

// GetJobStatus handles GET /status/{job_id}
func (h *Handler) GetJobStatus(c *gin.Context) {
	jobID := c.Param("job_id")
	if jobID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Job ID is required",
		})
		return
	}

	job, err := h.db.GetJobByID(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Job not found",
		})
		return
	}

	response := models.JobStatusResponse{
		JobID:       job.ID,
		Status:      job.Status,
		Retries:     job.Retries,
		CreatedAt:   job.CreatedAt,
		CompletedAt: job.CompletedAt,
		ErrorMsg:    job.ErrorMsg,
	}

	c.JSON(http.StatusOK, response)
}

// ListJobs handles GET /jobs
func (h *Handler) ListJobs(c *gin.Context) {
	status := c.Query("status")
	limitStr := c.DefaultQuery("limit", "50")
	
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	jobs, err := h.db.GetJobsByStatus(status, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve jobs",
			"details": err.Error(),
		})
		return
	}

	var response []models.ListJobsResponse
	for _, job := range jobs {
		// Parse the first recipient for display
		var recipients []string
		json.Unmarshal([]byte(job.To), &recipients)
		toDisplay := job.To
		if len(recipients) > 0 {
			toDisplay = recipients[0]
			if len(recipients) > 1 {
				toDisplay += " (+" + strconv.Itoa(len(recipients)-1) + " more)"
			}
		}

		response = append(response, models.ListJobsResponse{
			JobID:   job.ID,
			Status:  job.Status,
			To:      toDisplay,
			Subject: job.Subject,
			SendAt:  job.SendAt,
		})
	}

	c.JSON(http.StatusOK, response)
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"timestamp": time.Now(),
		"queue_size": h.queue.Size(),
	})
}

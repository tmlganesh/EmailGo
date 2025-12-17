package models

import (
	"time"
)

// EmailJob represents an email job in the system
type EmailJob struct {
	ID          string     `json:"id" gorm:"primaryKey"`
	To          string     `json:"to" gorm:"type:text"` // JSON array of recipients
	Subject     string     `json:"subject"`
	Body        string     `json:"body" gorm:"type:text"`
	HTML        string     `json:"html,omitempty" gorm:"type:text"`
	Attachments string     `json:"attachments,omitempty" gorm:"type:text"` // JSON array of attachment paths
	Status      string     `json:"status" gorm:"default:pending"`
	Retries     int        `json:"retries" gorm:"default:0"`
	MaxRetries  int        `json:"max_retries" gorm:"default:3"`
	SendAt      time.Time  `json:"send_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	ErrorMsg    string     `json:"error_msg,omitempty" gorm:"type:text"`
}

// EmailJobStatus constants
const (
	StatusPending    = "pending"
	StatusQueued     = "queued"
	StatusInProgress = "in-progress"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
	StatusScheduled  = "scheduled"
)

// CreateEmailJobRequest represents the request to create an email job
type CreateEmailJobRequest struct {
	To          []string   `json:"to" binding:"required"`
	Subject     string     `json:"subject" binding:"required"`
	Body        string     `json:"body" binding:"required"`
	HTML        string     `json:"html,omitempty"`
	Attachments []string   `json:"attachments,omitempty"`
	SendAt      *time.Time `json:"send_at,omitempty"`
}

// CreateEmailJobResponse represents the response after creating an email job
type CreateEmailJobResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

// JobStatusResponse represents the response for job status queries
type JobStatusResponse struct {
	JobID       string     `json:"job_id"`
	Status      string     `json:"status"`
	Retries     int        `json:"retries"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	ErrorMsg    string     `json:"error_msg,omitempty"`
}

// ListJobsResponse represents a job in the list response
type ListJobsResponse struct {
	JobID   string    `json:"job_id"`
	Status  string    `json:"status"`
	To      string    `json:"to"`
	Subject string    `json:"subject"`
	SendAt  time.Time `json:"send_at"`
}

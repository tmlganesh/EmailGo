package worker

import (
	"email-queue/config"
	"email-queue/db"
	"email-queue/models"
	"email-queue/queue"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"gopkg.in/gomail.v2"
)

type Worker struct {
	id     int
	queue  queue.Queue
	db     *db.Database
	config *config.Config
	stopCh chan bool
	doneCh chan bool
}

type WorkerPool struct {
	workers []*Worker
	queue   queue.Queue
	db      *db.Database
	config  *config.Config
}

func NewWorkerPool(queue queue.Queue, db *db.Database, config *config.Config) *WorkerPool {
	return &WorkerPool{
		queue:  queue,
		db:     db,
		config: config,
	}
}

func (wp *WorkerPool) Start() {
	wp.workers = make([]*Worker, wp.config.WorkerCount)

	for i := 0; i < wp.config.WorkerCount; i++ {
		worker := &Worker{
			id:     i,
			queue:  wp.queue,
			db:     wp.db,
			config: wp.config,
			stopCh: make(chan bool),
			doneCh: make(chan bool),
		}
		wp.workers[i] = worker
		go worker.start()
	}

	log.Printf("Started %d workers", wp.config.WorkerCount)

	// Start scheduler for handling scheduled jobs
	go wp.startScheduler()
}

func (wp *WorkerPool) Stop() {
	for _, worker := range wp.workers {
		worker.stop()
	}
}

func (w *Worker) start() {
	log.Printf("Worker %d started", w.id)

	for {
		select {
		case <-w.stopCh:
			w.doneCh <- true
			return
		default:
			job, err := w.queue.Dequeue()
			if err != nil {
				time.Sleep(1 * time.Second)
				continue
			}

			w.processJob(job)
		}
	}
}

func (w *Worker) stop() {
	w.stopCh <- true
	<-w.doneCh
	log.Printf("Worker %d stopped", w.id)
}

func (w *Worker) processJob(job *models.EmailJob) {
	log.Printf("Worker %d processing job %s", w.id, job.ID)

	// Mark job as in-progress
	err := w.db.UpdateJobStatus(job.ID, models.StatusInProgress)
	if err != nil {
		log.Printf("Failed to update job status to in-progress: %v", err)
		return
	}

	// Send the email
	err = w.sendEmail(job)
	if err != nil {
		log.Printf("Failed to send email for job %s: %v", job.ID, err)
		w.handleJobFailure(job, err)
		return
	}

	// Mark job as completed
	err = w.db.UpdateJobStatus(job.ID, models.StatusCompleted)
	if err != nil {
		log.Printf("Failed to update job status to completed: %v", err)
	} else {
		log.Printf("Job %s completed successfully", job.ID)
	}
}

func (w *Worker) sendEmail(job *models.EmailJob) error {
	// Parse recipients
	var recipients []string
	err := json.Unmarshal([]byte(job.To), &recipients)
	if err != nil {
		return fmt.Errorf("failed to parse recipients: %v", err)
	}

	// Create message
	m := gomail.NewMessage()
	m.SetHeader("From", w.config.SMTPFrom)
	m.SetHeader("To", recipients...)
	m.SetHeader("Subject", job.Subject)

	if job.HTML != "" {
		m.SetBody("text/html", job.HTML)
		if job.Body != "" {
			m.AddAlternative("text/plain", job.Body)
		}
	} else {
		m.SetBody("text/plain", job.Body)
	}

	// Handle attachments if any
	if job.Attachments != "" {
		var attachments []string
		err := json.Unmarshal([]byte(job.Attachments), &attachments)
		if err == nil {
			for _, attachment := range attachments {
				m.Attach(attachment)
			}
		}
	}

	// Create dialer and send
	d := gomail.NewDialer(w.config.SMTPHost, w.config.SMTPPort, w.config.SMTPUsername, w.config.SMTPPassword)

	return d.DialAndSend(m)
}

func (w *Worker) handleJobFailure(job *models.EmailJob, err error) {
	// Increment retry count
	dbErr := w.db.IncrementRetries(job.ID)
	if dbErr != nil {
		log.Printf("Failed to increment retries for job %s: %v", job.ID, dbErr)
		return
	}

	// Get updated job
	updatedJob, dbErr := w.db.GetJobByID(job.ID)
	if dbErr != nil {
		log.Printf("Failed to get updated job %s: %v", job.ID, dbErr)
		return
	}

	if updatedJob.Retries >= updatedJob.MaxRetries {
		// Max retries reached, mark as failed
		w.db.UpdateJobStatus(job.ID, models.StatusFailed, err.Error())
		log.Printf("Job %s failed permanently after %d retries", job.ID, updatedJob.Retries)
	} else {
		// Schedule for retry with exponential backoff
		retryDelay := time.Duration(math.Pow(2, float64(updatedJob.Retries))) * time.Duration(w.config.RetryDelay) * time.Second
		log.Printf("Job %s will be retried in %v (attempt %d/%d)", job.ID, retryDelay, updatedJob.Retries+1, updatedJob.MaxRetries)

		// For now, just mark as pending and let the scheduler pick it up
		// In a production system, you might want to implement a more sophisticated retry queue
		w.db.UpdateJobStatus(job.ID, models.StatusPending, err.Error())

		go func() {
			time.Sleep(retryDelay)
			w.queue.Enqueue(updatedJob)
		}()
	}
}

// Scheduler to handle scheduled jobs and move them to the queue
func (wp *WorkerPool) startScheduler() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			wp.processScheduledJobs()
		}
	}
}

func (wp *WorkerPool) processScheduledJobs() {
	jobs, err := wp.db.GetScheduledJobs()
	if err != nil {
		log.Printf("Failed to get scheduled jobs: %v", err)
		return
	}

	for _, job := range jobs {
		// Move to queue
		err := wp.queue.Enqueue(&job)
		if err != nil {
			log.Printf("Failed to enqueue scheduled job %s: %v", job.ID, err)
			continue
		}

		// Update status to queued
		err = wp.db.UpdateJobStatus(job.ID, models.StatusQueued)
		if err != nil {
			log.Printf("Failed to update scheduled job status: %v", err)
		}
	}
}

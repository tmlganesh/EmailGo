package db

import (
	"email-queue/models"
	"errors"
	"log"
	"sync"
	"time"
)

type MemoryDatabase struct {
	jobs map[string]*models.EmailJob
	mu   sync.RWMutex
}

type Database struct {
	*MemoryDatabase
}

func NewDatabase(databaseURL string) (*Database, error) {
	log.Println("Using in-memory database (SQLite requires CGO)")

	memDB := &MemoryDatabase{
		jobs: make(map[string]*models.EmailJob),
	}

	log.Println("Database connected and ready")
	return &Database{memDB}, nil
}

func (d *Database) CreateJob(job *models.EmailJob) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()
	d.jobs[job.ID] = job
	return nil
}

func (d *Database) GetJobByID(id string) (*models.EmailJob, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	job, exists := d.jobs[id]
	if !exists {
		return nil, errors.New("job not found")
	}
	return job, nil
}

func (d *Database) UpdateJobStatus(id, status string, errorMsg ...string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	job, exists := d.jobs[id]
	if !exists {
		return errors.New("job not found")
	}

	job.Status = status
	job.UpdatedAt = time.Now()

	if len(errorMsg) > 0 && errorMsg[0] != "" {
		job.ErrorMsg = errorMsg[0]
	}

	if status == models.StatusCompleted {
		now := time.Now()
		job.CompletedAt = &now
	}

	return nil
}

func (d *Database) IncrementRetries(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	job, exists := d.jobs[id]
	if !exists {
		return errors.New("job not found")
	}

	job.Retries++
	job.UpdatedAt = time.Now()
	return nil
}

func (d *Database) GetPendingJobs(limit int) ([]models.EmailJob, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var jobs []models.EmailJob
	count := 0

	for _, job := range d.jobs {
		if (job.Status == models.StatusPending || job.Status == models.StatusQueued) &&
			job.SendAt.Before(time.Now().Add(time.Second)) {
			jobs = append(jobs, *job)
			count++
			if count >= limit {
				break
			}
		}
	}

	return jobs, nil
}

func (d *Database) GetScheduledJobs() ([]models.EmailJob, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var jobs []models.EmailJob

	for _, job := range d.jobs {
		if job.Status == models.StatusScheduled && job.SendAt.Before(time.Now().Add(time.Second)) {
			jobs = append(jobs, *job)
		}
	}

	return jobs, nil
}

func (d *Database) GetJobsByStatus(status string, limit int) ([]models.EmailJob, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var jobs []models.EmailJob
	count := 0

	for _, job := range d.jobs {
		if status == "" || job.Status == status {
			jobs = append(jobs, *job)
			count++
			if count >= limit {
				break
			}
		}
	}

	return jobs, nil
}

func (d *Database) GetFailedJobsForRetry() ([]models.EmailJob, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var jobs []models.EmailJob

	for _, job := range d.jobs {
		if job.Status == models.StatusFailed && job.Retries < job.MaxRetries {
			jobs = append(jobs, *job)
		}
	}

	return jobs, nil
}

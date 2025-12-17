package queue

import (
	"email-queue/models"
	"sync"
)

// Queue interface for different queue implementations
type Queue interface {
	Enqueue(job *models.EmailJob) error
	Dequeue() (*models.EmailJob, error)
	Size() int
}

// InMemoryQueue implements Queue interface using Go channels
type InMemoryQueue struct {
	jobs chan *models.EmailJob
	mu   sync.RWMutex
}

// NewInMemoryQueue creates a new in-memory queue
func NewInMemoryQueue(size int) *InMemoryQueue {
	return &InMemoryQueue{
		jobs: make(chan *models.EmailJob, size),
	}
}

// Enqueue adds a job to the queue
func (q *InMemoryQueue) Enqueue(job *models.EmailJob) error {
	select {
	case q.jobs <- job:
		return nil
	default:
		return ErrQueueFull
	}
}

// Dequeue removes and returns a job from the queue
func (q *InMemoryQueue) Dequeue() (*models.EmailJob, error) {
	select {
	case job := <-q.jobs:
		return job, nil
	default:
		return nil, ErrQueueEmpty
	}
}

// Size returns the current size of the queue
func (q *InMemoryQueue) Size() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.jobs)
}

// Custom errors
var (
	ErrQueueFull  = NewQueueError("queue is full")
	ErrQueueEmpty = NewQueueError("queue is empty")
)

type QueueError struct {
	message string
}

func NewQueueError(message string) *QueueError {
	return &QueueError{message: message}
}

func (e *QueueError) Error() string {
	return e.message
}

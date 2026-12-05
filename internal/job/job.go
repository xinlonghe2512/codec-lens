package job

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

var (
	ErrQueueFull      = errors.New("job queue is full")
	ErrServiceStopped = errors.New("job service is stopped")
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
)

type Job struct {
	Type        string
	Payload     []byte
	Status      Status
	Attempts    int
	MaxAttempts int
	RunAt       time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type JobHandler func(context.Context, Job) error

type JobService struct {
	logger *logger.Logger

	queue   chan Job
	handler map[string]JobHandler

	workers int

	ctx    context.Context
	cancel context.CancelFunc

	wg      sync.WaitGroup
	mu      sync.RWMutex
	started bool
	stopped bool
}

func NewJobService(
	logger *logger.Logger,
	workers int,
	queueSize int,
) *JobService {
	ctx, cancel := context.WithCancel(context.Background())

	return &JobService{
		logger:  logger,
		queue:   make(chan Job, queueSize),
		handler: make(map[string]JobHandler),
		workers: workers,
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (jobService *JobService) Register(
	taskType string,
	handler JobHandler,
) {
	jobService.mu.Lock()
	defer jobService.mu.Unlock()

	if jobService.started || jobService.stopped {
		jobService.logger.Warn(
			"cannot register handler after service has started",
			"task", taskType,
		)
		return
	}

	jobService.handler[taskType] = handler
}

func (jobService *JobService) Enqueue(job Job) error {
	jobService.mu.RLock()
	defer jobService.mu.RUnlock()

	if !jobService.started || jobService.stopped {
		return ErrServiceStopped
	}

	select {
	case jobService.queue <- job:
		return nil
	default:
		return ErrQueueFull
	}
}

func (jobService *JobService) Start() {
	jobService.mu.Lock()

	if jobService.started || jobService.stopped {
		jobService.mu.Unlock()
		return
	}

	jobService.started = true
	jobService.mu.Unlock()

	jobService.logger.Info(
		"started background job workers",
		"workers", jobService.workers,
		"queue_size", cap(jobService.queue),
	)

	for i := 0; i < jobService.workers; i++ {
		jobService.wg.Add(1)
		go jobService.worker(i + 1)
	}
}

func (jobService *JobService) worker(id int) {
	defer jobService.wg.Done()

	for {
		select {
		case <-jobService.ctx.Done():
			return

		case job := <-jobService.queue:
			jobService.process(id, job)
		}
	}
}

func (jobService *JobService) process(id int, job Job) {
	jobService.mu.RLock()
	handler := jobService.handler[job.Type]
	jobService.mu.RUnlock()

	if handler == nil {
		jobService.logger.Error(
			"no handler registered for job",
			"task", job.Type,
			"worker", id,
		)
		return
	}

	if err := handler(jobService.ctx, job); err != nil {
		jobService.logger.Error(
			"failed to process job",
			"error", err,
			"task", job.Type,
			"worker", id,
		)
		return
	}

	jobService.logger.Debug(
		"successfully processed job",
		"task", job.Type,
		"worker", id,
	)
}

func (jobService *JobService) Stop() {
	jobService.mu.Lock()

	if jobService.stopped {
		jobService.mu.Unlock()
		return
	}

	jobService.stopped = true
	jobService.mu.Unlock()

	jobService.logger.Info("stopping background job workers")

	jobService.cancel()
	jobService.wg.Wait()

	jobService.logger.Info("background job workers stopped")
}

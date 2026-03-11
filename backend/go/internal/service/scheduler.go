package service

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

// ScheduledTask represents a scheduled task
type ScheduledTask struct {
	Name     string
	Interval time.Duration
	Handler  func(ctx context.Context) error
}

// Scheduler manages scheduled tasks
type Scheduler struct {
	tasks   []*ScheduledTask
	stop    chan struct{}
	running bool
	mu      sync.Mutex
	log     *zap.Logger
}

// NewScheduler creates a new Scheduler
func NewScheduler(log *zap.Logger) *Scheduler {
	return &Scheduler{
		tasks: make([]*ScheduledTask, 0),
		stop:  make(chan struct{}),
		log:    log,
	}
}

// AddTask adds a new scheduled task
func (s *Scheduler) AddTask(task *ScheduledTask) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks = append(s.tasks, task)
}

// Start starts all scheduled tasks
func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return
	}

	s.running = true
	s.stop = make(chan struct{})

	for _, task := range s.tasks {
		go s.runTask(task)
	}

	s.log.Info("Scheduler started", zap.Int("taskCount", len(s.tasks)))
}

// Stop stops all scheduled tasks
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	close(s.stop)
	s.running = false

	s.log.Info("Scheduler stopped")
}

func (s *Scheduler) runTask(task *ScheduledTask) {
	ticker := time.NewTicker(task.Interval)
	defer ticker.Stop()

	s.log.Info("Task started",
		zap.String("task", task.Name),
		zap.Duration("interval", task.Interval),
	)

	for {
		select {
		case <-s.stop:
			s.log.Info("Task stopped", zap.String("task", task.Name))
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			if err := task.Handler(ctx); err != nil {
				s.log.Error("Task failed",
					zap.String("task", task.Name),
					zap.Error(err),
				)
			}
			cancel()
		}
	}
}

// RunOnce runs a task immediately
func (s *Scheduler) RunOnce(ctx context.Context, task *ScheduledTask) error {
	return task.Handler(ctx)
}

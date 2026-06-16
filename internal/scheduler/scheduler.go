package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

type Runner interface {
	Run(ctx context.Context) error
}

type Scheduler struct {
	schedule string
	runner   Runner
	logger   *slog.Logger
}

func New(schedule string, runner Runner, logger *slog.Logger) *Scheduler {
	if schedule == "" {
		schedule = "@every 30m"
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Scheduler{schedule: schedule, runner: runner, logger: logger}
}

func (s *Scheduler) Start(ctx context.Context) error {
	c := cron.New()
	var mu sync.Mutex
	running := false

	_, err := c.AddFunc(s.schedule, func() {
		mu.Lock()
		if running {
			mu.Unlock()
			s.logger.Warn("scheduled run skipped because previous run is still running")
			return
		}
		running = true
		mu.Unlock()

		defer func() {
			mu.Lock()
			running = false
			mu.Unlock()
		}()

		runCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		if err := s.runner.Run(runCtx); err != nil {
			s.logger.Error("scheduled run failed", "err", err)
		}
	})
	if err != nil {
		return err
	}

	c.Start()
	s.logger.Info("scheduler started", "schedule", s.schedule)
	<-ctx.Done()

	stopCtx := c.Stop()
	select {
	case <-stopCtx.Done():
	case <-time.After(15 * time.Second):
		s.logger.Warn("scheduler stop timed out")
	}
	return nil
}

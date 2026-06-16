package pipeline

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/local/go-vacansy-parser/internal/domain"
	"github.com/local/go-vacansy-parser/internal/filter"
	"github.com/local/go-vacansy-parser/internal/notifier"
	"github.com/local/go-vacansy-parser/internal/source"
)

type Store interface {
	UpsertJobs(ctx context.Context, jobs []domain.Job) ([]domain.UpsertedJob, error)
	RecordSourceRun(ctx context.Context, source string, startedAt time.Time, jobsFound int, runErr error) error
	AlertExists(ctx context.Context, chatID int64, filterName string, jobID int64) (bool, error)
	RecordAlert(ctx context.Context, chatID int64, filterName string, jobID int64) error
}

type RunnerConfig struct {
	Sources  []source.Source
	Filters  []filter.Filter
	Store    Store
	Notifier notifier.Notifier
	ChatID   int64
	Logger   *slog.Logger
}

type Runner struct {
	sources  []source.Source
	filters  []filter.Filter
	store    Store
	notifier notifier.Notifier
	chatID   int64
	logger   *slog.Logger
}

func NewRunner(cfg RunnerConfig) *Runner {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if len(cfg.Filters) == 0 {
		cfg.Filters = []filter.Filter{{Name: "default"}}
	}
	return &Runner{
		sources:  cfg.Sources,
		filters:  cfg.Filters,
		store:    cfg.Store,
		notifier: cfg.Notifier,
		chatID:   cfg.ChatID,
		logger:   cfg.Logger,
	}
}

func (r *Runner) Run(ctx context.Context) error {
	r.logger.Info("pipeline started", "sources", len(r.sources), "filters", len(r.filters))
	var errs []error

	for _, src := range r.sources {
		if err := r.runSource(ctx, src); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	r.logger.Info("pipeline finished")
	return nil
}

func (r *Runner) runSource(ctx context.Context, src source.Source) error {
	startedAt := time.Now().UTC()
	jobs, fetchErr := src.Fetch(ctx)
	if recordErr := r.store.RecordSourceRun(ctx, src.Name(), startedAt, len(jobs), fetchErr); recordErr != nil {
		r.logger.Error("record source run failed", "source", src.Name(), "err", recordErr)
	}
	if fetchErr != nil {
		r.logger.Error("source fetch failed", "source", src.Name(), "err", fetchErr)
		return fetchErr
	}

	upserted, err := r.store.UpsertJobs(ctx, jobs)
	if err != nil {
		r.logger.Error("upsert jobs failed", "source", src.Name(), "err", err)
		return err
	}

	alertsSent := 0
	for _, result := range upserted {
		sent, err := r.processAlerts(ctx, result.Job)
		if err != nil {
			return err
		}
		alertsSent += sent
	}

	r.logger.Info("source processed", "source", src.Name(), "jobs", len(jobs), "alerts_sent", alertsSent)
	return nil
}

func (r *Runner) processAlerts(ctx context.Context, job domain.Job) (int, error) {
	if r.notifier == nil || !r.notifier.Enabled() {
		return 0, nil
	}

	sent := 0
	for _, f := range r.filters {
		if !f.Matches(job) {
			continue
		}

		exists, err := r.store.AlertExists(ctx, r.chatID, f.Name, job.ID)
		if err != nil {
			return sent, err
		}
		if exists {
			continue
		}

		if err := r.notifier.Notify(ctx, job, f.Name); err != nil {
			return sent, err
		}
		if err := r.store.RecordAlert(ctx, r.chatID, f.Name, job.ID); err != nil {
			return sent, err
		}
		sent++
	}

	return sent, nil
}

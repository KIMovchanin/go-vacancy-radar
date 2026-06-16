package pipeline

import (
	"context"
	"testing"
	"time"

	"github.com/local/go-vacansy-parser/internal/domain"
	"github.com/local/go-vacansy-parser/internal/filter"
)

type memoryStore struct {
	jobs   map[string]domain.UpsertedJob
	alerts map[string]bool
}

func (s *memoryStore) UpsertJobs(_ context.Context, jobs []domain.Job) ([]domain.UpsertedJob, error) {
	if s.jobs == nil {
		s.jobs = map[string]domain.UpsertedJob{}
	}
	var out []domain.UpsertedJob
	for _, job := range jobs {
		if job.ID == 0 {
			job.ID = 1
		}
		existing, exists := s.jobs[job.Source+job.ExternalID]
		result := domain.UpsertedJob{Job: job, Inserted: !exists}
		if exists {
			result.Job.ID = existing.Job.ID
		}
		s.jobs[job.Source+job.ExternalID] = result
		out = append(out, result)
	}
	return out, nil
}

func (s *memoryStore) RecordSourceRun(context.Context, string, time.Time, int, error) error {
	return nil
}

func (s *memoryStore) AlertExists(_ context.Context, chatID int64, filterName string, jobID int64) (bool, error) {
	if s.alerts == nil {
		s.alerts = map[string]bool{}
	}
	return s.alerts[filterName], nil
}

func (s *memoryStore) RecordAlert(_ context.Context, chatID int64, filterName string, jobID int64) error {
	if s.alerts == nil {
		s.alerts = map[string]bool{}
	}
	s.alerts[filterName] = true
	return nil
}

type memoryNotifier struct {
	enabled bool
	sent    int
}

func (n *memoryNotifier) Enabled() bool { return n.enabled }

func (n *memoryNotifier) Notify(context.Context, domain.Job, string) error {
	n.sent++
	return nil
}

func TestProcessAlertsDoesNotSendDuplicates(t *testing.T) {
	store := &memoryStore{}
	notifier := &memoryNotifier{enabled: true}
	runner := NewRunner(RunnerConfig{
		Filters:  []filter.Filter{{Name: "default"}},
		Store:    store,
		Notifier: notifier,
		ChatID:   42,
	})

	job := domain.Job{ID: 1, Source: "test", ExternalID: "1", Title: "Go Engineer"}
	if _, err := runner.processAlerts(context.Background(), job); err != nil {
		t.Fatalf("first processAlerts() error = %v", err)
	}
	if _, err := runner.processAlerts(context.Background(), job); err != nil {
		t.Fatalf("second processAlerts() error = %v", err)
	}
	if notifier.sent != 1 {
		t.Fatalf("sent = %d, want 1", notifier.sent)
	}
}

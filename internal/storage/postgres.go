package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/local/go-vacansy-parser/internal/domain"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, dsn string) (*PostgresStore, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &PostgresStore{pool: pool}, nil
}

func (s *PostgresStore) Close() {
	s.pool.Close()
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *PostgresStore) UpsertJobs(ctx context.Context, jobs []domain.Job) ([]domain.UpsertedJob, error) {
	now := time.Now().UTC()
	results := make([]domain.UpsertedJob, 0, len(jobs))

	for _, job := range jobs {
		job.Normalize(now)
		result, err := s.upsertJob(ctx, job)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}

func (s *PostgresStore) upsertJob(ctx context.Context, job domain.Job) (domain.UpsertedJob, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO jobs (
			source, external_id, title, company, location, remote,
			salary_min, salary_max, salary_currency, tags, url,
			posted_at, raw_text, raw_hash, fetched_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (source, external_id) DO UPDATE SET
			title = EXCLUDED.title,
			company = EXCLUDED.company,
			location = EXCLUDED.location,
			remote = EXCLUDED.remote,
			salary_min = EXCLUDED.salary_min,
			salary_max = EXCLUDED.salary_max,
			salary_currency = EXCLUDED.salary_currency,
			tags = EXCLUDED.tags,
			url = EXCLUDED.url,
			posted_at = EXCLUDED.posted_at,
			raw_text = EXCLUDED.raw_text,
			raw_hash = EXCLUDED.raw_hash,
			fetched_at = EXCLUDED.fetched_at,
			updated_at = now()
		RETURNING
			id, source, external_id, title, company, location, remote,
			salary_min, salary_max, salary_currency, tags, url,
			posted_at, raw_text, raw_hash, fetched_at, created_at, updated_at,
			(xmax = 0) AS inserted
	`, job.Source, job.ExternalID, job.Title, job.Company, job.Location, job.Remote,
		job.SalaryMin, job.SalaryMax, job.SalaryCurrency, job.Tags, job.URL,
		job.PostedAt, job.RawText, job.RawHash, job.FetchedAt)

	return scanUpsertedJob(row)
}

func (s *PostgresStore) RecordSourceRun(ctx context.Context, source string, startedAt time.Time, jobsFound int, runErr error) error {
	status := "success"
	errText := ""
	if runErr != nil {
		status = "failed"
		errText = runErr.Error()
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO source_runs (source, started_at, finished_at, status, jobs_found, error)
		VALUES ($1, $2, now(), $3, $4, $5)
	`, source, startedAt, status, jobsFound, errText)
	return err
}

func (s *PostgresStore) AlertExists(ctx context.Context, chatID int64, filterName string, jobID int64) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM alert_logs
			WHERE chat_id = $1 AND filter_name = $2 AND job_id = $3
		)
	`, chatID, filterName, jobID).Scan(&exists)
	return exists, err
}

func (s *PostgresStore) RecordAlert(ctx context.Context, chatID int64, filterName string, jobID int64) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO alert_logs (chat_id, filter_name, job_id, sent_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (chat_id, filter_name, job_id) DO NOTHING
	`, chatID, filterName, jobID)
	return err
}

func scanUpsertedJob(row pgx.Row) (domain.UpsertedJob, error) {
	var job domain.Job
	var salaryMin, salaryMax pgtype.Int4
	var postedAt pgtype.Timestamptz
	var inserted bool

	err := row.Scan(
		&job.ID,
		&job.Source,
		&job.ExternalID,
		&job.Title,
		&job.Company,
		&job.Location,
		&job.Remote,
		&salaryMin,
		&salaryMax,
		&job.SalaryCurrency,
		&job.Tags,
		&job.URL,
		&postedAt,
		&job.RawText,
		&job.RawHash,
		&job.FetchedAt,
		&job.CreatedAt,
		&job.UpdatedAt,
		&inserted,
	)
	if err != nil {
		return domain.UpsertedJob{}, err
	}

	job.SalaryMin = int4Ptr(salaryMin)
	job.SalaryMax = int4Ptr(salaryMax)
	if postedAt.Valid {
		t := postedAt.Time
		job.PostedAt = &t
	}

	return domain.UpsertedJob{Job: job, Inserted: inserted}, nil
}

func int4Ptr(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

func IsDuplicateAlert(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func FormatDSNForLog(dsn string) string {
	if dsn == "" {
		return ""
	}
	return fmt.Sprintf("%s...", dsn[:min(len(dsn), 12)])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

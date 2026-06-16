package storage

import (
	"context"
	"os"
	"testing"

	"github.com/local/go-vacansy-parser/internal/domain"
)

func TestPostgresUpsertDeduplicates(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	store, err := NewPostgres(ctx, dsn)
	if err != nil {
		t.Fatalf("NewPostgres() error = %v", err)
	}
	defer store.Close()

	job := domain.Job{
		Source:     "test",
		ExternalID: "same-id",
		Title:      "Go Engineer",
		URL:        "https://example.com/jobs/same-id",
		RawText:    "Go Engineer",
	}

	first, err := store.UpsertJobs(ctx, []domain.Job{job})
	if err != nil {
		t.Fatalf("first UpsertJobs() error = %v", err)
	}
	second, err := store.UpsertJobs(ctx, []domain.Job{job})
	if err != nil {
		t.Fatalf("second UpsertJobs() error = %v", err)
	}

	if !first[0].Inserted {
		t.Fatal("first insert should be marked inserted")
	}
	if second[0].Inserted {
		t.Fatal("second upsert should not be marked inserted")
	}
	if first[0].Job.ID != second[0].Job.ID {
		t.Fatalf("IDs differ: %d != %d", first[0].Job.ID, second[0].Job.ID)
	}
}

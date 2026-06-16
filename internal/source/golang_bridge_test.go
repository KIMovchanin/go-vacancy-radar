package source

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGolangBridgeFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("User-agent: *\n"))
			return
		}
		_, _ = w.Write([]byte(`{
			"topic_list": {
				"topics": [
					{"id":45,"title":"About the Jobs category","slug":"about","created_at":"2015-09-21T15:58:27.150Z","pinned":true},
					{"id":41888,"title":"We're Hiring: Go Backend Lead Engineer","slug":"were-hiring-go-backend-lead-engineer","created_at":"2026-05-06T22:02:48.496Z","excerpt":"Remote OK"}
				]
			}
		}`))
	}))
	defer server.Close()

	client := NewHTTPClient(HTTPClientConfig{Timeout: time.Second, Delay: time.Millisecond, Logger: slog.Default()})
	src := NewGolangBridge(GolangBridgeConfig{URL: server.URL + "/c/jobs/8.json", BaseURL: server.URL, MaxPages: 1}, client, slog.Default())

	jobs, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("len(jobs) = %d, want 1", len(jobs))
	}
	if jobs[0].ExternalID != "41888" {
		t.Fatalf("ExternalID = %q", jobs[0].ExternalID)
	}
	if !jobs[0].Remote {
		t.Fatal("expected remote job")
	}
}

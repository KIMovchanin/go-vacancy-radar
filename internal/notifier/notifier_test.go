package notifier

import (
	"strings"
	"testing"

	"github.com/local/go-vacansy-parser/internal/domain"
)

func TestFormatMessageEscapesHTML(t *testing.T) {
	job := domain.Job{
		Title:   "Senior <Go> Engineer",
		Company: "A&B",
		Source:  "golang_cafe",
		URL:     "https://example.com/jobs/1?a=1&b=2",
	}

	msg := FormatMessage(job, "default")
	if strings.Contains(msg, "<Go>") || strings.Contains(msg, "A&B\n") {
		t.Fatalf("message is not escaped: %s", msg)
	}
	if !strings.Contains(msg, "Senior &lt;Go&gt; Engineer") {
		t.Fatalf("escaped title not found: %s", msg)
	}
}

package filter

import (
	"testing"

	"github.com/local/go-vacansy-parser/internal/domain"
)

func intPtr(v int) *int { return &v }

func TestFilterMatches(t *testing.T) {
	job := domain.Job{
		Source:    "golang_cafe",
		Title:     "Senior Go Engineer",
		Company:   "Acme",
		Location:  "Remote - Europe",
		Remote:    true,
		SalaryMin: intPtr(120000),
		RawText:   "kubernetes platform role",
	}

	tests := []struct {
		name   string
		filter Filter
		want   bool
	}{
		{
			name:   "empty filter matches",
			filter: Filter{},
			want:   true,
		},
		{
			name:   "include keyword",
			filter: Filter{IncludeKeywords: []string{"kubernetes"}},
			want:   true,
		},
		{
			name:   "exclude keyword",
			filter: Filter{ExcludeKeywords: []string{"kubernetes"}},
			want:   false,
		},
		{
			name:   "remote only",
			filter: Filter{RemoteOnly: true},
			want:   true,
		},
		{
			name:   "location matches",
			filter: Filter{Locations: []string{"europe"}},
			want:   true,
		},
		{
			name:   "salary too low",
			filter: Filter{MinSalary: 150000},
			want:   false,
		},
		{
			name:   "allowed source",
			filter: Filter{AllowedSources: []string{"golang_cafe"}},
			want:   true,
		},
		{
			name:   "blocked source",
			filter: Filter{AllowedSources: []string{"golang_bridge"}},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filter.Matches(job); got != tt.want {
				t.Fatalf("Matches() = %v, want %v", got, tt.want)
			}
		})
	}
}

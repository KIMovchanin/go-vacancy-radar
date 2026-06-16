package filter

import (
	"strconv"
	"strings"

	"github.com/local/go-vacansy-parser/internal/config"
	"github.com/local/go-vacansy-parser/internal/domain"
)

type Filter struct {
	Name            string
	IncludeKeywords []string
	ExcludeKeywords []string
	Locations       []string
	RemoteOnly      bool
	MinSalary       int
	AllowedSources  []string
}

func Build(configs []config.FilterConfig) []Filter {
	if len(configs) == 0 {
		return []Filter{{Name: "default"}}
	}

	filters := make([]Filter, 0, len(configs))
	for _, cfg := range configs {
		name := strings.TrimSpace(cfg.Name)
		if name == "" {
			name = "default"
		}
		filters = append(filters, Filter{
			Name:            name,
			IncludeKeywords: normalizeList(cfg.IncludeKeywords),
			ExcludeKeywords: normalizeList(cfg.ExcludeKeywords),
			Locations:       normalizeList(cfg.Locations),
			RemoteOnly:      cfg.RemoteOnly,
			MinSalary:       cfg.MinSalary,
			AllowedSources:  normalizeList(cfg.AllowedSources),
		})
	}
	return filters
}

func (f Filter) Matches(job domain.Job) bool {
	text := searchable(job)
	if len(f.AllowedSources) > 0 && !containsNormalized(f.AllowedSources, job.Source) {
		return false
	}
	if f.RemoteOnly && !job.Remote {
		return false
	}
	if len(f.Locations) > 0 && !anyContains(strings.ToLower(job.Location), f.Locations) {
		return false
	}
	if f.MinSalary > 0 && !salaryMeets(job, f.MinSalary) {
		return false
	}
	if len(f.IncludeKeywords) > 0 && !anyContains(text, f.IncludeKeywords) {
		return false
	}
	if len(f.ExcludeKeywords) > 0 && anyContains(text, f.ExcludeKeywords) {
		return false
	}
	return true
}

func searchable(job domain.Job) string {
	parts := []string{
		job.Title,
		job.Company,
		job.Location,
		job.Source,
		job.RawText,
		strings.Join(job.Tags, " "),
		strconv.FormatBool(job.Remote),
	}
	return strings.ToLower(strings.Join(parts, " "))
}

func salaryMeets(job domain.Job, min int) bool {
	if job.SalaryMin != nil && *job.SalaryMin >= min {
		return true
	}
	if job.SalaryMax != nil && *job.SalaryMax >= min {
		return true
	}
	return false
}

func anyContains(text string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func containsNormalized(values []string, target string) bool {
	target = strings.ToLower(strings.TrimSpace(target))
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func normalizeList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

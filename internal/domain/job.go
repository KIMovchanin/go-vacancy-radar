package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

type Job struct {
	ID             int64
	Source         string
	ExternalID     string
	Title          string
	Company        string
	Location       string
	Remote         bool
	SalaryMin      *int
	SalaryMax      *int
	SalaryCurrency string
	Tags           []string
	URL            string
	PostedAt       *time.Time
	RawText        string
	RawHash        string
	FetchedAt      time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type UpsertedJob struct {
	Job      Job
	Inserted bool
}

func (j *Job) Normalize(now time.Time) {
	j.Source = strings.TrimSpace(j.Source)
	j.ExternalID = strings.TrimSpace(j.ExternalID)
	j.Title = cleanSpace(j.Title)
	j.Company = cleanSpace(j.Company)
	j.Location = cleanSpace(j.Location)
	j.URL = strings.TrimSpace(j.URL)
	j.RawText = cleanSpace(j.RawText)
	j.SalaryCurrency = strings.TrimSpace(j.SalaryCurrency)
	j.Tags = normalizeTags(j.Tags)

	if j.FetchedAt.IsZero() {
		j.FetchedAt = now
	}
	if j.RawText == "" {
		j.RawText = strings.Join([]string{j.Title, j.Company, j.Location, j.URL}, " ")
	}
	if j.RawHash == "" {
		j.RawHash = HashText(j.RawText)
	}
	if j.ExternalID == "" {
		j.ExternalID = HashText(strings.Join([]string{j.URL, j.Title, j.Company}, "|"))
	}
}

func HashText(value string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(sum[:])
}

func cleanSpace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(cleanSpace(tag))
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
	}
	return out
}

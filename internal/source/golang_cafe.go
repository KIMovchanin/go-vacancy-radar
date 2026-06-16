package source

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/local/go-vacansy-parser/internal/domain"
)

type GolangCafe struct {
	url    string
	client *HTTPClient
	logger *slog.Logger
}

func NewGolangCafe(pageURL string, client *HTTPClient, logger *slog.Logger) *GolangCafe {
	return &GolangCafe{url: pageURL, client: client, logger: logger}
}

func (s *GolangCafe) Name() string {
	return NameGolangCafe
}

func (s *GolangCafe) Fetch(ctx context.Context) ([]domain.Job, error) {
	body, err := s.client.Get(ctx, s.url)
	if err != nil {
		return nil, err
	}
	return ParseGolangCafe(body, s.url)
}

func ParseGolangCafe(body []byte, pageURL string) ([]domain.Job, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("parse golang.cafe html: %w", err)
	}

	seen := make(map[string]struct{})
	var jobs []domain.Job
	doc.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
		href, ok := a.Attr("href")
		if !ok || !strings.Contains(href, "/jobs/") {
			return
		}
		absURL := resolveURL(pageURL, href)
		if absURL == "" {
			return
		}
		if _, exists := seen[absURL]; exists {
			return
		}
		seen[absURL] = struct{}{}

		container := jobContainer(a)
		lines := meaningfulLines(container.Text())
		linkText := cleanText(a.Text())
		job := buildCafeJob(absURL, linkText, lines)
		if job.Title == "" {
			return
		}
		jobs = append(jobs, job)
	})

	return jobs, nil
}

func buildCafeJob(absURL, linkText string, lines []string) domain.Job {
	title := linkText
	if isGenericCafeLine(title) {
		title = firstTitleLine(lines)
	}
	if title == "" {
		title = firstTitleLine(lines)
	}

	company := lineAfter(lines, title, looksLikeCompany)
	salaryMin, salaryMax, currency := parseSalary(lines)
	location := firstLineMatching(lines, looksLikeLocation)
	postedAt := parseCafeDate(firstLineMatching(lines, looksLikeDate))
	raw := strings.Join(lines, " ")
	remote := containsRemote(raw)

	tags := []string{}
	if remote {
		tags = append(tags, "remote")
	}
	if mode := firstLineMatching(lines, looksLikeWorkMode); mode != "" {
		tags = append(tags, strings.ToLower(mode))
	}

	return domain.Job{
		Source:         NameGolangCafe,
		ExternalID:     externalIDFromURL(absURL),
		Title:          title,
		Company:        company,
		Location:       location,
		Remote:         remote,
		SalaryMin:      salaryMin,
		SalaryMax:      salaryMax,
		SalaryCurrency: currency,
		Tags:           tags,
		URL:            absURL,
		PostedAt:       postedAt,
		RawText:        raw,
	}
}

func jobContainer(a *goquery.Selection) *goquery.Selection {
	current := a
	best := a.Parent()
	for i := 0; i < 8; i++ {
		parent := current.Parent()
		if parent.Length() == 0 {
			break
		}
		text := cleanText(parent.Text())
		if strings.Contains(strings.ToLower(text), "apply now") || len(meaningfulLines(text)) >= 4 {
			best = parent
		}
		if parent.Is("article") || parent.Is("li") {
			return parent
		}
		current = parent
	}
	return best
}

func meaningfulLines(text string) []string {
	rawLines := strings.FieldsFunc(text, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '\t'
	})
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		line = cleanText(line)
		if line == "" {
			continue
		}
		if len(lines) > 0 && lines[len(lines)-1] == line {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func cleanText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func isGenericCafeLine(value string) bool {
	value = strings.ToLower(cleanText(value))
	switch value {
	case "", "apply now", "remote", "on-site", "hybrid remote", "hybrid", "load more jobs":
		return true
	default:
		return false
	}
}

func firstTitleLine(lines []string) string {
	for _, line := range lines {
		if isGenericCafeLine(line) || looksLikeSalary(line) || looksLikeDate(line) || looksLikeLocation(line) {
			continue
		}
		return line
	}
	return ""
}

func lineAfter(lines []string, title string, predicate func(string) bool) string {
	for i, line := range lines {
		if cleanText(line) != cleanText(title) {
			continue
		}
		for _, candidate := range lines[i+1:] {
			if predicate(candidate) {
				return candidate
			}
			if looksLikeSalary(candidate) || looksLikeLocation(candidate) || looksLikeDate(candidate) {
				return ""
			}
		}
	}
	return ""
}

func looksLikeCompany(value string) bool {
	return !isGenericCafeLine(value) && !looksLikeSalary(value) && !looksLikeLocation(value) && !looksLikeDate(value)
}

func firstLineMatching(lines []string, predicate func(string) bool) string {
	for _, line := range lines {
		if predicate(line) {
			return line
		}
	}
	return ""
}

func looksLikeWorkMode(value string) bool {
	value = strings.ToLower(cleanText(value))
	return value == "remote" || value == "on-site" || value == "hybrid remote" || value == "hybrid"
}

func looksLikeLocation(value string) bool {
	lower := strings.ToLower(value)
	return strings.Contains(lower, "remote") || strings.Contains(value, " - ") || strings.Contains(value, ",")
}

var salaryRe = regexp.MustCompile(`(?i)([$€£]|A\$|USD|EUR|GBP)\s?([0-9][0-9,\.kK]*)\s*(?:-|–|to)?\s*([0-9][0-9,\.kK]*)?`)

func looksLikeSalary(value string) bool {
	return salaryRe.MatchString(value)
}

func parseSalary(lines []string) (*int, *int, string) {
	for _, line := range lines {
		matches := salaryRe.FindStringSubmatch(line)
		if len(matches) == 0 {
			continue
		}
		currency := normalizeCurrency(matches[1])
		min := parseSalaryNumber(matches[2])
		max := parseSalaryNumber(matches[3])
		return min, max, currency
	}
	return nil, nil, ""
}

func parseSalaryNumber(value string) *int {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if value == "" {
		return nil
	}
	multiplier := 1
	if strings.HasSuffix(strings.ToLower(value), "k") {
		multiplier = 1000
		value = value[:len(value)-1]
	}
	value = strings.Split(value, ".")[0]
	var n int
	for _, r := range value {
		if r < '0' || r > '9' {
			return nil
		}
		n = n*10 + int(r-'0')
	}
	n *= multiplier
	return &n
}

func normalizeCurrency(value string) string {
	switch strings.ToUpper(value) {
	case "$", "USD":
		return "USD"
	case "€", "EUR":
		return "EUR"
	case "£", "GBP":
		return "GBP"
	case "A$":
		return "AUD"
	default:
		return value
	}
}

func looksLikeDate(value string) bool {
	if value == "" {
		return false
	}
	return parseCafeDate(value) != nil
}

func parseCafeDate(value string) *time.Time {
	value = cleanText(value)
	layouts := []string{"2 January 2006", "02 January 2006", "January 2, 2006"}
	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			return &t
		}
	}
	return nil
}

func resolveURL(pageURL, href string) string {
	base, err := url.Parse(pageURL)
	if err != nil {
		return ""
	}
	ref, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()
}

func externalIDFromURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return domain.HashText(rawURL)
	}
	path := strings.Trim(strings.TrimPrefix(u.Path, "/jobs/"), "/")
	if path == "" {
		return domain.HashText(rawURL)
	}
	return path
}

func containsRemote(value string) bool {
	return strings.Contains(strings.ToLower(value), "remote")
}

func inferLocation(value string) string {
	for _, part := range strings.Split(value, "|") {
		part = cleanText(part)
		if looksLikeLocation(part) {
			return part
		}
	}
	return ""
}

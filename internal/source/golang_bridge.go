package source

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/local/go-vacansy-parser/internal/domain"
)

type GolangBridgeConfig struct {
	URL      string
	BaseURL  string
	MaxPages int
}

type GolangBridge struct {
	cfg    GolangBridgeConfig
	client *HTTPClient
	logger *slog.Logger
}

func NewGolangBridge(cfg GolangBridgeConfig, client *HTTPClient, logger *slog.Logger) *GolangBridge {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://forum.golangbridge.org"
	}
	if cfg.MaxPages <= 0 {
		cfg.MaxPages = 1
	}
	return &GolangBridge{cfg: cfg, client: client, logger: logger}
}

func (s *GolangBridge) Name() string {
	return NameGolangBridge
}

func (s *GolangBridge) Fetch(ctx context.Context) ([]domain.Job, error) {
	pageURL := s.cfg.URL
	var jobs []domain.Job

	for page := 0; page < s.cfg.MaxPages && pageURL != ""; page++ {
		body, err := s.client.Get(ctx, pageURL)
		if err != nil {
			return nil, err
		}

		var payload discourseCategory
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, fmt.Errorf("decode discourse response: %w", err)
		}

		for _, topic := range payload.TopicList.Topics {
			if topic.Pinned || topic.ID == 45 || strings.EqualFold(topic.Title, "About the Jobs category") {
				continue
			}
			jobs = append(jobs, s.topicToJob(topic))
		}

		if payload.TopicList.MoreTopicsURL == "" {
			break
		}
		pageURL = s.nextPageURL(payload.TopicList.MoreTopicsURL)
	}

	return jobs, nil
}

func (s *GolangBridge) topicToJob(topic discourseTopic) domain.Job {
	postedAt := parseTimePtr(topic.CreatedAt)
	raw := strings.Join([]string{topic.Title, topic.Excerpt}, " ")
	remote := containsRemote(raw)

	tags := append([]string{}, topic.Tags...)
	if remote {
		tags = append(tags, "remote")
	}

	return domain.Job{
		Source:     NameGolangBridge,
		ExternalID: strconv.Itoa(topic.ID),
		Title:      topic.Title,
		Location:   inferLocation(raw),
		Remote:     remote,
		Tags:       tags,
		URL:        fmt.Sprintf("%s/t/%s/%d", strings.TrimRight(s.cfg.BaseURL, "/"), topic.Slug, topic.ID),
		PostedAt:   postedAt,
		RawText:    raw,
	}
}

func (s *GolangBridge) nextPageURL(path string) string {
	base, err := url.Parse(s.cfg.BaseURL)
	if err != nil {
		return ""
	}
	next, err := url.Parse(path)
	if err != nil {
		return ""
	}
	return base.ResolveReference(next).String()
}

type discourseCategory struct {
	TopicList discourseTopicList `json:"topic_list"`
}

type discourseTopicList struct {
	MoreTopicsURL string           `json:"more_topics_url"`
	Topics        []discourseTopic `json:"topics"`
}

type discourseTopic struct {
	ID        int      `json:"id"`
	Title     string   `json:"title"`
	Slug      string   `json:"slug"`
	Excerpt   string   `json:"excerpt"`
	CreatedAt string   `json:"created_at"`
	Pinned    bool     `json:"pinned"`
	Tags      []string `json:"tags"`
}

func parseTimePtr(value string) *time.Time {
	if value == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return &t
}

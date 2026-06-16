package source

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type HTTPClientConfig struct {
	UserAgent  string
	Timeout    time.Duration
	Delay      time.Duration
	MaxRetries int
	Logger     *slog.Logger
}

type HTTPClient struct {
	client     *http.Client
	userAgent  string
	delay      time.Duration
	maxRetries int
	logger     *slog.Logger

	mu          sync.Mutex
	lastRequest map[string]time.Time
	robots      map[string]robotsRules
}

func NewHTTPClient(cfg HTTPClientConfig) *HTTPClient {
	if cfg.Timeout == 0 {
		cfg.Timeout = 20 * time.Second
	}
	if cfg.Delay == 0 {
		cfg.Delay = 2 * time.Second
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = "go-vacansy-parser/0.1"
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	return &HTTPClient{
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
		userAgent:   cfg.UserAgent,
		delay:       cfg.Delay,
		maxRetries:  cfg.MaxRetries,
		logger:      cfg.Logger,
		lastRequest: make(map[string]time.Time),
		robots:      make(map[string]robotsRules),
	}
}

func (c *HTTPClient) Get(ctx context.Context, rawURL string) ([]byte, error) {
	if err := c.allowedByRobots(ctx, rawURL); err != nil {
		return nil, err
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if err := c.waitHostTurn(ctx, u.Host); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.userAgent)
		req.Header.Set("Accept", "text/html,application/json;q=0.9,*/*;q=0.8")

		resp, err := c.client.Do(req)
		if err != nil {
			lastErr = err
		} else {
			body, readErr := io.ReadAll(resp.Body)
			closeErr := resp.Body.Close()
			if readErr != nil {
				lastErr = readErr
			} else if closeErr != nil {
				lastErr = closeErr
			} else if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return body, nil
			} else {
				lastErr = fmt.Errorf("GET %s: status %d", rawURL, resp.StatusCode)
			}

			if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
				return nil, lastErr
			}
		}

		if attempt == c.maxRetries {
			break
		}

		sleep := retryDelay(attempt)
		c.logger.Warn("request failed, retrying", "url", rawURL, "attempt", attempt+1, "sleep", sleep, "err", lastErr)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(sleep):
		}
	}

	return nil, lastErr
}

func (c *HTTPClient) waitHostTurn(ctx context.Context, host string) error {
	c.mu.Lock()
	last := c.lastRequest[host]
	wait := c.delay - time.Since(last)
	if wait < 0 {
		wait = 0
	}
	c.lastRequest[host] = time.Now().Add(wait)
	c.mu.Unlock()

	if wait == 0 {
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

func retryDelay(attempt int) time.Duration {
	base := time.Duration(math.Pow(2, float64(attempt))) * time.Second
	if base > 30*time.Second {
		return 30 * time.Second
	}
	return base
}

func (c *HTTPClient) allowedByRobots(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if u.Scheme == "" || u.Host == "" {
		return nil
	}

	rules, err := c.rulesForHost(ctx, u)
	if err != nil {
		c.logger.Warn("robots.txt unavailable, allowing request", "host", u.Host, "err", err)
		return nil
	}
	if rules.allowed(u.Path) {
		return nil
	}
	return fmt.Errorf("blocked by robots.txt: %s", rawURL)
}

func (c *HTTPClient) rulesForHost(ctx context.Context, u *url.URL) (robotsRules, error) {
	key := u.Scheme + "://" + u.Host

	c.mu.Lock()
	rules, ok := c.robots[key]
	c.mu.Unlock()
	if ok {
		return rules, nil
	}

	robotsURL := key + "/robots.txt"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL, nil)
	if err != nil {
		return robotsRules{}, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.client.Do(req)
	if err != nil {
		return robotsRules{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return robotsRules{}, fmt.Errorf("robots status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return robotsRules{}, err
	}

	rules = parseRobots(string(body))
	c.mu.Lock()
	c.robots[key] = rules
	c.mu.Unlock()
	return rules, nil
}

type robotsRules struct {
	disallow []string
}

func (r robotsRules) allowed(path string) bool {
	for _, prefix := range r.disallow {
		if prefix == "" {
			continue
		}
		if strings.HasPrefix(path, prefix) {
			return false
		}
	}
	return true
}

func parseRobots(content string) robotsRules {
	var rules robotsRules
	inStarGroup := false

	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch key {
		case "user-agent":
			inStarGroup = value == "*"
		case "disallow":
			if inStarGroup && value != "" {
				rules.disallow = append(rules.disallow, strings.TrimSuffix(value, "*"))
			}
		}
	}

	return rules
}

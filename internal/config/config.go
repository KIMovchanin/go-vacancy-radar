package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	App        AppConfig        `koanf:"app"`
	Database   DatabaseConfig   `koanf:"database"`
	Migrations MigrationsConfig `koanf:"migrations"`
	Crawler    CrawlerConfig    `koanf:"crawler"`
	Telegram   TelegramConfig   `koanf:"telegram"`
	Sources    SourcesConfig    `koanf:"sources"`
	Filters    []FilterConfig   `koanf:"filters"`
}

type AppConfig struct {
	LogLevel        string `koanf:"log_level"`
	Schedule        string `koanf:"schedule"`
	RunOnStart      bool   `koanf:"run_on_start"`
	RunTimeout      string `koanf:"run_timeout"`
	ShutdownTimeout string `koanf:"shutdown_timeout"`
}

type DatabaseConfig struct {
	URL string `koanf:"url"`
}

type MigrationsConfig struct {
	Path string `koanf:"path"`
}

type CrawlerConfig struct {
	UserAgent  string `koanf:"user_agent"`
	Timeout    string `koanf:"timeout"`
	Delay      string `koanf:"delay"`
	MaxRetries int    `koanf:"max_retries"`
}

type TelegramConfig struct {
	Enabled               bool   `koanf:"enabled"`
	BotToken              string `koanf:"bot_token"`
	ChatID                int64  `koanf:"chat_id"`
	APIEndpoint           string `koanf:"api_endpoint"`
	DisableWebPagePreview bool   `koanf:"disable_web_page_preview"`
	MaxRetries            int    `koanf:"max_retries"`
}

type SourcesConfig struct {
	GolangCafe   GolangCafeConfig   `koanf:"golang_cafe"`
	GolangBridge GolangBridgeConfig `koanf:"golang_bridge"`
}

type GolangCafeConfig struct {
	Enabled bool   `koanf:"enabled"`
	URL     string `koanf:"url"`
}

type GolangBridgeConfig struct {
	Enabled  bool   `koanf:"enabled"`
	URL      string `koanf:"url"`
	BaseURL  string `koanf:"base_url"`
	MaxPages int    `koanf:"max_pages"`
}

type FilterConfig struct {
	Name            string   `koanf:"name"`
	IncludeKeywords []string `koanf:"include_keywords"`
	ExcludeKeywords []string `koanf:"exclude_keywords"`
	Locations       []string `koanf:"locations"`
	RemoteOnly      bool     `koanf:"remote_only"`
	MinSalary       int      `koanf:"min_salary"`
	AllowedSources  []string `koanf:"allowed_sources"`
}

func Load(path string) (Config, error) {
	k := koanf.New(".")
	cfg := Default()

	if err := loadDefaults(k, cfg); err != nil {
		return Config{}, err
	}

	if _, err := os.Stat(path); err == nil {
		if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
			return Config{}, fmt.Errorf("load config file %s: %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("stat config file %s: %w", path, err)
	}

	if err := k.Load(env.Provider("JOBPARSER_", ".", func(s string) string {
		key := strings.ToLower(strings.TrimPrefix(s, "JOBPARSER_"))
		return strings.ReplaceAll(key, "__", ".")
	}), nil); err != nil {
		return Config{}, fmt.Errorf("load env config: %w", err)
	}

	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg.withDefaults(), nil
}

func Default() Config {
	return Config{
		App: AppConfig{
			LogLevel:        "info",
			Schedule:        "@every 30m",
			RunOnStart:      true,
			RunTimeout:      "2m",
			ShutdownTimeout: "10s",
		},
		Database: DatabaseConfig{
			URL: "postgres://jobparser:jobparser@localhost:5432/jobparser?sslmode=disable",
		},
		Migrations: MigrationsConfig{Path: "migrations"},
		Crawler: CrawlerConfig{
			UserAgent:  "go-vacansy-parser/0.1 (+https://github.com/local/go-vacansy-parser)",
			Timeout:    "20s",
			Delay:      "2s",
			MaxRetries: 3,
		},
		Telegram: TelegramConfig{
			Enabled:               false,
			APIEndpoint:           "https://api.telegram.org/bot%s/%s",
			DisableWebPagePreview: true,
			MaxRetries:            3,
		},
		Sources: SourcesConfig{
			GolangCafe: GolangCafeConfig{
				Enabled: true,
				URL:     "https://golang.cafe/locations/remote",
			},
			GolangBridge: GolangBridgeConfig{
				Enabled:  true,
				URL:      "https://forum.golangbridge.org/c/jobs/8.json",
				BaseURL:  "https://forum.golangbridge.org",
				MaxPages: 1,
			},
		},
		Filters: []FilterConfig{{
			Name: "default",
		}},
	}
}

func loadDefaults(k *koanf.Koanf, cfg Config) error {
	values := map[string]any{
		"app.log_level":                     cfg.App.LogLevel,
		"app.schedule":                      cfg.App.Schedule,
		"app.run_on_start":                  cfg.App.RunOnStart,
		"app.run_timeout":                   cfg.App.RunTimeout,
		"app.shutdown_timeout":              cfg.App.ShutdownTimeout,
		"database.url":                      cfg.Database.URL,
		"migrations.path":                   cfg.Migrations.Path,
		"crawler.user_agent":                cfg.Crawler.UserAgent,
		"crawler.timeout":                   cfg.Crawler.Timeout,
		"crawler.delay":                     cfg.Crawler.Delay,
		"crawler.max_retries":               cfg.Crawler.MaxRetries,
		"telegram.enabled":                  cfg.Telegram.Enabled,
		"telegram.api_endpoint":             cfg.Telegram.APIEndpoint,
		"telegram.disable_web_page_preview": cfg.Telegram.DisableWebPagePreview,
		"telegram.max_retries":              cfg.Telegram.MaxRetries,
		"sources.golang_cafe.enabled":       cfg.Sources.GolangCafe.Enabled,
		"sources.golang_cafe.url":           cfg.Sources.GolangCafe.URL,
		"sources.golang_bridge.enabled":     cfg.Sources.GolangBridge.Enabled,
		"sources.golang_bridge.url":         cfg.Sources.GolangBridge.URL,
		"sources.golang_bridge.base_url":    cfg.Sources.GolangBridge.BaseURL,
		"sources.golang_bridge.max_pages":   cfg.Sources.GolangBridge.MaxPages,
	}

	for key, value := range values {
		if err := k.Set(key, value); err != nil {
			return err
		}
	}
	return nil
}

func (c Config) withDefaults() Config {
	defaults := Default()
	if c.App.LogLevel == "" {
		c.App.LogLevel = defaults.App.LogLevel
	}
	if c.App.Schedule == "" {
		c.App.Schedule = defaults.App.Schedule
	}
	if c.App.RunTimeout == "" {
		c.App.RunTimeout = defaults.App.RunTimeout
	}
	if c.App.ShutdownTimeout == "" {
		c.App.ShutdownTimeout = defaults.App.ShutdownTimeout
	}
	if c.Database.URL == "" {
		c.Database.URL = defaults.Database.URL
	}
	if c.Migrations.Path == "" {
		c.Migrations.Path = defaults.Migrations.Path
	}
	if c.Crawler.UserAgent == "" {
		c.Crawler.UserAgent = defaults.Crawler.UserAgent
	}
	if c.Crawler.Timeout == "" {
		c.Crawler.Timeout = defaults.Crawler.Timeout
	}
	if c.Crawler.Delay == "" {
		c.Crawler.Delay = defaults.Crawler.Delay
	}
	if c.Crawler.MaxRetries == 0 {
		c.Crawler.MaxRetries = defaults.Crawler.MaxRetries
	}
	if c.Telegram.APIEndpoint == "" {
		c.Telegram.APIEndpoint = defaults.Telegram.APIEndpoint
	}
	if c.Telegram.MaxRetries == 0 {
		c.Telegram.MaxRetries = defaults.Telegram.MaxRetries
	}
	if c.Sources.GolangCafe.URL == "" {
		c.Sources.GolangCafe.URL = defaults.Sources.GolangCafe.URL
	}
	if c.Sources.GolangBridge.URL == "" {
		c.Sources.GolangBridge.URL = defaults.Sources.GolangBridge.URL
	}
	if c.Sources.GolangBridge.BaseURL == "" {
		c.Sources.GolangBridge.BaseURL = defaults.Sources.GolangBridge.BaseURL
	}
	if c.Sources.GolangBridge.MaxPages == 0 {
		c.Sources.GolangBridge.MaxPages = defaults.Sources.GolangBridge.MaxPages
	}
	if len(c.Filters) == 0 {
		c.Filters = defaults.Filters
	}
	return c
}

func (c AppConfig) RunTimeoutDuration() time.Duration {
	return parseDuration(c.RunTimeout, 2*time.Minute)
}

func (c AppConfig) ShutdownTimeoutDuration() time.Duration {
	return parseDuration(c.ShutdownTimeout, 10*time.Second)
}

func (c CrawlerConfig) TimeoutDuration() time.Duration {
	return parseDuration(c.Timeout, 20*time.Second)
}

func (c CrawlerConfig) DelayDuration() time.Duration {
	return parseDuration(c.Delay, 2*time.Second)
}

func parseDuration(value string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return d
}

package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/local/go-vacansy-parser/internal/config"
	"github.com/local/go-vacansy-parser/internal/filter"
	"github.com/local/go-vacansy-parser/internal/notifier"
	"github.com/local/go-vacansy-parser/internal/pipeline"
	"github.com/local/go-vacansy-parser/internal/scheduler"
	"github.com/local/go-vacansy-parser/internal/source"
	"github.com/local/go-vacansy-parser/internal/storage"
)

type App struct {
	cfg    config.Config
	store  *storage.PostgresStore
	runner *pipeline.Runner
	logger *slog.Logger
}

func New(cfg config.Config, logger *slog.Logger) (*App, error) {
	store, err := storage.NewPostgres(context.Background(), cfg.Database.URL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	httpClient := source.NewHTTPClient(source.HTTPClientConfig{
		UserAgent:  cfg.Crawler.UserAgent,
		Timeout:    cfg.Crawler.TimeoutDuration(),
		Delay:      cfg.Crawler.DelayDuration(),
		MaxRetries: cfg.Crawler.MaxRetries,
		Logger:     logger,
	})

	sources := source.BuildSources(cfg.Sources, httpClient, logger)
	filters := filter.Build(cfg.Filters)

	sender, err := notifier.NewTelegram(notifier.TelegramConfig{
		Enabled:               cfg.Telegram.Enabled,
		BotToken:              cfg.Telegram.BotToken,
		ChatID:                cfg.Telegram.ChatID,
		APIEndpoint:           cfg.Telegram.APIEndpoint,
		DisableWebPagePreview: cfg.Telegram.DisableWebPagePreview,
		MaxRetries:            cfg.Telegram.MaxRetries,
	}, logger)
	if err != nil {
		store.Close()
		return nil, fmt.Errorf("init telegram notifier: %w", err)
	}

	return &App{
		cfg:   cfg,
		store: store,
		runner: pipeline.NewRunner(pipeline.RunnerConfig{
			Sources:  sources,
			Filters:  filters,
			Store:    store,
			Notifier: sender,
			ChatID:   cfg.Telegram.ChatID,
			Logger:   logger,
		}),
		logger: logger,
	}, nil
}

func (a *App) Serve(ctx context.Context) error {
	if a.cfg.App.RunOnStart {
		go func() {
			runCtx, cancel := context.WithTimeout(ctx, a.cfg.App.RunTimeoutDuration())
			defer cancel()
			if err := a.runner.Run(runCtx); err != nil {
				a.logger.Error("initial run failed", "err", err)
			}
		}()
	}

	s := scheduler.New(a.cfg.App.Schedule, a.runner, a.logger)
	return s.Start(ctx)
}

func (a *App) RunOnce(ctx context.Context) error {
	return a.runner.Run(ctx)
}

func (a *App) Healthcheck(ctx context.Context) error {
	return a.store.Ping(ctx)
}

func (a *App) Close() {
	done := make(chan struct{})
	go func() {
		a.store.Close()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(a.cfg.App.ShutdownTimeoutDuration()):
		a.logger.Warn("shutdown timed out")
	}
}

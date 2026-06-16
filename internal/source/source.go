package source

import (
	"context"
	"log/slog"

	"github.com/local/go-vacansy-parser/internal/config"
	"github.com/local/go-vacansy-parser/internal/domain"
)

const (
	NameGolangCafe   = "golang_cafe"
	NameGolangBridge = "golang_bridge"
)

type Source interface {
	Name() string
	Fetch(ctx context.Context) ([]domain.Job, error)
}

func BuildSources(cfg config.SourcesConfig, client *HTTPClient, logger *slog.Logger) []Source {
	sources := make([]Source, 0, 2)
	if cfg.GolangCafe.Enabled {
		sources = append(sources, NewGolangCafe(cfg.GolangCafe.URL, client, logger))
	}
	if cfg.GolangBridge.Enabled {
		sources = append(sources, NewGolangBridge(GolangBridgeConfig{
			URL:      cfg.GolangBridge.URL,
			BaseURL:  cfg.GolangBridge.BaseURL,
			MaxPages: cfg.GolangBridge.MaxPages,
		}, client, logger))
	}
	return sources
}

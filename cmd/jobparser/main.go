package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/local/go-vacansy-parser/internal/app"
	"github.com/local/go-vacansy-parser/internal/config"
	"github.com/local/go-vacansy-parser/internal/migrations"
)

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 2 {
		printUsage(args[0])
		return errors.New("command is required")
	}

	switch args[1] {
	case "serve":
		return runServe(args[2:])
	case "run-once":
		return runOnce(args[2:])
	case "migrate":
		return runMigrate(args[2:])
	case "healthcheck":
		return runHealthcheck(args[2:])
	default:
		printUsage(args[0])
		return fmt.Errorf("unknown command %q", args[1])
	}
}

func printUsage(bin string) {
	fmt.Fprintf(os.Stderr, "Usage: %s <serve|run-once|migrate|healthcheck> [-config config.yaml]\n", bin)
}

func commonConfig(args []string) (config.Config, error) {
	fs := flag.NewFlagSet("jobparser", flag.ContinueOnError)
	path := fs.String("config", "config.yaml", "path to YAML config")
	if err := fs.Parse(args); err != nil {
		return config.Config{}, err
	}
	return config.Load(*path)
}

func runServe(args []string) error {
	cfg, err := commonConfig(args)
	if err != nil {
		return err
	}
	logger := newLogger(cfg.App.LogLevel)
	application, err := app.New(cfg, logger)
	if err != nil {
		return err
	}
	defer application.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return application.Serve(ctx)
}

func runOnce(args []string) error {
	cfg, err := commonConfig(args)
	if err != nil {
		return err
	}
	logger := newLogger(cfg.App.LogLevel)
	application, err := app.New(cfg, logger)
	if err != nil {
		return err
	}
	defer application.Close()

	ctx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeoutDuration())
	defer cancel()
	return application.RunOnce(ctx)
}

func runMigrate(args []string) error {
	cfg, err := commonConfig(args)
	if err != nil {
		return err
	}
	return migrations.Up(cfg.Database.URL, cfg.Migrations.Path)
}

func runHealthcheck(args []string) error {
	cfg, err := commonConfig(args)
	if err != nil {
		return err
	}
	logger := newLogger(cfg.App.LogLevel)
	application, err := app.New(cfg, logger)
	if err != nil {
		return err
	}
	defer application.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return application.Healthcheck(ctx)
}

func newLogger(level string) *slog.Logger {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel}))
}

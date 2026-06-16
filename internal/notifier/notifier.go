package notifier

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/local/go-vacansy-parser/internal/domain"
)

type Notifier interface {
	Enabled() bool
	Notify(ctx context.Context, job domain.Job, filterName string) error
}

type TelegramConfig struct {
	Enabled               bool
	BotToken              string
	ChatID                int64
	APIEndpoint           string
	DisableWebPagePreview bool
	MaxRetries            int
}

type Telegram struct {
	enabled               bool
	chatID                int64
	disableWebPagePreview bool
	maxRetries            int
	bot                   *tgbotapi.BotAPI
	logger                *slog.Logger
}

func NewTelegram(cfg TelegramConfig, logger *slog.Logger) (Notifier, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if !cfg.Enabled {
		return Noop{}, nil
	}
	if cfg.BotToken == "" {
		return nil, fmt.Errorf("telegram bot token is required when telegram.enabled=true")
	}
	if cfg.ChatID == 0 {
		return nil, fmt.Errorf("telegram chat_id is required when telegram.enabled=true")
	}
	if cfg.APIEndpoint == "" {
		cfg.APIEndpoint = tgbotapi.APIEndpoint
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}

	bot, err := tgbotapi.NewBotAPIWithAPIEndpoint(cfg.BotToken, cfg.APIEndpoint)
	if err != nil {
		return nil, err
	}

	return &Telegram{
		enabled:               true,
		chatID:                cfg.ChatID,
		disableWebPagePreview: cfg.DisableWebPagePreview,
		maxRetries:            cfg.MaxRetries,
		bot:                   bot,
		logger:                logger,
	}, nil
}

func (t *Telegram) Enabled() bool {
	return t.enabled
}

func (t *Telegram) Notify(ctx context.Context, job domain.Job, filterName string) error {
	msg := tgbotapi.NewMessage(t.chatID, FormatMessage(job, filterName))
	msg.ParseMode = "HTML"
	msg.DisableWebPagePreview = t.disableWebPagePreview

	var lastErr error
	for attempt := 0; attempt <= t.maxRetries; attempt++ {
		_, err := t.bot.Send(msg)
		if err == nil {
			return nil
		}
		lastErr = err
		if attempt == t.maxRetries {
			break
		}
		sleep := time.Duration(attempt+1) * time.Second
		t.logger.Warn("telegram send failed, retrying", "job_id", job.ID, "attempt", attempt+1, "sleep", sleep, "err", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(sleep):
		}
	}
	return lastErr
}

type Noop struct{}

func (Noop) Enabled() bool {
	return false
}

func (Noop) Notify(context.Context, domain.Job, string) error {
	return nil
}

func FormatMessage(job domain.Job, filterName string) string {
	lines := []string{
		"<b>" + html.EscapeString(job.Title) + "</b>",
	}
	if job.Company != "" {
		lines = append(lines, html.EscapeString(job.Company))
	}
	if job.Location != "" {
		lines = append(lines, html.EscapeString(job.Location))
	} else if job.Remote {
		lines = append(lines, "Remote")
	}
	if salary := formatSalary(job); salary != "" {
		lines = append(lines, html.EscapeString(salary))
	}
	lines = append(lines, "Source: "+html.EscapeString(job.Source))
	if filterName != "" {
		lines = append(lines, "Filter: "+html.EscapeString(filterName))
	}
	if job.URL != "" {
		lines = append(lines, `<a href="`+html.EscapeString(job.URL)+`">Open vacancy</a>`)
	}
	return strings.Join(lines, "\n")
}

func formatSalary(job domain.Job) string {
	if job.SalaryMin == nil && job.SalaryMax == nil {
		return ""
	}

	prefix := job.SalaryCurrency
	if prefix == "" {
		prefix = "salary"
	}
	if job.SalaryMin != nil && job.SalaryMax != nil {
		return fmt.Sprintf("%s %d - %d", prefix, *job.SalaryMin, *job.SalaryMax)
	}
	if job.SalaryMin != nil {
		return fmt.Sprintf("%s from %d", prefix, *job.SalaryMin)
	}
	return fmt.Sprintf("%s up to %d", prefix, *job.SalaryMax)
}

# Go Vacancy Parser

[English](#english) | [Русский](#russian)

## English

Dockerized Go service for collecting Go job postings from `golang.cafe` and `golangbridge.org`, filtering them, storing them in Postgres, and sending new matching vacancies to Telegram.

### Features

- Sources:
  - `golang.cafe` via HTML parsing.
  - `golangbridge.org` via the Discourse JSON API.
- Unified vacancy model: source, external ID, title, company, location, remote flag, salary, tags, URL, posted date, and raw hash.
- Postgres storage with deduplication by `(source, external_id)`.
- Filters: include/exclude keywords, locations, remote only, minimum salary, and allowed sources.
- Telegram alerts only for vacancies that have not been sent before.
- Commands: `serve`, `run-once`, `migrate`, `healthcheck`.

### Quick Start

1. Install Docker Desktop.
2. Create `.env` from `.env.example`.
3. Enable Telegram if needed:

```env
JOBPARSER_TELEGRAM__ENABLED=true
JOBPARSER_TELEGRAM__BOT_TOKEN=123456:token
JOBPARSER_TELEGRAM__CHAT_ID=123456789
```

4. Start Postgres and apply migrations:

```bash
docker compose up -d postgres
docker compose run --rm app migrate -config /app/config.yaml
```

5. Start the service:

```bash
docker compose up --build app
```

### Local Run Without Docker

You need a running Postgres instance and Go `1.26.x`.

```bash
cp config.example.yaml config.yaml
go mod download
go run ./cmd/jobparser migrate -config config.yaml
go run ./cmd/jobparser run-once -config config.yaml
go run ./cmd/jobparser serve -config config.yaml
```

### Configuration

Main file: `config.example.yaml`. For local setup, copy it to `config.yaml`.

Any setting can be overridden through environment variables with the `JOBPARSER_` prefix. Use double underscores for nested keys:

```bash
JOBPARSER_DATABASE__URL=postgres://jobparser:jobparser@localhost:5432/jobparser?sslmode=disable
JOBPARSER_TELEGRAM__ENABLED=true
```

### Adding a New Source

1. Add an adapter in `internal/source`.
2. Implement the interface:

```go
type Source interface {
    Name() string
    Fetch(ctx context.Context) ([]domain.Job, error)
}
```

3. Return vacancies as `domain.Job`.
4. Register the source in `source.BuildSources`.
5. Add parser fixture tests.

### Tests

```bash
go test ./...
```

The Postgres integration test runs only when `TEST_DATABASE_URL` is set.

### Polite Crawling

The service uses a custom User-Agent, request timeouts, retry with backoff, per-host request delay, and basic `robots.txt` checks.

## Russian

Docker-сервис на Go для сбора Go-вакансий из `golang.cafe` и `golangbridge.org`, фильтрации, сохранения в Postgres и отправки новых совпадений в Telegram.

### Возможности

- Источники:
  - `golang.cafe` через HTML-парсинг.
  - `golangbridge.org` через Discourse JSON API.
- Единая модель вакансии: source, external ID, title, company, location, remote, salary, tags, URL, posted date, raw hash.
- Postgres-хранилище с дедупликацией по `(source, external_id)`.
- Фильтры: include/exclude keywords, locations, remote only, minimum salary, allowed sources.
- Telegram-алерты только для еще не отправленных вакансий.
- Команды: `serve`, `run-once`, `migrate`, `healthcheck`.

### Быстрый Старт

1. Установить Docker Desktop.
2. Создать `.env` на основе `.env.example`.
3. Включить Telegram при необходимости:

```env
JOBPARSER_TELEGRAM__ENABLED=true
JOBPARSER_TELEGRAM__BOT_TOKEN=123456:token
JOBPARSER_TELEGRAM__CHAT_ID=123456789
```

4. Запустить Postgres и миграции:

```bash
docker compose up -d postgres
docker compose run --rm app migrate -config /app/config.yaml
```

5. Запустить сервис:

```bash
docker compose up --build app
```

### Локальный Запуск Без Docker

Нужен доступный Postgres и Go `1.26.x`.

```bash
cp config.example.yaml config.yaml
go mod download
go run ./cmd/jobparser migrate -config config.yaml
go run ./cmd/jobparser run-once -config config.yaml
go run ./cmd/jobparser serve -config config.yaml
```

### Конфигурация

Основной файл: `config.example.yaml`. Для локальной настройки скопируй его в `config.yaml`.

Любой параметр можно переопределить через env с префиксом `JOBPARSER_`; вложенность задается двойным подчеркиванием:

```bash
JOBPARSER_DATABASE__URL=postgres://jobparser:jobparser@localhost:5432/jobparser?sslmode=disable
JOBPARSER_TELEGRAM__ENABLED=true
```

### Добавление Нового Источника

1. Добавить adapter в `internal/source`.
2. Реализовать интерфейс:

```go
type Source interface {
    Name() string
    Fetch(ctx context.Context) ([]domain.Job, error)
}
```

3. Вернуть вакансии в доменной модели `domain.Job`.
4. Подключить источник в `source.BuildSources`.
5. Добавить fixture-тест парсера.

### Тесты

```bash
go test ./...
```

Интеграционный тест Postgres запускается только если задан `TEST_DATABASE_URL`.

### Этичный Crawling

Сервис использует User-Agent, таймауты, retry с backoff, задержку между запросами к одному host и базовую проверку `robots.txt`.

CREATE TABLE IF NOT EXISTS jobs (
    id BIGSERIAL PRIMARY KEY,
    source TEXT NOT NULL,
    external_id TEXT NOT NULL,
    title TEXT NOT NULL,
    company TEXT NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    remote BOOLEAN NOT NULL DEFAULT false,
    salary_min INTEGER,
    salary_max INTEGER,
    salary_currency TEXT NOT NULL DEFAULT '',
    tags TEXT[] NOT NULL DEFAULT '{}',
    url TEXT NOT NULL,
    posted_at TIMESTAMPTZ,
    raw_text TEXT NOT NULL DEFAULT '',
    raw_hash TEXT NOT NULL,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT jobs_source_external_id_key UNIQUE (source, external_id)
);

CREATE INDEX IF NOT EXISTS jobs_source_idx ON jobs (source);
CREATE INDEX IF NOT EXISTS jobs_posted_at_idx ON jobs (posted_at);
CREATE INDEX IF NOT EXISTS jobs_raw_hash_idx ON jobs (raw_hash);
CREATE UNIQUE INDEX IF NOT EXISTS jobs_source_url_key ON jobs (source, url);

CREATE TABLE IF NOT EXISTS source_runs (
    id BIGSERIAL PRIMARY KEY,
    source TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL,
    jobs_found INTEGER NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS source_runs_source_started_at_idx ON source_runs (source, started_at DESC);

CREATE TABLE IF NOT EXISTS alert_logs (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    filter_name TEXT NOT NULL,
    job_id BIGINT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT alert_logs_chat_filter_job_key UNIQUE (chat_id, filter_name, job_id)
);

CREATE INDEX IF NOT EXISTS alert_logs_chat_sent_at_idx ON alert_logs (chat_id, sent_at DESC);


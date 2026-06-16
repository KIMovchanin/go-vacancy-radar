-- name: ListJobs :many
SELECT
    id, source, external_id, title, company, location, remote,
    salary_min, salary_max, salary_currency, tags, url,
    posted_at, raw_text, raw_hash, fetched_at, created_at, updated_at
FROM jobs
ORDER BY fetched_at DESC
LIMIT $1;


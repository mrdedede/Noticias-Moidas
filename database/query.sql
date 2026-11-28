-- name: GetOutlet :one
SELECT outlet FROM articles
WHERE link = ? LIMIT 1;

-- name: GetTitle :one
SELECT title FROM articles
WHERE link = ? LIMIT 1;

-- name: GetDescription :one
SELECT description FROM articles
WHERE link = ? LIMIT 1;

-- name: GetPublished :one
SELECT published FROM articles
WHERE link = ? LIMIT 1;

-- name: GetFetchDate :one
SELECT fetched_at FROM articles
WHERE link = ? LIMIT 1;

-- name: CreateArticle :one
INSERT INTO articles (link, outlet, title, description, published, fetched_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateDescription :exec
UPDATE articles SET
description = ?,
fetched_at = ?
WHERE link = ?;

-- name: DeleteArticle :exec
DELETE FROM articles
WHERE link = ?;

-- name: ArticleExists :one
SELECT EXISTS (SELECT 1 FROM articles WHERE link = ?);

-- name: GetContentHash :one
SELECT content_hash FROM articles
WHERE link = ? LIMIT 1;

-- name: UpdateArticleContent :exec
UPDATE articles SET
title = ?,
description = ?,
content_hash = ?,
fetched_at = ?
WHERE link = ?;

-- name: ListEventsInWindow :many
SELECT * FROM events
WHERE last_seen BETWEEN ? AND ?;

-- name: CreateEvent :one
INSERT INTO events (id, title, first_seen, last_seen)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: UpdateEventLastSeen :exec
UPDATE events SET last_seen = ?
WHERE id = ?;

-- name: CreateArticleEvent :one
INSERT INTO article_events (article_link, event_id, score, matcher_version, cutoff_version)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: ListEventMembers :many
SELECT a.link, a.title, a.description, a.published
FROM article_events ae
JOIN articles a ON a.link = ae.article_link
WHERE ae.event_id = ?
ORDER BY a.published
LIMIT ?;

-- name: CreateDfVersion :one
INSERT INTO df_versions (version, window_start, window_end, article_count, cutoff_pct, computed_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetLatestDfVersion :one
SELECT * FROM df_versions
ORDER BY version DESC
LIMIT 1;

-- name: CreateWeakToken :exec
INSERT INTO weak_tokens (version, token)
VALUES (?, ?);

-- name: ListWeakTokens :many
SELECT token FROM weak_tokens
WHERE version = ?;
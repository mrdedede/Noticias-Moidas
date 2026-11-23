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
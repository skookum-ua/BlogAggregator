-- name: CreateFeed :one
INSERT INTO feed (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;
-- name: GetUrl :one
SELECT * FROM feed WHERE url = $1;
-- name: GetFeed :many
SELECT
feed.name,
feed.url,
users.name AS username
FROM feed
JOIN users ON feed.user_id = users.id;

-- name: GetFeedIdByUrl :one
SELECT id FROM feed WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feed
SET last_fetched_at= NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT * FROM feed ORDER BY updated_at ASC NULLS FIRST LIMIT 1;
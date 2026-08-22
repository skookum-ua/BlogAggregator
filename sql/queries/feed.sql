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
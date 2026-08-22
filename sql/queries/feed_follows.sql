-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
    )
    RETURNING *
)
SELECT
    inserted_feed_follow.*,
    feed.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feed ON feed.id = inserted_feed_follow.feed_id
INNER JOIN users ON users.id = inserted_feed_follow.user_id
;
-- name: GetFeedFollowsForUser :many
SELECT 
    feed_follows.id AS follow_id, 
    feed_follows.user_id,
    feed_follows.feed_id,
    feed.name AS feed_name,       
    feed.url AS feed_url,         
    users.name AS user_name
FROM feed_follows 
JOIN feed ON feed_follows.feed_id = feed.id
JOIN users ON feed_follows.user_id = users.id
WHERE feed_follows.user_id = $1
;

-- name: Unfollow :exec

DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;


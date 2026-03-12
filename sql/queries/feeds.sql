-- name: CreateFeed :one
INSERT INTO feeds (
id,
created_at,
updated_at,
name,
url,
user_id
)
VALUES (
  $1,
  $2,
  $3,
  $4,
  $5,
  $6
)
RETURNING *;

-- name: DropFeeds :exec
DELETE FROM feeds;

-- name: GetFeeds :many
SELECT
  feeds.id,
  feeds.created_at,
  feeds.updated_at,
  feeds.name,
  feeds.url,
  users.name as "username"
FROM feeds
LEFT JOIN users ON feeds.user_id = users.id;

-- name: GetFeed :one
SELECT * FROM feeds WHERE url = $1;

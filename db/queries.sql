-- name: CreateUser :one
INSERT INTO users (username, password_hash)
VALUES ($1, $2)
    RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1 LIMIT 1;

-- name: CreateImage :one
INSERT INTO images (
    user_id, filename, filepath
) VALUES (
             $1, $2, $3
         )
    RETURNING id, user_id, filename, filepath, created_at;

-- name: GetImage :one
SELECT * FROM images
WHERE id = $1 AND user_id = $2;

-- name: ListImages :many
SELECT * FROM images
WHERE user_id = $1
ORDER BY id DESC
    LIMIT $2 OFFSET $3;

-- name: DeleteImage :exec
DELETE FROM images
WHERE id = $1 AND user_id = $2;
-- name: ListUsers :many
SELECT u.id, u.id_level, u.username, u.tanggal_buat, l.nama_level
FROM users u
LEFT JOIN level l ON u.id_level = l.id_level
ORDER BY u.id;

-- name: GetUser :one
SELECT id, id_level, username, password, tanggal_buat
FROM users WHERE id = ?;

-- name: GetUserByUsername :one
SELECT id, id_level, username, password, tanggal_buat
FROM users WHERE username = ?;

-- name: CreateUser :execresult
INSERT INTO users (id_level, username, password) VALUES (?, ?, ?);

-- name: UpdateUser :exec
UPDATE users SET id_level = ?, username = ? WHERE id = ?;

-- name: UpdateUserPassword :exec
UPDATE users SET password = ? WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = ?;

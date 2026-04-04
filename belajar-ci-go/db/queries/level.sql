-- name: ListLevels :many
SELECT id_level, nama_level FROM level ORDER BY id_level;

-- name: GetLevel :one
SELECT id_level, nama_level FROM level WHERE id_level = ?;

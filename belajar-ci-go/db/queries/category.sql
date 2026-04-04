-- name: ListCategories :many
SELECT id_kategori, nama_kategori FROM kategori ORDER BY id_kategori;

-- name: GetCategory :one
SELECT id_kategori, nama_kategori FROM kategori WHERE id_kategori = ?;

-- name: CreateCategory :execresult
INSERT INTO kategori (nama_kategori) VALUES (?);

-- name: UpdateCategory :exec
UPDATE kategori SET nama_kategori = ? WHERE id_kategori = ?;

-- name: DeleteCategory :exec
DELETE FROM kategori WHERE id_kategori = ?;

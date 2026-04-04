-- name: ListBlogs :many
SELECT id_blog, judul, tipe, gambar, penulis, status, tags, created_at, updated_at
FROM blog ORDER BY id_blog DESC;

-- name: ListPublishedBlogs :many
SELECT id_blog, judul, tipe, gambar, penulis, status, tags, created_at, updated_at
FROM blog WHERE status = 'publish' ORDER BY created_at DESC;

-- name: GetBlog :one
SELECT id_blog, judul, tipe, gambar, penulis, status, tags, created_at, updated_at
FROM blog WHERE id_blog = ?;

-- name: CreateBlog :execresult
INSERT INTO blog (judul, tipe, gambar, penulis, status, tags) VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateBlog :exec
UPDATE blog SET judul = ?, tipe = ?, penulis = ?, status = ?, tags = ? WHERE id_blog = ?;

-- name: UpdateBlogWithImage :exec
UPDATE blog SET judul = ?, tipe = ?, gambar = ?, penulis = ?, status = ?, tags = ? WHERE id_blog = ?;

-- name: DeleteBlog :exec
DELETE FROM blog WHERE id_blog = ?;

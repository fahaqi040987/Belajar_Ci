-- name: ListActiveBanners :many
SELECT id, judul, gambar, link, urutan, is_active, created_at
FROM banners WHERE is_active = TRUE ORDER BY urutan ASC;

-- name: ListAllBanners :many
SELECT id, judul, gambar, link, urutan, is_active, created_at
FROM banners ORDER BY urutan ASC;

-- name: GetBanner :one
SELECT id, judul, gambar, link, urutan, is_active, created_at
FROM banners WHERE id = ?;

-- name: CreateBanner :execresult
INSERT INTO banners (judul, gambar, link, urutan, is_active) VALUES (?, ?, ?, ?, ?);

-- name: UpdateBanner :exec
UPDATE banners SET judul = ?, link = ?, urutan = ?, is_active = ? WHERE id = ?;

-- name: UpdateBannerWithImage :exec
UPDATE banners SET judul = ?, gambar = ?, link = ?, urutan = ?, is_active = ? WHERE id = ?;

-- name: DeleteBanner :exec
DELETE FROM banners WHERE id = ?;

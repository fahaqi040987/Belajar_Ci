-- name: ListProducts :many
SELECT p.id_produk, p.id_kategori, p.nama_produk, p.kode, p.harga,
       p.dimensi, p.warna, p.material, p.keterangan, p.gambar,
       p.stok, p.brand, p.slug, p.rating_avg, p.rating_count, p.sold_count,
       p.created_at, p.updated_at, k.nama_kategori
FROM produk p
LEFT JOIN kategori k ON p.id_kategori = k.id_kategori
ORDER BY p.id_produk DESC;

-- name: ListProductsByCategory :many
SELECT p.id_produk, p.id_kategori, p.nama_produk, p.kode, p.harga,
       p.dimensi, p.warna, p.material, p.keterangan, p.gambar,
       p.stok, p.brand, p.slug, p.rating_avg, p.rating_count, p.sold_count,
       p.created_at, p.updated_at, k.nama_kategori
FROM produk p
LEFT JOIN kategori k ON p.id_kategori = k.id_kategori
WHERE p.id_kategori = ?
ORDER BY p.id_produk DESC;

-- name: GetProduct :one
SELECT id_produk, id_kategori, nama_produk, kode, harga,
       dimensi, warna, material, keterangan, gambar, stok, berat_gram, brand, slug,
       rating_avg, rating_count, sold_count,
       is_flash_sale, flash_sale_price, flash_sale_end,
       created_at, updated_at
FROM produk
WHERE id_produk = ?;

-- name: GetProductBySlug :one
SELECT p.id_produk, p.id_kategori, p.nama_produk, p.kode, p.harga,
       p.dimensi, p.warna, p.material, p.keterangan, p.gambar, p.stok, p.berat_gram, p.brand, p.slug,
       p.rating_avg, p.rating_count, p.sold_count,
       p.is_flash_sale, p.flash_sale_price, p.flash_sale_end,
       p.created_at, p.updated_at, k.nama_kategori
FROM produk p
LEFT JOIN kategori k ON p.id_kategori = k.id_kategori
WHERE p.slug = ?;

-- name: CreateProduct :execresult
INSERT INTO produk (id_kategori, nama_produk, kode, harga, dimensi, warna, material, keterangan, gambar, stok, berat_gram, brand, slug)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateProduct :exec
UPDATE produk
SET id_kategori = ?, nama_produk = ?, kode = ?, harga = ?, dimensi = ?, warna = ?, material = ?, keterangan = ?,
    stok = ?, berat_gram = ?, brand = ?, slug = ?
WHERE id_produk = ?;

-- name: UpdateProductWithImage :exec
UPDATE produk
SET id_kategori = ?, nama_produk = ?, kode = ?, harga = ?, dimensi = ?, warna = ?, material = ?, keterangan = ?, gambar = ?,
    stok = ?, berat_gram = ?, brand = ?, slug = ?
WHERE id_produk = ?;

-- name: DeleteProduct :exec
DELETE FROM produk WHERE id_produk = ?;

-- name: GetProductMainImage :one
SELECT gambar FROM produk WHERE id_produk = ?;

-- name: SearchProducts :many
SELECT p.id_produk, p.nama_produk, p.harga, p.gambar, p.slug,
       p.rating_avg, p.sold_count, p.stok, p.brand,
       k.nama_kategori
FROM produk p
LEFT JOIN kategori k ON p.id_kategori = k.id_kategori
WHERE (sqlc.arg(search_term) = '' OR MATCH(p.nama_produk) AGAINST(sqlc.arg(search_term) IN BOOLEAN MODE))
  AND (sqlc.arg(category_id) = 0 OR p.id_kategori = sqlc.arg(category_id))
  AND (sqlc.arg(min_price) = 0 OR p.harga >= sqlc.arg(min_price))
  AND (sqlc.arg(max_price) = 0 OR p.harga <= sqlc.arg(max_price))
ORDER BY p.id_produk DESC
LIMIT ? OFFSET ?;

-- name: CountSearchProducts :one
SELECT COUNT(*) AS total
FROM produk p
WHERE (sqlc.arg(search_term) = '' OR MATCH(p.nama_produk) AGAINST(sqlc.arg(search_term) IN BOOLEAN MODE))
  AND (sqlc.arg(category_id) = 0 OR p.id_kategori = sqlc.arg(category_id))
  AND (sqlc.arg(min_price) = 0 OR p.harga >= sqlc.arg(min_price))
  AND (sqlc.arg(max_price) = 0 OR p.harga <= sqlc.arg(max_price));

-- name: SearchAutocomplete :many
SELECT id_produk, nama_produk, slug FROM produk
WHERE nama_produk LIKE CONCAT('%', ?, '%')
LIMIT 8;

-- name: ListFlashSaleProducts :many
SELECT id_produk, nama_produk, harga, flash_sale_price, flash_sale_end, gambar, slug, stok, sold_count
FROM produk
WHERE is_flash_sale = TRUE AND flash_sale_end > NOW()
ORDER BY flash_sale_end ASC LIMIT ?;

-- name: ListNewestProducts :many
SELECT id_produk, nama_produk, harga, gambar, slug, rating_avg, sold_count
FROM produk ORDER BY created_at DESC LIMIT ?;

-- name: ListTopSellingProducts :many
SELECT id_produk, nama_produk, harga, gambar, slug, rating_avg, sold_count
FROM produk ORDER BY sold_count DESC LIMIT ?;

-- name: DecrementProductStock :execresult
UPDATE produk SET stok = stok - ? WHERE id_produk = ? AND stok >= ?;

-- name: IncrementProductStock :exec
UPDATE produk SET stok = stok + ? WHERE id_produk = ?;

-- name: UpdateProductRating :exec
UPDATE produk SET rating_avg = ?, rating_count = ? WHERE id_produk = ?;

-- name: IncrementSoldCount :exec
UPDATE produk SET sold_count = sold_count + ? WHERE id_produk = ?;

-- name: UpdateFlashSale :exec
UPDATE produk SET is_flash_sale = ?, flash_sale_price = ?, flash_sale_end = ? WHERE id_produk = ?;

-- name: DecrementSoldCount :exec
UPDATE produk SET sold_count = GREATEST(sold_count - ?, 0) WHERE id_produk = ?;

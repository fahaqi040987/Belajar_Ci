-- name: CreateProductImage :exec
INSERT INTO product_images (id_produk, filename, urutan) VALUES (?, ?, ?);

-- name: ListProductImages :many
SELECT id, id_produk, filename, urutan
FROM product_images WHERE id_produk = ? ORDER BY urutan ASC;

-- name: DeleteProductImage :exec
DELETE FROM product_images WHERE id = ?;

-- name: DeleteProductImagesByProduct :exec
DELETE FROM product_images WHERE id_produk = ?;

-- name: GetProductImage :one
SELECT id, id_produk, filename, urutan
FROM product_images WHERE id = ?;

-- name: AddToCart :exec
INSERT INTO cart_items (customer_id, id_produk, qty)
VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE qty = qty + VALUES(qty);

-- name: GetCartItems :many
SELECT ci.id, ci.customer_id, ci.id_produk, ci.qty,
       p.nama_produk, p.harga, p.gambar, p.stok, p.slug
FROM cart_items ci
JOIN produk p ON ci.id_produk = p.id_produk
WHERE ci.customer_id = ?
ORDER BY ci.created_at DESC;

-- name: UpdateCartQty :exec
UPDATE cart_items SET qty = ? WHERE id = ? AND customer_id = ?;

-- name: RemoveCartItem :exec
DELETE FROM cart_items WHERE id = ? AND customer_id = ?;

-- name: ClearCart :exec
DELETE FROM cart_items WHERE customer_id = ?;

-- name: CountCartItems :one
SELECT COALESCE(SUM(qty), 0) AS total FROM cart_items WHERE customer_id = ?;

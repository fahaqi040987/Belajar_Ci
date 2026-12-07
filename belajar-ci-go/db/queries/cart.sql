-- name: AddToCart :exec
INSERT INTO cart_items (customer_id, id_produk, qty)
VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE qty = qty + VALUES(qty);

-- name: GetCartItems :many
-- harga = harga efektif: flash sale yang masih berlaku menang atas harga normal
SELECT ci.id, ci.customer_id, ci.id_produk, ci.qty,
       p.nama_produk,
       CAST(
           CASE
               WHEN p.is_flash_sale = TRUE
                    AND p.flash_sale_end > NOW()
                    AND p.flash_sale_price IS NOT NULL
               THEN p.flash_sale_price
               ELSE p.harga
           END AS SIGNED
       ) AS harga,
       p.harga AS harga_normal,
       p.gambar, p.stok, p.slug
FROM cart_items ci
JOIN produk p ON ci.id_produk = p.id_produk
WHERE ci.customer_id = ?
ORDER BY ci.created_at DESC;

-- name: GetCartItem :one
SELECT ci.id, ci.id_produk, ci.qty, p.stok
FROM cart_items ci
JOIN produk p ON ci.id_produk = p.id_produk
WHERE ci.id = ? AND ci.customer_id = ?;

-- name: GetCartQtyForProduct :one
SELECT qty FROM cart_items WHERE customer_id = ? AND id_produk = ?;

-- name: UpdateCartQty :exec
UPDATE cart_items SET qty = ? WHERE id = ? AND customer_id = ?;

-- name: RemoveCartItem :exec
DELETE FROM cart_items WHERE id = ? AND customer_id = ?;

-- name: ClearCart :exec
DELETE FROM cart_items WHERE customer_id = ?;

-- name: CountCartItems :one
SELECT COALESCE(SUM(qty), 0) AS total FROM cart_items WHERE customer_id = ?;

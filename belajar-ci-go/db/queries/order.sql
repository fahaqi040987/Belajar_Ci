-- name: CreateOrder :execresult
INSERT INTO orders (order_code, customer_id, address_snapshot, shipping_method, shipping_cost, payment_method, subtotal, discount, total, notes)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreateOrderItem :exec
INSERT INTO order_items (order_id, id_produk, nama_produk, harga, qty, subtotal)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetOrder :one
SELECT * FROM orders WHERE id = ?;

-- name: GetOrderByCode :one
SELECT * FROM orders WHERE order_code = ?;

-- name: ListOrdersByCustomer :many
SELECT id, order_code, customer_id, subtotal, shipping_cost, total, status, created_at, updated_at
FROM orders WHERE customer_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: ListOrdersAdmin :many
SELECT o.id, o.order_code, o.customer_id, c.nama_lengkap, c.email,
       o.total, o.status, o.payment_method, o.created_at
FROM orders o
JOIN customers c ON o.customer_id = c.id
ORDER BY o.created_at DESC LIMIT ? OFFSET ?;

-- name: GetOrderItems :many
SELECT oi.id, oi.order_id, oi.id_produk, oi.nama_produk, oi.harga, oi.qty, oi.subtotal,
       p.gambar, p.slug
FROM order_items oi
LEFT JOIN produk p ON oi.id_produk = p.id_produk
WHERE oi.order_id = ?;

-- name: UpdateOrderStatus :exec
UPDATE orders SET status = ? WHERE id = ?;

-- name: UpdateOrderPaid :exec
UPDATE orders SET status = 'paid', paid_at = NOW() WHERE id = ?;

-- name: UpdateOrderShipped :exec
UPDATE orders SET status = 'shipped', shipped_at = NOW() WHERE id = ?;

-- name: UpdateOrderDelivered :exec
UPDATE orders SET status = 'delivered', delivered_at = NOW() WHERE id = ?;

-- name: CountOrdersByStatus :many
SELECT status, COUNT(*) AS count FROM orders GROUP BY status;

-- name: SetOrderPaymentInfo :exec
UPDATE orders
SET payment_channel = ?, snap_token = ?, snap_redirect_url = ?
WHERE id = ?;

-- name: MarkOrderPaid :execresult
UPDATE orders
SET status = 'paid', paid_at = NOW(), paid_amount = ?
WHERE id = ? AND status = 'pending_payment';

-- name: MarkOrderExpired :execresult
UPDATE orders SET status = 'expired' WHERE id = ? AND status = 'pending_payment';

-- name: MarkOrderCancelled :execresult
UPDATE orders SET status = 'cancelled' WHERE id = ? AND status = 'pending_payment';

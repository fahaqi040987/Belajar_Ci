-- name: CreateReview :exec
INSERT INTO reviews (id_produk, customer_id, order_id, rating, komentar) VALUES (?, ?, ?, ?, ?);

-- name: ListReviewsByProduct :many
SELECT r.id, r.id_produk, r.customer_id, r.order_id, r.rating, r.komentar, r.created_at,
       c.nama_lengkap
FROM reviews r
JOIN customers c ON r.customer_id = c.id
WHERE r.id_produk = ?
ORDER BY r.created_at DESC LIMIT ? OFFSET ?;

-- name: CountReviewsByProduct :one
SELECT COUNT(*) AS total FROM reviews WHERE id_produk = ?;

-- name: GetAverageRating :one
SELECT COALESCE(AVG(rating), 0) AS avg_rating, COUNT(*) AS total
FROM reviews WHERE id_produk = ?;

-- name: HasReviewed :one
SELECT COUNT(*) AS count FROM reviews WHERE customer_id = ? AND id_produk = ? AND order_id = ?;

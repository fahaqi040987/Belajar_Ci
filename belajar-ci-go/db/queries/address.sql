-- name: CreateAddress :execresult
INSERT INTO addresses (customer_id, label, penerima, phone, provinsi, kota, kecamatan, kode_pos, alamat_lengkap, is_default)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAddressesByCustomer :many
SELECT id, customer_id, label, penerima, phone, provinsi, kota, kecamatan, kode_pos, alamat_lengkap, is_default, created_at
FROM addresses WHERE customer_id = ? ORDER BY is_default DESC, id DESC;

-- name: GetAddress :one
SELECT id, customer_id, label, penerima, phone, provinsi, kota, kecamatan, kode_pos, alamat_lengkap, is_default, created_at
FROM addresses WHERE id = ? AND customer_id = ?;

-- name: UpdateAddress :exec
UPDATE addresses SET label = ?, penerima = ?, phone = ?, provinsi = ?, kota = ?, kecamatan = ?, kode_pos = ?, alamat_lengkap = ?
WHERE id = ? AND customer_id = ?;

-- name: DeleteAddress :exec
DELETE FROM addresses WHERE id = ? AND customer_id = ?;

-- name: ClearDefaultAddress :exec
UPDATE addresses SET is_default = FALSE WHERE customer_id = ?;

-- name: SetDefaultAddress :exec
UPDATE addresses SET is_default = TRUE WHERE id = ? AND customer_id = ?;

-- name: GetDefaultAddress :one
SELECT id, customer_id, label, penerima, phone, provinsi, kota, kecamatan, kode_pos, alamat_lengkap, is_default, created_at
FROM addresses WHERE customer_id = ? AND is_default = TRUE LIMIT 1;

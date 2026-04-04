-- name: CreateCustomer :execresult
INSERT INTO customers (email, password, nama_lengkap, phone) VALUES (?, ?, ?, ?);

-- name: GetCustomerByEmail :one
SELECT id, email, password, nama_lengkap, phone, avatar, is_active, created_at, updated_at
FROM customers WHERE email = ?;

-- name: GetCustomerByID :one
SELECT id, email, password, nama_lengkap, phone, avatar, is_active, created_at, updated_at
FROM customers WHERE id = ?;

-- name: UpdateCustomerProfile :exec
UPDATE customers SET nama_lengkap = ?, phone = ? WHERE id = ?;

-- name: UpdateCustomerPassword :exec
UPDATE customers SET password = ? WHERE id = ?;

-- name: ListCustomers :many
SELECT id, email, nama_lengkap, phone, is_active, created_at
FROM customers ORDER BY id DESC;

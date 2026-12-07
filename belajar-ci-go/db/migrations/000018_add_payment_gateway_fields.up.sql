-- Payment gateway (Midtrans Snap) metadata + explicit "expired" order status.

ALTER TABLE orders
    MODIFY COLUMN status ENUM(
        'pending_payment','paid','processing','shipped','delivered','cancelled','refunded','expired'
    ) NOT NULL DEFAULT 'pending_payment';

ALTER TABLE orders
    ADD COLUMN payment_channel VARCHAR(50) DEFAULT NULL AFTER payment_method,
    ADD COLUMN snap_token VARCHAR(100) DEFAULT NULL AFTER payment_channel,
    ADD COLUMN snap_redirect_url TEXT DEFAULT NULL AFTER snap_token,
    ADD COLUMN paid_amount INT DEFAULT NULL AFTER payment_proof,
    ADD INDEX idx_orders_status_created (status, created_at);

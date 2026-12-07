ALTER TABLE orders
    DROP INDEX idx_orders_status_created,
    DROP COLUMN paid_amount,
    DROP COLUMN snap_redirect_url,
    DROP COLUMN snap_token,
    DROP COLUMN payment_channel;

UPDATE orders SET status = 'cancelled' WHERE status = 'expired';

ALTER TABLE orders
    MODIFY COLUMN status ENUM(
        'pending_payment','paid','processing','shipped','delivered','cancelled','refunded'
    ) NOT NULL DEFAULT 'pending_payment';

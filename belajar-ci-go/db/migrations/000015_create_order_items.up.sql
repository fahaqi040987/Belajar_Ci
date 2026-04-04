CREATE TABLE order_items (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT NOT NULL,
    id_produk INT NOT NULL,
    nama_produk VARCHAR(80) NOT NULL,
    harga INT NOT NULL,
    qty INT NOT NULL DEFAULT 1,
    subtotal INT NOT NULL DEFAULT 0,
    CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
    CONSTRAINT fk_order_items_produk FOREIGN KEY (id_produk) REFERENCES produk(id_produk) ON DELETE RESTRICT,
    INDEX idx_order_items_order (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

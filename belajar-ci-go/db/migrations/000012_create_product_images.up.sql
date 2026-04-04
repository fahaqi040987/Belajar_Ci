CREATE TABLE product_images (
    id INT AUTO_INCREMENT PRIMARY KEY,
    id_produk INT NOT NULL,
    filename TEXT NOT NULL,
    urutan INT NOT NULL DEFAULT 0,
    CONSTRAINT fk_product_images_produk FOREIGN KEY (id_produk) REFERENCES produk(id_produk) ON DELETE CASCADE,
    INDEX idx_product_images_produk (id_produk)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE produk (
    id_produk INT AUTO_INCREMENT PRIMARY KEY,
    id_kategori INT NOT NULL,
    nama_produk VARCHAR(80) NOT NULL,
    kode VARCHAR(20) NOT NULL DEFAULT '',
    harga INT NOT NULL DEFAULT 0,
    dimensi VARCHAR(30) NOT NULL DEFAULT '',
    warna VARCHAR(25) NOT NULL DEFAULT '',
    material VARCHAR(25) NOT NULL DEFAULT '',
    keterangan TEXT,
    gambar TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_produk_kategori (id_kategori),
    CONSTRAINT fk_produk_kategori FOREIGN KEY (id_kategori) REFERENCES kategori(id_kategori) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

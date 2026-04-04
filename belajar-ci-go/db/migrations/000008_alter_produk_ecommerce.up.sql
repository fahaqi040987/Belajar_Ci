ALTER TABLE produk
  ADD COLUMN stok INT NOT NULL DEFAULT 0 AFTER keterangan,
  ADD COLUMN berat_gram INT NOT NULL DEFAULT 0 AFTER stok,
  ADD COLUMN brand VARCHAR(50) NOT NULL DEFAULT '' AFTER berat_gram,
  ADD COLUMN slug VARCHAR(100) NOT NULL DEFAULT '' AFTER brand,
  ADD COLUMN rating_avg DECIMAL(2,1) NOT NULL DEFAULT 0.0 AFTER slug,
  ADD COLUMN rating_count INT NOT NULL DEFAULT 0 AFTER rating_avg,
  ADD COLUMN sold_count INT NOT NULL DEFAULT 0 AFTER rating_count,
  ADD COLUMN is_flash_sale BOOLEAN NOT NULL DEFAULT FALSE AFTER sold_count,
  ADD COLUMN flash_sale_price INT DEFAULT NULL AFTER is_flash_sale,
  ADD COLUMN flash_sale_end DATETIME DEFAULT NULL AFTER flash_sale_price,
  ADD FULLTEXT INDEX ft_produk_nama (nama_produk);

-- Generate slug from existing products
UPDATE produk SET slug = CONCAT(LOWER(REPLACE(REPLACE(nama_produk, ' ', '-'), '/', '-')), '-', id_produk) WHERE slug = '';

ALTER TABLE produk ADD UNIQUE INDEX idx_produk_slug (slug);

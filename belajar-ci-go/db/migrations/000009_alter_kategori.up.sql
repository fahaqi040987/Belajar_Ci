ALTER TABLE kategori
  ADD COLUMN slug VARCHAR(60) NOT NULL DEFAULT '' AFTER nama_kategori,
  ADD COLUMN icon VARCHAR(50) NOT NULL DEFAULT '' AFTER slug,
  ADD COLUMN gambar TEXT AFTER icon,
  ADD COLUMN urutan INT NOT NULL DEFAULT 0 AFTER gambar;

UPDATE kategori SET slug = CONCAT(LOWER(REPLACE(REPLACE(nama_kategori, ' ', '-'), '/', '-')), '-', id_kategori) WHERE slug = '';

ALTER TABLE kategori ADD UNIQUE INDEX idx_kategori_slug (slug);

ALTER TABLE kategori
  DROP INDEX idx_kategori_slug,
  DROP COLUMN urutan,
  DROP COLUMN gambar,
  DROP COLUMN icon,
  DROP COLUMN slug;

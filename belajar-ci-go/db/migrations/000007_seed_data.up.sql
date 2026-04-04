-- Seed levels
INSERT INTO level (id_level, nama_level) VALUES (1, 'Administrator');
INSERT INTO level (id_level, nama_level) VALUES (2, 'Admin');

-- Seed admin user (password: "admin123" hashed with bcrypt)
-- password: admin123
INSERT INTO users (id_level, username, password) VALUES (1, 'admin', '$2a$10$tpQBTMd9AtpO2Evjz3dCz.3YMYGcjwY7hYzApG2aEwB/MpdiHFU6K');

-- Seed categories
INSERT INTO kategori (nama_kategori) VALUES ('Car / Truck');
INSERT INTO kategori (nama_kategori) VALUES ('Laptop / Macbook');

-- Seed menus
INSERT INTO menu (nama_menu) VALUES ('HOME');
INSERT INTO menu (nama_menu) VALUES ('ROLE');
INSERT INTO menu (nama_menu) VALUES ('ABOUT');

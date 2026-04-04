CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    id_level INT NOT NULL,
    username VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    tanggal_buat TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_users_level (id_level),
    CONSTRAINT fk_users_level FOREIGN KEY (id_level) REFERENCES level(id_level) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

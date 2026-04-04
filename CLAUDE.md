# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A learning/practice project ("Belajar CI") built on **CodeIgniter 3** (PHP). It implements a product catalog website with an admin panel for managing products (produk), categories (kategori), users, and blog content. Uses MySQL via the `mysqli` driver.

## Running the Project

- Requires PHP 5.6+ and MySQL
- Import the database schema from `db/test.sql` into a MySQL database named `test`
- Database config is in `application/config/database.php` (default: localhost, root, no password, database `test`)
- Serve with PHP's built-in server: `php -S localhost:8000` or place in a web server's document root
- No composer dependencies are required at runtime; `composer.json` exists but only has dev dependencies

## Architecture

**CodeIgniter 3 MVC pattern** — all application code lives under `application/`.

### Controllers
- **Public-facing**: `Home`, `About`, `Blog`, `Contact`, `Product`, `Latihan` — in `application/controllers/`
- **Admin panel**: `application/controllers/admin/` — `Home`, `Login`, `Kategori`, `Produk`, `User`
- Default controller is `Home` (configured in `application/config/routes.php`)

### Models
- `M_front` — front-end product queries (joins produk + kategori)
- `M_produk` — CRUD operations for products, handles file upload to `assets/upload/`
- `M_kategori` — category management
- `M_login` — authentication queries
- `M_user` — user management

### Views
- `application/views/main.php` — front-end layout template
- `application/views/admin/main.php` — admin layout template
- Section views loaded dynamically via data variables (`$tampilanTengah`, `$adminhome`)

### Key Config
- Autoloaded libraries: `database`, `session`
- Autoloaded helper: `url`
- Admin routes use `admin/` prefix (e.g., `admin/login`, `admin/home`, `admin/produk`)

### Database Tables
Defined in `db/test.sql`: `blog`, `kategori`, `produk`, `users`, `level`, `menu`, `latihan_crud`

### Static Assets
Stored in `assets/` — uploaded product images go to `assets/upload/`

## Language

The codebase uses Indonesian naming for variables, methods, and database fields (e.g., `tampilByCar`, `nama_produk`, `tambah_proses`, `keterangan`).

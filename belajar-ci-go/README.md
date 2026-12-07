# belajar-ci-go — E-commerce MVP (Go)

Implementasi ulang platform e-commerce (tema Shopee/Tokopedia) dalam **Go**, menggantikan
aplikasi CodeIgniter 3 di root repo. Server-rendered HTML (HTMX untuk interaksi ringan),
tanpa SPA/build step frontend.

## Stack

| Bagian | Teknologi |
|---|---|
| HTTP | Echo v4 |
| Template | templ (type-safe, auto-escape) |
| Query DB | sqlc (MySQL 8, `database/sql`) |
| Migrasi | golang-migrate |
| Session | gorilla/sessions (cookie, `HttpOnly` + `Secure` opsional) |
| Payment | Midtrans Snap (sandbox/production) |
| Password | bcrypt |

## Quickstart (Docker)

```bash
cd belajar-ci-go
cp .env.example .env
# isi SESSION_SECRET: openssl rand -hex 32
docker compose up --build -d      # mysql + migrate + app
open http://localhost:8800
```

Compose otomatis menjalankan semua migrasi (`migrate` service) sebelum app start.

## Development lokal (tanpa Docker untuk app)

```bash
# 1. MySQL jalan di localhost (atau pakai `docker compose up -d mysql`)
# 2. Set DB_HOST=localhost di .env
make migrate-up        # butuh CLI `migrate`
make dev               # templ generate + go run ./cmd/server
```

Perintah lain:

```bash
make test          # go test ./...
make sqlc-generate # regenerasi db/generated dari db/queries + db/migrations
make templ-generate
```

> Wajib `sqlc generate` setiap kali mengubah `db/queries/*.sql` atau migrasi, dan
> `templ generate` setiap kali mengubah file `.templ` (file `*_templ.go` ikut di-commit).

## Environment variables

Lihat `.env.example`. Yang wajib:

| Var | Keterangan |
|---|---|
| `SESSION_SECRET` | minimal 32 karakter, **wajib** — app menolak start kalau kosong/default |
| `DB_*` | koneksi MySQL |
| `BASE_URL` | dipakai untuk URL `finish` pembayaran |
| `SESSION_COOKIE_SECURE` | `true` bila diakses via HTTPS (wajib saat `APP_ENV=production`) |
| `MIDTRANS_SERVER_KEY` / `MIDTRANS_CLIENT_KEY` | kredensial Snap. Kosong = pembayaran online nonaktif |
| `MIDTRANS_PRODUCTION` | `false` untuk sandbox |

## Alur pembelian

1. Produk → keranjang (`/cart`), qty divalidasi terhadap stok.
2. Checkout (`/checkout`) → pilih alamat + ongkir, lalu `POST /checkout`.
   Handler membuat order dalam satu transaksi DB: harga efektif (flash sale ikut),
   stok didekrementasi dengan syarat `stok >= qty` (anti-oversell), keranjang dikosongkan.
3. `/payment/:order_code` → tombol **Bayar Sekarang** membuka popup Snap.
4. Midtrans memanggil webhook `POST /payment/notification`:
   - signature `SHA512(order_id+status_code+gross_amount+server_key)` diverifikasi,
   - `settlement`/`capture(accept)` → order `paid`,
   - `expire`/`cancel`/`deny` → order `expired`/`cancelled` **dan stok dikembalikan**.

Webhook butuh URL publik, mis. `ngrok http 8800` → set *Payment Notification URL* di
dashboard Midtrans ke `https://<ngrok>/payment/notification`.

## Struktur

```
cmd/server        entrypoint (wiring config, service, handler, router)
internal/config   env + validasi (fail fast)
internal/database koneksi & pool MySQL
internal/handler  HTTP layer (public, customer, admin)
internal/service  business logic (cart, order, product, review, ...)
internal/payment  client Midtrans Snap + verifikasi webhook
internal/middleware auth admin, auth customer, CSRF
db/queries        SQL source untuk sqlc
db/migrations     migrasi (up/down)
db/generated      hasil sqlc — jangan diedit manual
templates         templ: layout, public, customer, admin, components
```

## Test

```bash
go test ./...
```

Saat ini tercakup: verifikasi signature webhook Midtrans, pemetaan status pembayaran,
parsing nominal, dan generator token. Tambahkan unit test untuk service saat mengubah
logika uang/stok.

## Keamanan

- `.env` **tidak** boleh di-commit (sudah masuk `.gitignore`). Kredensial yang pernah
  ter-commit harus dianggap bocor: rotate password DB & `SESSION_SECRET`.
- Semua route yang mengubah data berada di grup CSRF.
- Endpoint webhook berada di luar CSRF dan hanya menerima request dengan signature valid.
- Admin panel memakai session terpisah dari customer.

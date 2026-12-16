# SEPH0RA

SEPH0RA adalah aplikasi e-commerce produk kecantikan yang dikembangkan menggunakan Go, MySQL, HTML, dan Tailwind CSS. Aplikasi ini menyediakan pengalaman berbelanja online mulai dari melihat produk, mengelola keranjang belanja, checkout, memilih metode pembayaran, hingga mengelola pesanan.

## Teknologi yang Digunakan

**Backend**
- Go
- Native `net/http`
- MySQL
- Gorilla Sessions
- Gorilla CSRF
- bcrypt

**Frontend**
- HTML5
- Tailwind CSS
- Vanilla JavaScript

**Development Tools**
- XAMPP
- phpMyAdmin
- Git & GitHub

## Fitur Aplikasi

### Customer

- Registrasi dan login pengguna.
- Melihat daftar produk dan kategori.
- Melihat detail produk.
- Menambahkan produk ke keranjang belanja.
- Mengubah jumlah produk dan menghapus produk dari keranjang.
- Checkout dengan informasi alamat pengiriman.
- Memilih metode pembayaran (Credit Card atau Bank Transfer – Demo).
- Membuat pesanan.
- Melihat riwayat dan detail pesanan.
- Logout.

### Admin

- Login admin dan dashboard yang dilindungi autentikasi.
- Melihat statistik dashboard:
  - Total pengguna.
  - Total administrator.
  - Total customer.
- Melihat daftar pengguna yang terdaftar.
- Mengelola produk:
  - Menambahkan produk.
  - Mengubah informasi produk.
  - Menghapus produk.
- Mengelola pesanan customer.
- Memperbarui status pesanan.

## Security Hardening

Beberapa langkah pengamanan telah diimplementasikan untuk meningkatkan keamanan aplikasi:

1. **Password Hashing** – Menggunakan bcrypt untuk melakukan hashing password agar password tidak disimpan dalam bentuk plaintext.
2. **SQL Injection Prevention** – Menggunakan parameterized queries pada operasi database untuk mencegah SQL injection.
3. **Authentication** – Menggunakan session-based authentication untuk memverifikasi identitas pengguna.
4. **Authorization** – Menggunakan middleware untuk membatasi akses halaman dan endpoint berdasarkan autentikasi serta role pengguna.
5. **Secure Session Cookies** – Menggunakan atribut HttpOnly, Secure (dapat dikonfigurasi), dan SameSite=Lax pada session cookie.
6. **Request Body Size Limit** – Membatasi ukuran request body hingga 1 MB menggunakan `http.MaxBytesReader`.
7. **Security Headers** – Mengimplementasikan X-Content-Type-Options, X-Frame-Options, Referrer-Policy, dan Permissions-Policy.
8. **CSRF Protection** – Menggunakan Gorilla CSRF middleware untuk melindungi request yang mengubah data dengan CSRF token.

Fitur mutasi data pada sisi customer dan admin telah diuji dengan CSRF protection aktif.

## Struktur Proyek

```text
e-commerce/
├── database/
│   └── seph0ra.sql
├── static/
│   ├── css/
│   └── javascript/
├── templates/
├── main.go
├── database.go
├── auth.go
├── middleware.go
├── handlers_users.go
├── handlers_products.go
├── handlers_cart.go
├── handlers_orders.go
├── users.go
├── utils.go
├── seed.go
├── .env.example
├── .gitignore
└── go.mod
```

## Persyaratan

Sebelum menjalankan aplikasi, pastikan perangkat sudah memiliki:

- Go.
- XAMPP (Apache dan MySQL).
- Git.
- Web browser.

## Cara Menjalankan Proyek

### 1. Clone Repository

```bash
git clone https://github.com/sheilatgw/Final-Project-PWEB.git
cd Final-Project-PWEB
```

### 2. Jalankan MySQL

1. Buka XAMPP Control Panel.
2. Jalankan MySQL.
3. Buka phpMyAdmin melalui `http://localhost/phpmyadmin`.

### 3. Buat Database

Buat database baru dengan nama:

```sql
CREATE DATABASE seph0ra;
```

Kemudian import database:

1. Pilih database `seph0ra`.
2. Buka tab **Import**.
3. Pilih file `database/seph0ra.sql`.
4. Klik **Import**.

### 4. Konfigurasi Environment Variables

Salin file `.env.example` menjadi `.env`.

**Windows PowerShell:**

```powershell
Copy-Item .env.example .env
```

Buka file `.env`, kemudian sesuaikan konfigurasinya:

```env
# Database Configuration
DB_DSN=root:@tcp(127.0.0.1:3306)/seph0ra?parseTime=true

# Session Configuration
SESSION_SECRET=your_random_session_secret_at_least_32_bytes

# CSRF Configuration
CSRF_SECRET=your_random_csrf_secret_at_least_32_bytes

# Cookie Configuration
COOKIE_SECURE=false

# Admin Seeding
SEED_ADMIN=false
ADMIN_NAME=Your Admin Name
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=your_strong_admin_password
```

**Catatan:**
- Buat nilai acak sendiri untuk `SESSION_SECRET` dan `CSRF_SECRET`. Masing-masing minimal 32 byte.
- `COOKIE_SECURE=false` digunakan untuk pengembangan lokal melalui HTTP.
- Ubah menjadi `COOKIE_SECURE=true` ketika aplikasi dijalankan melalui HTTPS.
- `SEED_ADMIN=true` digunakan jika ingin menjalankan proses pembuatan akun admin.
- Sesuaikan kredensial admin sebelum mengaktifkan admin seeding.
- Jangan mengunggah file `.env` atau membagikan secret ke repository publik.

### 5. Install Dependencies

Jalankan perintah berikut untuk mengunduh seluruh dependency Go:

```bash
go mod download
```

### 6. Jalankan Aplikasi

```bash
go run .
```

Aplikasi dapat diakses melalui:

```text
http://localhost:8080
```

## Daftar Halaman

| Halaman | Route |
|---|---|
| Beranda | `/` |
| Login | `/login` |
| Registrasi | `/register` |
| Detail Produk | `/products/{id}` |
| Kategori Produk | `/category/{slug}` |
| Keranjang Belanja | `/cart-page` |
| Checkout | `/checkout-page` |
| Pembayaran | `/payment-page` |
| Riwayat Pesanan | `/orders-page` |
| Dashboard Admin | `/admin` |
| Manajemen Produk | `/admin/products-page` |
| Manajemen Pesanan | `/admin/orders-page` |

Beberapa halaman hanya dapat diakses oleh pengguna yang sudah login atau memiliki role administrator.

## Catatan

- Aplikasi menggunakan sistem pembayaran simulasi (demo). Tidak ada transaksi keuangan sungguhan.
- MySQL harus aktif sebelum menjalankan aplikasi.
- Koneksi database dikonfigurasi melalui environment variable `DB_DSN`.
- Aplikasi saat ini dikonfigurasi untuk pengembangan lokal.

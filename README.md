# Product Management System //NEON-NET//

Sebuah aplikasi manajemen produk full-stack dengan tema **cyberpunk/neon** yang keren.  
Backend dibuat dengan **Go (Chi + MongoDB)**, frontend vanilla HTML + Bootstrap 5 + JavaScript, dan di-deploy menggunakan **Docker + Caddy** sebagai reverse proxy + web server.

## Fitur Utama
- Login admin dengan JWT (24 jam)
- CRUD lengkap produk (Create, Read, Update, Delete)
- Dashboard admin responsif dengan tema cyberpunk neon
- Password di-hash menggunakan bcrypt
- Single Page Application (SPA) tanpa framework frontend
- Deployment mudah dengan Docker Compose
- Caddy sebagai reverse proxy + static file server + HTTPS otomatis (opsional)

## Prasyarat
- Docker & Docker Compose (disarankan)
- Atau Go 1.23+ dan Node.js (jika ingin jalankan tanpa Docker)

## Struktur Proyek
```
product-management-system/
├── cmd/
│   └── server/
│       └── main.go              # Entry point aplikasi
├── internal/
│   ├── handlers/                # HTTP handlers (admin & product)
│   ├── models/                  # Struct MongoDB (Admin & Product)
│   ├── repository/              # Interaksi database
│   └── utils/                   # JWT, JWT, bcrypt
├── web/
│   └── static/
│       ├── index.html
│       ├── css/style.css
│       └── js/script.js
├── .env                         # Environment variables (jangan commit!)
├── docker-compose.yml
├── Dockerfile
├── Caddyfile
├── go.mod & go.sum
└── README.md
```

## Instalasi & Menjalankan Secara Lokal (Tanpa Docker)

1. Clone repository
```bash
git clone https://github.com/IshikawaUta/product-management-system.git
cd product-management-system
```

2. Buat file `.env` (contoh ada di root)
```env
MONGO_URI=mongodb+srv://username:password@cluster0.xxxxx.mongodb.net/product_management_db
JWT_SECRET=super-rahasia-jangan-dibocorkan-1234567890abcdef
```

> Ganti `JWT_SECRET` dengan string acak yang kuat!  
> Ganti password MongoDB Anda dengan yang baru (recommended).

3. Jalankan aplikasi
```bash
go run cmd/server/main.go
```
atau dengan file run.sh
```bash
bash run.sh
```
isi file run.sh
```bash
#!bin/bash
export MONGO_URI="mongodb+srv://username:password@cluster0.xxxxx.mongodb.net/product_management_db?retryWrites=true&w=majority"
export JWT_SECRET="super-rahasia-jangan-dibocorkan-1234567890abcdef"
go run cmd/server/main.go
```

4. Buka browser → `http://localhost:7070`

5. **(Hanya sekali!)** Buat admin pertama:
```bash
curl -X POST http://localhost:7070/api/admin/register
```
Default credential:  
**Username:** `admin`  
**Password:** `123456`

> Hapus atau komentari baris register di `main.go` setelah admin dibuat!

6. Login di halaman web dengan credential di atas.

## Deployment dengan Docker (Recommended)

### 1. Siapkan file `.env` (sama seperti di atas)
```env
MONGO_URI=mongodb+srv://username:password@cluster0.xxxxx.mongodb.net/product_management_db
JWT_SECRET=super-rahasia-jangan-dibocorkan-1234567890abcdef
```

### 2. Build & jalankan
```bash
docker compose up --build -d
```

### 3. Akses aplikasi
- HTTP  → http://localhost:8088
- HTTPS → https://localhost:8448 (jika pakai TLS self-signed oleh Caddy)

### 4. (Sekali saja) Buat admin pertama
```bash
curl -X POST http://localhost:8088/api/admin/register
```
Login dengan `admin` / `123456`, kemudian **hapus atau nonaktifkan** endpoint register.

## Endpoint API (untuk testing)

| Method | Endpoint                  | Deskripsi                     | Auth |
|-------|---------------------------|-------------------------------|------|
| POST  | `/api/admin/login`        | Login admin → return JWT      | -    |
| POST  | `/api/admin/register`     | Buat admin pertama (hapus setelah pakai) | - |
| GET   | `/api/products`           | List semua produk             | JWT  |
| POST  | `/api/products`           | Tambah produk                 | JWT  |
| GET   | `/api/products/{id}`             | Detail produk                 | JWT  |
| PUT   | `/api/products/{id}`      | Update produk                 | JWT  |
| DELETE| `/api/products/{id}`      | Hapus produk                  | JWT  |

## Produksi – Rekomendasi Keamanan

1. Ganti semua secret di `.env`  
2 Hapus atau proteksi endpoint `/api/admin/register`  
3 Gunakan domain + konfigurasi Caddy untuk HTTPS otomatis (Let’s Encrypt):

```caddyfile
yourdomain.com {
    reverse_proxy /api/* localhost:7070
    file_server {
        root /web/static
    }
}
```

4 Tambahkan CORS jika frontend di domain lain:
```go
r.Use(cors.Handler(cors.Options{
    AllowedOrigins:   []string{"https://yourdomain.com"},
    AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
    AllowedHeaders:   []string{"Authorization", "Content-Type"},
    AllowCredentials: true,
}))
```

## Troubleshooting Umum

| Masalah                              | Solusi |
|-------------------------------------|--------|
| Tidak bisa connect ke MongoDB       | Cek IP whitelist di MongoDB Atlas → tambahkan `0.0.0.0/0` (atau IP server) |
| Token tidak valid / 401             | Login ulang atau hapus `jwtToken` di Local Storage browser |
| Static file tidak muncul            | Pastikan folder `web/static` ada dan berisi `index.html` |
| Register admin selalu bilang “sudah ada” | Hapus collection `admins` di MongoDB atau hapus endpoint register |

## Kontribusi
Silakan buka issue atau pull request. Tema cyberpunk sangat welcome untuk dipercantik lagi

## Lisensi
MIT © 2025 – Feel free to fork & modifikasi.
---
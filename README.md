# Helpdesk Management System

Sistem Manajemen Tiket Helpdesk Fullstack berbasis Web. Aplikasi ini memungkinkan pengguna (*Client*) untuk membuat tiket pengaduan lengkap dengan lampiran berkas (*attachments*), serta menyediakan panel khusus bagi *Admin/Agent* untuk memproses dan mengelola status tiket.

---

## 📁 Struktur Monorepo

```text
.
├── backend/                        # RESTful API Service (Go / Gin Framework)
│   ├── cmd/
│   │   └── api/
│   │       └── main.go             # Entry point backend
│   ├── internal/
│   │   ├── database/               # DB Driver & Migration Logic
│   │   ├── delivery/http/          # Handlers & Middlewares (Auth, CSRF, CORS)
│   │   ├── domain/                 # Models, Entities, Enums & DTOs
│   │   ├── pkg/storage/            # MinIO S3 Client Integration
│   │   └── repository/             # Data Access Layer (GORM)
│   ├── Dockerfile
│   └── Makefile                    # Migration & Run Shortcuts
├── frontend/                       # User & Admin Interface (Next.js / Vue / React)
│   ├── src/
│   └── Dockerfile
├── docker-compose.yml              # Service Orchestration (App, DB, MinIO)
└── README.md
```


## ✨ Fitur Utama
Autentikasi & Otorisasi: Role-Based Access Control (RBAC) untuk role CLIENT, AGENT, dan ADMIN.

Keamanan: Stateful Session Authentication dengan perlindungan Cookie CSRF Token (XSRF-TOKEN).

Manajemen Tiket Lengkap: Pembuatan tiket dengan kategori, prioritas, deskripsi detail, serta pelampiran berkas (file attachments).

Object Storage (MinIO S3): Penyimpanan berkas lampiran (gambar, GIF, dokumen) terisolasi secara otomatis di MinIO.

Auto Database Migration: Migrasi skema database PostgreSQL berbasis CLI flag (-action=up/down).

## 🛠️ Perintah Migrasi Database (backend/Makefile)
Masuk ke direktori backend/ untuk menjalankan perintah migrasi database:
    
    make migrate-up

Menjalankan migrasi struktur tabel database ke versi terbaru.
    
    make migrate-down

Melakukan rollback / menghapus skema tabel dari database.

## 🚀 Cara Menjalankan Seluruh Sistem. Jalankan Seluruh Container
1.Jalankan backend, frontend, PostgreSQL, dan MinIO secara bersamaan:
  
    podman-compose up -d --build

2.Jalankan Migrasi Database
    
    podman-compose exec backend ./main -action=up

Aplikasi dapat diakses melalui browser di:

Frontend: http://localhost:3000Backend 

API: http://localhost:8080MinIO 

Console: http://localhost:9001

## 🧪 Panduan Pengujian API (cURL)
1.Ambil CSRF Token & Autentikasi Login

Get CSRF Token awal
  
    curl -i -X GET http://localhost:8080/health -c cookies.txt
    CSRF_TOKEN=$(grep "XSRF-TOKEN" cookies.txt | awk '{print $7}')

Login User

    curl -i -X POST http://localhost:8080/api/v1/auth/login \
    -b cookies.txt -c cookies.txt \
    -H "Content-Type: application/json" \
    -H "X-XSRF-TOKEN: $CSRF_TOKEN" \
    -d '{"email":"admin@helpdesk.com", "password":"Password123!"}'

2.Membuat Tiket Baru (Create Ticket)

    CSRF_TOKEN=$(grep "XSRF-TOKEN" cookies.txt | awk '{print $7}')

    curl -i -X POST http://localhost:8080/api/v1/tickets \
    -b cookies.txt -c cookies.txt \
    -H "Content-Type: application/json" \
    -H "X-XSRF-TOKEN: $CSRF_TOKEN" \
    -d '{
        "title": "Gagal Upload Dokumen Laporan",
        "description": "Sistem mengalami error 500 saat mencoba mengunggah berkas laporan bulanan.",
        "priority": "HIGH"
    }'

Pilihan Priority Tiket: LOW, MEDIUM, HIGH, CRITICAL

3.Unggah Berkas Lampiran (Upload Attachment)Gunakan ID tiket (UUID) yang didapatkan dari respon pembuatan tiket:
    CSRF_TOKEN=$(grep "XSRF-TOKEN" cookies.txt | awk '{print $7}')

    curl -i -X POST http://localhost:8080/api/v1/tickets/<TICKET_UUID>/attachments \
    -b cookies.txt -c cookies.txt \
    -H "X-XSRF-TOKEN: $CSRF_TOKEN" \
    -F "file=@/path/to/screenshot-error.gif"

4.Mengubah Status Tiket (Agent / Admin Only)BashCSRF_TOKEN=$(grep "XSRF-TOKEN" cookies.txt | awk '{print $7}')

    curl -i -X PATCH http://localhost:8080/api/v1/admin/tickets/<TICKET_UUID>/status \
    -b cookies.txt -c cookies.txt \
    -H "Content-Type: application/json" \
    -H "X-XSRF-TOKEN: $CSRF_TOKEN" \
    -d '{
        "status": "IN_PROGRESS"
    }'

Pilihan Status Tiket: OPEN, IN_PROGRESS, RESOLVED, CLOSED, REJECTED

## 🔧 Troubleshooting
Jika terjadi kendala mulai ulang semua container agar lebih aman:

    podman-compose down -v
    podman-compose up -d --build

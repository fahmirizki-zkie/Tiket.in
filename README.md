# Tiket.in — Backend REST API

Sistem Backend Manajemen Event dan E-Ticketing Kampus berbasis **Clean Architecture** menggunakan Go (Golang), GoFiber, PostgreSQL, dan Redis.

---

## Tim Pengembang & Pembagian Tugas
- **Fahmi (Git Master):** Setup Fondasi, Routing, Domain Event & Ticket Types, Transactional Outbox + Redis, Swagger Setup, & Docker
- **Fatin:** Domain Autentikasi (JWT/Bcrypt), User Management, & Kategori Event
- **Naura:** Domain Registrasi Tiket, Concurrency Locking (`TxManager`), & Check-in Presensi

---

## Struktur Clean Architecture
Aplikasi mematuhi struktur Clean Architecture tanpa folder terpisah `controller/` atau `handler/` (handler HTTP berada pada method service di `*_service.go`, sedangkan aturan bisnis murni terisolasi di `*_rules.go`):

```text
tiket-in-backend/
├── main.go                       # Entry point aplikasi, worker outbox, & graceful shutdown
├── Dockerfile                    # Multi-stage Docker build untuk service backend
├── docker-compose.yml            # Orkestrasi service app, postgres, dan redis
├── app/
│   ├── model/                    # Layer 1: Entities & DTO Structs
│   ├── repository/               # Layer 3: Database Gateway (PostgreSQL pgxpool & TxManager)
│   └── service/                  # Layer 2 (Use Cases/Rules) & Layer 3 (HTTP Handlers)
├── config/                       # Layer 4: Konfigurasi app, env, logger
├── database/                     # Layer 4: Koneksi PostgreSQL pool & Redis client
├── docs/                         # Dokumentasi OpenAPI / Swagger (hasil generate swag)
├── helper/                       # Presenter (WebResponse), JWT, password, & validator
├── middleware/                   # Layer 4: HTTP Interceptors (JWT Auth, Role RBAC, JSON guard)
├── migrations/                   # Skrip DDL Database Migration (001 - 009)
├── route/                        # Layer 4: Routing HTTP Fiber & Swagger UI
├── tests/                        # Integration tests
└── worker/                       # Background worker (OutboxRelay -> Redis)
```

---

## Skema Basis Data PostgreSQL (`migrations/001` – `009`)
1. `001_create_users.sql` : Tabel `users` (Role: `peserta`, `panitia`, `admin`)
2. `002_create_categories.sql` : Tabel `categories`
3. `003_create_events.sql` : Tabel `events`
4. `004_create_ticket_types.sql` : Tabel `ticket_types` (Constraint `sold <= quota`, unique name per event)
5. `005_create_registrations.sql` : Tabel `registrations` (`ticket_code`, status registrasi)
6. `006_create_attendance.sql` : Tabel `attendances` (Check-in relasi 1:1 dengan registrasi)
7. `007_outbox_and_registration_index.sql` : Tabel `outboxes` & partial unique index `registrations` aktif (`status != 'cancelled'`)
8. `008_event_cancellation.sql` : Kolom `cancellation_reason` & `cancelled_at` pada `events`
9. `009_user_management.sql` : Kolom `updated_at` & index `role` pada `users`

---

## Dokumentasi API & Daftar Endpoint

Dokumentasi interaktif **Swagger UI** tersedia saat `SWAGGER_ENABLED=true` (aktif secara default pada Docker Compose):
- `http://localhost:3000/swagger/index.html`

| No | Method | Endpoint | Hak Akses | Deskripsi |
| :---: | :--- | :--- | :--- | :--- |
| 1 | GET | `/api/v1/health` | Publik | Cek kesehatan server, PostgreSQL, & Redis |
| 2 | POST | `/api/v1/auth/register` | Publik | Pendaftaran akun baru |
| 3 | POST | `/api/v1/auth/login` | Publik | Login & perolehan token JWT |
| 4 | GET | `/api/v1/auth/me` | Semua role | Profil pengguna yang sedang login |
| 5 | PUT | `/api/v1/auth/me` | Semua role | Update nama dan email sendiri |
| 6 | PUT | `/api/v1/auth/me/password` | Semua role | Ganti password sendiri |
| 7 | GET | `/api/v1/users` | Admin | Daftar user (search, filter `role`, pagination) |
| 8 | PUT | `/api/v1/users/:id/role` | Admin | Ubah role user (`peserta`/`panitia`/`admin`) |
| 9 | GET | `/api/v1/categories` | Publik | Daftar seluruh kategori event |
| 10 | POST | `/api/v1/categories` | Admin | Tambah kategori event baru |
| 11 | PUT | `/api/v1/categories/:id` | Admin | Ubah data kategori |
| 12 | DELETE | `/api/v1/categories/:id` | Admin | Hapus kategori |
| 13 | GET | `/api/v1/events` | Publik | Katalog event dengan filter & pagination |
| 14 | GET | `/api/v1/events/:id` | Publik | Detail lengkap event & daftar jenis tiket |
| 15 | POST | `/api/v1/events` | Panitia / Admin | Buat event baru |
| 16 | PUT | `/api/v1/events/:id` | Panitia (Penyelenggara) / Admin | Perbarui data event |
| 17 | PUT | `/api/v1/events/:id/cancel` | Panitia (Penyelenggara) / Admin | Batalkan event beserta alasan pembatalan |
| 18 | POST | `/api/v1/events/:id/tickets` | Panitia (Penyelenggara) / Admin | Tambah jenis tiket (`Early Bird`, `VIP`, dll.) |
| 19 | GET | `/api/v1/events/:id/tickets` | Publik | Daftar tiket & sisa kuota kursi |
| 20 | PUT | `/api/v1/events/:id/tickets/:ticket_id` | Panitia (Penyelenggara) / Admin | Perbarui data jenis tiket |
| 21 | DELETE | `/api/v1/events/:id/tickets/:ticket_id` | Panitia (Penyelenggara) / Admin | Hapus jenis tiket (jika belum terjual) |
| 22 | POST | `/api/v1/registrations` | Peserta | Booking tiket (pessimistic row locking & outbox) |
| 23 | GET | `/api/v1/registrations/me` | Peserta | Riwayat tiket milik peserta yang login |
| 24 | PUT | `/api/v1/registrations/:id/cancel` | Peserta | Batalkan registrasi tiket & kembalikan kuota |
| 25 | POST | `/api/v1/attendances/check-in` | Panitia / Admin | Verifikasi kehadiran & check-in peserta |

---

## Cara Menjalankan Proyek

### Opsi 1: Menjalankan dari Nol dengan Docker Compose (Direkomendasikan)

**Prasyarat:** Docker & Docker Compose.

1. *(Opsional)* Salin `.env.example` menjadi `.env` jika ingin mengisi `ADMIN_EMAIL`/`ADMIN_PASSWORD` (seed admin pertama otomatis saat startup) atau mengatur `JWT_SECRET` kustom:
   ```bash
   cp .env.example .env
   ```
   Tanpa file `.env` sekalipun, `docker compose up --build` tetap bisa berjalan langsung dengan nilai default development.

2. Build dan jalankan seluruh service (`postgres`, `redis`, dan `app`):
   ```bash
   docker compose up --build
   ```
   PostgreSQL akan otomatis mengeksekusi seluruh file migrasi `migrations/001`–`009` pada inisialisasi awal volume.

3. Verifikasi service berjalan:
   - Health check: `http://localhost:3000/api/v1/health` (`postgres: connected`, `redis: connected`)
   - Swagger UI: `http://localhost:3000/swagger/index.html`

4. Menghentikan container (atau reset database dari awal dengan menghapus volume):
   ```bash
   docker compose down
   # atau untuk reset database dan redis dari nol:
   docker compose down -v
   ```

---

### Opsi 2: Menjalankan Secara Lokal (`go run main.go`)

**Prasyarat:** Go 1.26+, PostgreSQL 15+, Redis 7+.

1. Salin file `.env.example` menjadi `.env`, lalu isi kredensial PostgreSQL, Redis, dan JWT Anda (`DB_HOST=localhost`, `REDIS_ADDR=localhost:6379`, `SWAGGER_ENABLED=true`):
   ```bash
   cp .env.example .env
   ```

2. Jalankan PostgreSQL & Redis (bisa lewat Docker untuk DB & Redis saja):
   ```bash
   docker compose up -d postgres redis
   ```
   Jika memakai PostgreSQL lokal sendiri (bukan container di atas), jalankan skrip SQL di folder `migrations/` secara berurutan dari `001` sampai `009`.

3. Jalankan server backend:
   ```bash
   go run main.go
   ```

4. Cek kesehatan server:
   ```bash
   curl http://localhost:3000/api/v1/health
   ```

---

## Menjalankan Unit Testing
```bash
go test -v -shuffle=on ./...
```
*(Integration test di `tests/integration` berjalan otomatis jika environment variable `TEST_DATABASE_URL` diset.)*

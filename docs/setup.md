# Setup Lokal Felino IoT Project Manager

Panduan menjalankan dashboard dan API di komputer lokal.

## 1. Siapkan database Neon

1. Buat database PostgreSQL di Neon.
2. Buka SQL Editor pada project Neon.
3. Salin seluruh isi `database/001_init.sql` dari repository ini, lalu jalankan.
4. Salin connection string Neon. Gunakan connection string pooled jika tersedia.

Jangan commit connection string atau password ke GitHub.

## 2. Jalankan backend Go

Masuk ke folder `backend`:

```bash
cp .env.example .env
```

Isi `DATABASE_URL` di file `.env` dengan connection string Neon. Pastikan juga `PORT` dan `FRONTEND_ORIGIN` sesuai kebutuhan.

Kemudian jalankan:

```bash
go mod tidy
go run ./cmd/api
```

API berjalan di `http://localhost:8080` (jika PORT tidak diubah).

Endpoint utama:
- `GET /health`
- `GET /api/v1/projects`
- `POST /api/v1/projects`
- `GET /api/v1/projects/:id`
- `PUT /api/v1/projects/:id`
- `DELETE /api/v1/projects/:id` atau archive sesuai implementasi backend

## 3. Jalankan frontend

Buka terminal kedua, masuk ke folder `frontend`:

```bash
npm install
cp .env.example .env
```

Isi `VITE_API_BASE_URL=http://localhost:8080/api/v1`, lalu jalankan:

```bash
npm run dev
```

Buka alamat lokal yang ditampilkan Vite, biasanya `http://localhost:5173`.

## 4. Tes alur

1. Pastikan backend aktif dan berhasil terhubung ke Neon.
2. Buka dashboard.
3. Klik **New project**.
4. Isi nama proyek, slug, dan deskripsi.
5. Simpan, lalu pastikan proyek muncul di Project registry.

## Catatan integrasi

Tahap ini adalah fondasi inventaris proyek. Firebase RTDB, sinkronisasi metadata perangkat, dan integrasi GitHub belum aktif pada Phase 1. Jangan masukkan credential Firebase atau GitHub ke frontend; integrasi berikutnya harus dilakukan dari backend dengan secret environment variables.

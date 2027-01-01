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
nano .env
```

Isi `DATABASE_URL` dengan connection string Neon. Backend saat ini membaca environment dari proses shell, belum otomatis membaca file `.env`. Muat variabel sebelum menjalankan server:

```bash
set -a
source .env
set +a
go mod tidy
go run ./cmd/api
```

API berjalan di `http://localhost:8080` (jika PORT tidak diubah).

Endpoint:
- `GET /api/v1/health`
- `GET /api/v1/projects`
- `POST /api/v1/projects`
- `GET /api/v1/projects/:id`
- `PUT /api/v1/projects/:id`
- `POST /api/v1/projects/:id/archive`

Tes health check dengan membuka `http://localhost:8080/api/v1/health`.

## 3. Jalankan frontend

Buka terminal kedua, masuk ke folder `frontend`:

```bash
cp .env.example .env
npm install
npm run dev
```

Nilai default `VITE_API_BASE_URL` adalah `http://localhost:8080/api/v1`. Buka alamat lokal yang ditampilkan Vite, biasanya `http://localhost:5173`.

## 4. Aktifkan modul Devices

Setelah tabel `projects` tersedia, jalankan isi file `database/002_devices.sql` di Neon SQL Editor. File ini membuat tabel perangkat yang terhubung ke proyek.

Setelah migration dijalankan, restart/redeploy backend Go dan frontend. Buka menu **Devices**, klik **Register device**, pilih project, lalu isi nama, Device Key, board type, dan data opsional lainnya.

## 5. Tes alur

1. Pastikan backend aktif dan berhasil terhubung ke Neon.
2. Buka dashboard.
3. Klik **New project**.
4. Isi nama proyek, slug, dan deskripsi.
5. Simpan, lalu pastikan proyek muncul di Project registry.

## Catatan integrasi

Tahap ini adalah fondasi inventaris proyek. Firebase RTDB, sinkronisasi metadata perangkat, dan integrasi GitHub belum aktif pada Phase 1. Jangan masukkan credential Firebase atau GitHub ke frontend; integrasi berikutnya harus dilakukan dari backend dengan secret environment variables.

## 6. Detail perangkat, foto, dan AI Assistant

1. Jalankan migration `database/003_device_photos.sql` setelah migration 002.
2. Foto dari kamera atau galeri dikompresi di browser menjadi JPEG dan disimpan di tabel Neon `device_photos`. Batas upload 3 MB per foto setelah kompresi; galeri menampilkan hingga 30 foto terbaru per device.
3. Untuk AI, tambahkan secret di environment backend:
   - `OPENROUTER_API_KEY`: API key OpenRouter.
   - `OPENROUTER_MODEL`: model OpenRouter yang ingin dipakai, contoh `openai/gpt-4o-mini`.
   - `APP_URL`: URL aplikasi untuk metadata request, opsional.
4. Jangan menaruh API key di variabel frontend berawalan `VITE_` atau di GitHub.
5. Restart/redeploy backend dan frontend. Buka Devices lalu pilih kartu perangkat untuk membuka detail, mengambil foto, dan bertanya kepada AI.

## 7. OpenRouter settings di browser

1. Buka menu AI Settings pada sidebar.
2. Masukkan OpenRouter API key, lalu pilih model dari daftar atau isi Model ID secara manual.
3. Tekan Save settings. Key dan model disimpan pada localStorage browser yang sedang digunakan.
4. Saat mengirim prompt dari Device Detail, frontend mengirim key dan model ke backend melalui request HTTPS. Backend tidak menyimpan key tersebut.
5. Gunakan HTTPS pada deployment. localStorage bukan penyimpanan rahasia: script yang berjalan pada origin aplikasi dapat membacanya. Hindari browser/perangkat bersama dan ekstensi tidak tepercaya.
6. Tombol Clear local settings menghapus key dan model dari browser tersebut.

Environment backend OPENROUTER_API_KEY dan OPENROUTER_MODEL tetap dapat dipakai sebagai fallback jika request tidak menyertakan nilai dari halaman settings.

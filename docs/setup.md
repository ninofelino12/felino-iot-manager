# Setup Lokal Felino IoT Project Manager

Panduan menjalankan dashboard, API, dan firmware heartbeat di komputer lokal.

## 1. Siapkan database Neon

1. Buat database PostgreSQL di Neon.
2. Buka SQL Editor pada project Neon.
3. Jalankan migration secara berurutan: `database/001_init.sql`, `database/002_devices.sql`, `database/003_device_photos.sql`, lalu `database/004_device_heartbeat.sql`, dan `database/005_device_telemetry.sql`.
4. Salin connection string Neon. Gunakan connection string pooled jika tersedia.

Jangan commit connection string atau password ke GitHub.

## 2. Jalankan backend Go

Masuk ke folder `backend`:

```bash
cp .env.example .env
nano .env
set -a
source .env
set +a
go mod tidy
go run ./cmd/api
```

API berjalan di `http://localhost:8080` jika PORT tidak diubah.

## 3. Jalankan frontend

Masuk ke folder `frontend`:

```bash
cp .env.example .env
npm install
npm run dev
```

Nilai default `VITE_API_BASE_URL` adalah `http://localhost:8080/api/v1`.

## 4. Registrasi dan heartbeat perangkat

1. Jalankan seluruh migration sampai 005.
2. Register device dari menu Devices.
3. Salin heartbeat token yang ditampilkan setelah registrasi. Token hanya ditampilkan sekali.
4. Ikuti panduan pada [firmware/heartbeat/README.md](../firmware/heartbeat/README.md).
5. Firmware mengirim HTTP POST ke endpoint heartbeat melalui HTTPS setiap 60 detik.

Heartbeat valid mengubah status menjadi `online` dan memperbarui `last_seen`. Backend menjalankan monitor setiap 30 detik dan mengubah perangkat menjadi `offline` jika tidak ada heartbeat selama 180 detik secara default. Atur `DEVICE_OFFLINE_AFTER_SECONDS` untuk mengubah ambang waktu (minimal 30 detik).

Token adalah kredensial perangkat. Jangan menaruh token, WiFi password, atau file `config.local.h` di repository. File konfigurasi lokal firmware sudah dimasukkan ke `.gitignore`. Gunakan HTTPS dengan CA certificate yang benar, jangan menonaktifkan validasi TLS. Perangkat yang terdaftar sebelum migration 004 belum memiliki token heartbeat.

## 5. Foto dan AI Assistant

- Jalankan migration 003 untuk tabel foto.
- Foto dikompresi di browser dan disimpan pada Neon.
- Untuk AI, konfigurasi `OPENROUTER_API_KEY` dan `OPENROUTER_MODEL` di environment backend, atau gunakan halaman AI Settings.
- localStorage bukan penyimpanan rahasia. Gunakan HTTPS dan hindari browser bersama.

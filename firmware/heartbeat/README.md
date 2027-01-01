# Felino Heartbeat Firmware

Contoh heartbeat untuk ESP32 dan ESP8266.

## Kebutuhan

- Arduino IDE atau PlatformIO
- Board package ESP32 atau ESP8266
- Library **ArduinoJson 7.x**
- API Felino IoT Manager sudah online
- Migration database sampai `004_device_heartbeat.sql` sudah dijalankan

## Setup

1. Register perangkat dari menu **Devices** pada dashboard.
2. Salin heartbeat token yang ditampilkan setelah registrasi. Token hanya ditampilkan sekali.
3. Copy `config.local.example.h` menjadi `config.local.h`.
4. Isi WiFi SSID/password, HTTPS API URL, Device Key, token, firmware version, dan CA certificate yang benar untuk domain API.
5. Buka `heartbeat.ino` di Arduino IDE, pilih board dan port, lalu upload.
6. Buka Serial Monitor pada 115200 baud.

File `config.local.h` sengaja diabaikan Git. Jangan pernah mengunggah file itu atau membagikan token ke repository publik.

## Certificate / HTTPS

Sketch memvalidasi sertifikat TLS. Isi `ROOT_CA` dengan CA certificate yang sesuai dengan sertifikat HTTPS domain API. Jangan menghapus validasi sertifikat atau menggunakan `setInsecure()` pada perangkat produksi. Sertifikat CA dapat berubah ketika hosting atau penerbit sertifikat berganti.

## Perilaku

- Mengirim heartbeat setiap 60 detik.
- Mengirim Device Key, token, firmware version, dan MAC address.
- Mencoba tersambung kembali ketika WiFi terputus.
- HTTP 200 berarti heartbeat diterima.
- HTTP 401 berarti kredensial perangkat salah, token belum terdaftar, atau perangkat sudah retired.
- Backend mengubah perangkat menjadi offline setelah melewati ambang `DEVICE_OFFLINE_AFTER_SECONDS` (default 180 detik).

## Catatan keamanan

Token adalah kredensial perangkat. Simpan secara privat dan gunakan HTTPS. Jika token bocor, buat mekanisme rotasi token sebelum memasang perangkat di lokasi publik.

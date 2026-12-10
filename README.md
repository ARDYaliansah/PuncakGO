# PuncakGo — Sistem Informasi dan Reservasi Wisata Desa Puncak Ratu

Aplikasi web lengkap untuk **Wisata Desa Puncak Ratu** (Desa Tebul Barat, Kec. Pegantenan, Kab. Pamekasan) berbasis dokumen SRS dan Design System Figma di folder `docs/`.

## Tech Stack

- **Backend & Server-Side Rendering**: Go 1.27 (`net/http`, `html/template`) — performa muat halaman utama < 3 detik (**NFR-03**)
- **Database**: SQLite (`modernc.org/sqlite`, mode WAL + Foreign Keys aktif)
- **Design System & Pustaka Komponen UI**: CSS Custom Properties ([tokens.css](web/static/css/tokens.css), [app.css](web/static/css/app.css), [components.css](web/static/css/components.css)), konfigurasi Tailwind ([tailwind.config.ts](tailwind.config.ts)), pustaka TypeScript ([src/components/ui/](src/components/ui/)), dan runtime interaktif ([ui.js](web/static/js/ui.js)) sesuai Figma PuncakGo (WCAG AA >= 4.5:1, Google Fonts `Inter`, basis spasi 4px)
- **Keamanan & RBAC (NFR-04)**: Hash kata sandi `bcrypt` + sesi cookie `HttpOnly` bertanda tangan HMAC-SHA256 memisahkan aktor **Wisatawan** vs **Pengelola Wisata / Pokdarwis**

## Rute Utama

- **Wisatawan (FR-01 – FR-10)**
  - `GET /` — Beranda, profil wisata, harga tiket, katalog fasilitas/UMKM (pencarian & filter kategori), lokasi & embed peta + Google Maps, ulasan & form kirim ulasan, serta tombol floating WhatsApp Business
  - `GET /pesan` & `POST /pesan` — Formulir pemesanan tiket online dengan kalkulasi harga real-time & pembuatan kode booking unik (`PR-2026XXXX`)
  - `GET /pembayaran/{kode}` & `POST /pembayaran/{kode}/konfirmasi` — Instruksi QRIS & E-Wallet (tombol salin), unggah bukti bayar, serta E-Ticket Digital + QR Code SVG (`/api/bookings/{kode}/qr.svg`) & mode cetak
  - `GET /cek-pesanan` — Cek status pesanan & E-Ticket via kode booking atau nomor telepon
  - `GET /ui-kit` — Showcase interaktif seluruh pustaka komponen UI inti Figma PuncakGo
- **Pengelola Wisata & Pokdarwis (NFR-04, FR-11, FR-12)**
  - `GET /admin/login` — Login pengelola terproteksi
  - `GET /admin/pemesanan` — Dashboard manajemen pemesanan, statistik, filter tanggal/status, modal detail + pratinjau bukti bayar, serta perubahan status (`Terkonfirmasi`, `Selesai`, `Dibatalkan`)
  - `GET /admin/konten` — Kelola profil wisata, harga tiket, QRIS/e-wallet, WhatsApp Business, dan CRUD fasilitas, daya tarik & UMKM lokal

## Menjalankan Proyek

```powershell
# 1. Jalankan migrasi & seed database awal
go run ./cmd/seed

# 2. Jalankan server web (default http://127.0.0.1:8080)
go run . serve

# 3. Jalankan seluruh pengujian otomatis (FR-01 s.d. FR-12 & NFR-01..NFR-04)
go test -v ./...
```

## Akun Demo Pengelola (Seed Awal)

| Peran | Username | Email | Kata Sandi |
| --- | --- | --- | --- |
| `PENGELOLA_WISATA` | `pengelola` | `pengelola@puncakratu.id` | `PuncakRatu#2026` |
| `POKDARWIS` | `pokdarwis` | `pokdarwis@puncakratu.id` | `Pokdarwis#2026` |

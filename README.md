# PuncakGo — Sistem Informasi dan Reservasi Wisata Desa Puncak Ratu

Aplikasi web lengkap (`v1.0.0`) untuk **Wisata Desa Puncak Ratu** (Desa Tebul Barat, Kec. Pegantenan, Kab. Pamekasan) berbasis dokumen SRS (`docs/SRS_Puncak_Ratu.docx`) dan Design System + Alur Pengguna Figma lengkap (`docs/figma/01.png`–`13.png`).

## Tech Stack

- **Backend & Server-Side Rendering**: Go 1.27 (`net/http`, `html/template`) — performa muat halaman utama < 3 detik (**NFR-03**)
- **Database**: SQLite (`modernc.org/sqlite`, mode WAL + Foreign Keys aktif, migrasi `001` & `002`)
- **Design System & Pustaka Komponen UI (Figma 01–13)**: CSS Custom Properties ([tokens.css](web/static/css/tokens.css), [app.css](web/static/css/app.css), [components.css](web/static/css/components.css)), konfigurasi Tailwind ([tailwind.config.ts](tailwind.config.ts)), pustaka TypeScript ([src/components/ui/](src/components/ui/)), dan runtime interaktif ([ui.js](web/static/js/ui.js)) dengan kontras WCAG AA >= 4.5:1, tipografi `Inter`, basis spasi 4px, 7 lencana status, 6 resep kartu, sidebar 260px, tabel responsif + paginasi, serta modal 576px / bottom sheet seluler + focus trap.
- **Keamanan & RBAC (NFR-04)**: Hash kata sandi `bcrypt` + sesi cookie `HttpOnly` bertanda tangan HMAC-SHA256 memisahkan aktor **Wisatawan** vs **Pengelola Wisata / Pokdarwis**

## Rute Utama

- **Wisatawan (FR-01 – FR-10, Figma 13.1)**
  - `GET /` — Beranda, profil wisata, harga tiket (`card.harga`), katalog fasilitas/UMKM (`card.fasilitas`, pencarian & filter kategori), lokasi & embed peta + Google Maps, ulasan (`card.ulasan`) & form kirim ulasan, serta tombol floating WhatsApp Business
  - `GET /pesan` & `POST /pesan` — Formulir pemesanan tiket online dengan kalkulasi harga real-time, modal konfirmasi pemesanan (`Periksa Lagi` / `Bayar Sekarang`), dan pembuatan kode booking unik (`PR-2026XXXX`)
  - `GET /pembayaran/{kode}` & `POST /pembayaran/{kode}/konfirmasi` — Instruksi QRIS & E-Wallet, unggah bukti bayar, pemisahan lencana status Pembayaran/Pemesanan/Tiket, cabang **Pembayaran Gagal -> Ulangi Pembayaran**, serta E-Ticket Digital + QR Code SVG (`/api/bookings/{kode}/qr.svg`) & mode cetak
  - `GET /cek-pesanan` — Cek status pesanan & E-Ticket via kode booking atau nomor telepon (tabel desktop & kartu seluler berpasangan)
  - `GET /ui-kit` — Showcase interaktif seluruh pustaka komponen UI & alur pengguna Figma PuncakGo (`05`–`13`)
- **Pengelola Wisata & Pokdarwis (NFR-04, FR-11, FR-12, Figma 10.2, 11, 13.2)**
  - `GET /admin/login` — Login pengelola terproteksi
  - `GET /admin/ringkasan` — Ringkasan dasbor statistik dan pemesanan terbaru (sidebar 260px + breadcrumb)
  - `GET /admin/pemesanan` & `GET /admin/pemesanan/export.csv` — Data pemesanan, seleksi baris, paginasi, pencarian/filter, keadaan kosong, ekspor CSV, modal detail + pratinjau bukti bayar, serta ubah status (`Terkonfirmasi`, `Selesai`, `Pembayaran Gagal`, `Dibatalkan`)
  - `GET /admin/pembayaran` — Data transaksi pembayaran QRIS & e-wallet terpisah dari status tiket
  - `GET /admin/laporan` & `GET /admin/laporan/pengunjung.csv` — Laporan pendapatan & agregasi data pengunjung + ekspor CSV
  - `GET /admin/ulasan` — Moderasi ulasan pengunjung (tayang/sembunyikan/hapus)
  - `GET /admin/konten` — Kelola profil wisata, harga tiket, QRIS/e-wallet, WhatsApp Business, dan CRUD fasilitas, daya tarik & UMKM lokal
  - `GET /admin/pengaturan` — Ringkasan kanal pembayaran resmi dan daftar akun RBAC aktif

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

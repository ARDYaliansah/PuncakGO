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

> **Penting sebelum online**: Segera login dan ubah kata sandi bawaan melalui menu **Pengaturan** (`/admin/pengaturan`), lalu unggah gambar QRIS resmi Pokdarwis dan perbarui nomor rekening/WhatsApp di menu **Informasi Wisata** (`/admin/konten`).

## Deploy Produksi (Web Publik)

PuncakGo dikemas sebagai satu binary Go + SQLite (`CGO_ENABLED=0`) lengkap dengan [Dockerfile](Dockerfile) dan contoh variabel lingkungan di [.env.example](.env.example).

### Variabel Lingkungan

| Variabel | Default Dev | Rekomendasi Produksi | Keterangan |
| --- | --- | --- | --- |
| `APP_ENV` | `development` | `production` | Mengaktifkan validasi ketat `SESSION_SECRET` saat startup |
| `SESSION_SECRET` | fallback dev | string acak >= 32 karakter | Kunci penandatanganan HMAC-SHA256 sesi login |
| `COOKIE_SECURE` | `false` | `true` | Mengaktifkan flag `Secure` pada cookie sesi di balik HTTPS |
| `PORT` / `APP_ADDR` | `127.0.0.1:8080` | `8080` (`PORT`) | Alamat/port HTTP server |
| `DB_PATH` | `data/puncakgo.db` | `/app/data/puncakgo.db` | Lokasi SQLite; unggahan disimpan di folder `uploads/` sebelahnya |

### Jalankan dengan Docker (VPS / Cloud)

```powershell
# 1. Build image produksi
docker build -t puncakgo:1.0.0 .

# 2. Jalankan container dengan volume persisten untuk SQLite & bukti bayar
docker run -d --name puncakgo \
  -p 8080:8080 \
  -e APP_ENV=production \
  -e SESSION_SECRET="ganti-dengan-secret-acak-minimal-32-karakter" \
  -e COOKIE_SECURE=true \
  -v puncakgo_data:/app/data \
  --restart unless-stopped \
  puncakgo:1.0.0
```

Pasang reverse proxy HTTPS (misal **Caddy** atau **Nginx + Certbot**) di depan port `8080`, atau deploy langsung repositori ini ke **Render** menggunakan Blueprint [render.yaml](render.yaml) (`New + -> Blueprint -> ARDYaliansah/PuncakGO`, gratis, region Singapore, `SESSION_SECRET` otomatis dibuat oleh Render). Pada Render Free Tier, sistem berkas kontainer bersifat ephemeral (otomatis migrasi & seed ulang saat restart); untuk persistensi jangka panjang dapat menambahkan Persistent Disk pada `/app/data`.

### Backup Database SQLite

```powershell
# Membuat salinan database yang konsisten (aman saat server berjalan)
go run . backup data/backups/puncakgo-backup.db
```

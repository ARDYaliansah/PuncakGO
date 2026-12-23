# Panduan Pengguna dan Dokumentasi Teknis Aplikasi PuncakGo

**Sistem Informasi dan Reservasi Wisata Desa Puncak Ratu**  
*Dokumen Pendukung Pencatatan Hak Kekayaan Intelektual (HKI) — Program Komputer*

---

## 1. Identitas, Deskripsi, Tujuan, dan Manfaat Aplikasi

### 1.1 Identitas Karya Cipta

| Atribut | Keterangan |
| --- | --- |
| **Nama Aplikasi** | **PuncakGo** — Sistem Informasi dan Reservasi Wisata Desa Puncak Ratu |
| **Jenis Ciptaan** | Program Komputer (Aplikasi Web Full-Stack Responsif) |
| **Objek Implementasi** | Wisata Desa Puncak Ratu, Desa Tebul Barat, Kecamatan Pegantenan, Kabupaten Pamekasan, Jawa Timur 69361 |
| **Versi Perangkat Lunak** | `v1.0.0` (Rilis Lengkap — Progres 100%, Selaras Figma 01–13 & SRS) |
| **Konteks Pengembangan** | Proyek Mata Kuliah Technopreneurship |
| **Tim Pencipta / Pengembang** | 1. Abdullah Ghimbastiar Al-Harisi<br>2. Ardy<br>3. Moh. Rifqi<br>4. Ach. Fahriyanto<br>5. Faiqurrohman<br>6. Supriyandi |
| **Repositori Kode Sumber** | https://github.com/ARDYaliansah/PuncakGO |
| **Bahasa Antarmuka** | Bahasa Indonesia |

### 1.2 Deskripsi Umum Aplikasi

**PuncakGo** adalah aplikasi web sistem informasi destinasi, promosi digital, dan reservasi tiket online yang dirancang khusus untuk **Wisata Desa Puncak Ratu** di Desa Tebul Barat, Kecamatan Pegantenan, Kabupaten Pamekasan. Aplikasi ini dibangun berdasarkan *Software Requirements Specification* (`docs/SRS_Puncak_Ratu.docx`) dan *Design System & Alur Pengguna Figma PuncakGo* lengkap (`docs/figma/01.png`–`13.png`) dengan prinsip aksesibilitas kontras warna WCAG AA ($\ge 4.5:1$), tipografi terstandar (*Inter*), dan desain responsif *mobile-first* maupun desktop.

Aplikasi melayani dua kelompok aktor utama secara terpisah melalui mekanisme *Role-Based Access Control* (RBAC):
1. **Wisatawan** — menelusuri profil destinasi, harga tiket, katalog fasilitas/daya tarik/UMKM lokal, peta lokasi Google Maps, memesan tiket secara online, melihat instruksi pembayaran QRIS/e-wallet, mengunggah bukti pembayaran, memperoleh E-Ticket Digital ber-QR Code, mengecek status pesanan, menghubungi pengelola melalui WhatsApp Business, dan mengirim ulasan kunjungan.
2. **Pengelola Wisata & Pokdarwis (Kelompok Sadar Wisata)** — masuk ke dashboard terproteksi untuk memantau statistik kunjungan, menyaring dan memverifikasi pembayaran tiket masuk, mengubah status reservasi, serta memperbarui profil wisata, harga tiket, kanal pembayaran digital, dan katalog fasilitas/UMKM secara *real-time*.

### 1.3 Latar Belakang dan Tujuan

Berdasarkan validasi model *e-Business* pada Wisata Desa Puncak Ratu, ditemukan lima kendala operasional utama: (1) promosi wisata masih terbatas, (2) informasi tiket dan fasilitas belum terintegrasi, (3) pemesanan masih dilakukan secara manual, (4) pembayaran digital belum optimal, serta (5) belum tersedianya situs web resmi destinasi.

PuncakGo dirancang dengan tujuan:
1. Menyediakan pusat informasi digital terpadu mengenai profil wisata, jam operasional, harga tiket transparan, fasilitas, kuliner, produk UMKM lokal, serta panduan rute lokasi Google Maps.
2. Meningkatkan jangkauan promosi destinasi wisata desa secara digital dan profesional.
3. Mendigitalisasi proses pemesanan tiket masuk wisata dengan penerbitan kode booking unik dan E-Ticket Digital.
4. Menyediakan informasi pembayaran nontunai resmi melalui QRIS dan e-wallet (DANA, OVO, GoPay, ShopeePay) beserta alur konfirmasi dan verifikasi bukti bayar.
5. Membantu Pengelola Wisata dan Pokdarwis mengelola daftar pemesanan serta memperbarui informasi destinasi secara mandiri tanpa ketergantungan pada pengembang.
6. Menyediakan sarana ulasan pelanggan (*rating* 1–5 bintang) untuk membangun kepercayaan calon pengunjung dan evaluasi kualitas layanan.

### 1.4 Manfaat Aplikasi

- **Bagi Wisatawan**: Memperoleh informasi wisata yang akurat kapan saja melalui ponsel maupun komputer, memesan tiket tanpa antre manual, mengakses pembayaran digital resmi secara mudah, dan menyimpan E-Ticket siap cetak.
- **Bagi Pengelola Wisata & Pokdarwis**: Mengurangi kesalahan pencatatan manual, mempermudah verifikasi pembayaran dan pemantauan jumlah pengunjung harian, serta mempercepat pembaruan informasi harga tiket dan fasilitas.
- **Bagi Pelaku UMKM Desa Tebul Barat**: Memperoleh ruang promosi digital terintegrasi untuk kuliner khas Pamekasan dan produk oleh-oleh lokal di sekitar kawasan wisata.

---

## 2. Arsitektur Sistem, Tech Stack, dan Alur Kerja (User Flow)

### 2.1 Arsitektur Sistem

PuncakGo menggunakan arsitektur **Monolitik Modular berbasis Server-Side Rendering (SSR)** yang ringan, cepat dimuat (< 3 detik sesuai NFR-03), dan mudah dideploy sebagai satu biner terpadu dengan basis data SQLite tertanam (*embedded*).

```mermaid
flowchart TD
    U1["Wisatawan (Ponsel / Desktop)"] --> R["HTTP Router & Security Middleware (net/http)"]
    U2["Pengelola Wisata & Pokdarwis"] --> R

    R --> S1["Static Assets & Design System\n(tokens.css, app.css, components.css, ui.js)"]
    R --> H1["Handler Publik Wisatawan\n(internal/handlers/wisatawan.go)"]
    R --> A["Middleware RBAC & Session HMAC-SHA256\n(internal/auth/rbac.go)"]
    A --> H2["Handler Dashboard Admin\n(internal/handlers/admin.go)"]

    H1 --> T1["HTML Templates SSR\n(web/templates/*.html)"]
    H1 --> QR["Generator QR Code SVG\n(internal/qr/qr.go)"]
    H1 --> UP["Penyimpanan Bukti Bayar\n(data/uploads/)"]
    H2 --> T2["Admin Templates SSR\n(admin_layout, admin_pemesanan, admin_konten)"]

    H1 --> DB["Data Access Layer\n(internal/database/*.go)"]
    H2 --> DB
    DB --> SQL[("SQLite WAL Mode\ndata/puncakgo.db")]
```

### 2.2 Tech Stack yang Digunakan

| Lapisan | Teknologi & Pustaka | Peran dalam Sistem |
| --- | --- | --- |
| **Backend & Web Server** | Go `1.27` (`net/http`, `html/template`) | Routing HTTP, validasi server-side, rendering halaman SSR cepat (< 3 detik / NFR-03), penyajian REST JSON API & SVG QR Code |
| **Basis Data** | SQLite 3 (`modernc.org/sqlite`, mode `WAL` & `PRAGMA foreign_keys = ON`) | Penyimpanan relasional 5 tabel inti tanpa ketergantungan server DB eksternal, dilengkapi runner migrasi otomatis & seeder idempoten |
| **Autentikasi & Keamanan** | `golang.org/x/crypto/bcrypt`, HMAC-SHA256 `HttpOnly` Cookie (`SameSite=Lax`), Security Headers (`nosniff`, `SAMEORIGIN`) | Enkripsi kata sandi akun Pengelola/Pokdarwis dan proteksi kontrol akses berbasis peran (NFR-04) |
| **Design System & Styling** | CSS Custom Properties (`tokens.css`, `app.css`, `components.css`), `tailwind.config.ts`, Google Fonts `Inter` | Implementasi presisi 6 keluarga warna Figma + `neutral.0` (WCAG AA >= 4.5:1), skala tipografi, spasi 4px, radius, dan 3 tingkat elevasi |
| **Pustaka Komponen UI** | TypeScript strict (`src/components/ui/*.ts`, `tsconfig.json`) + Vanilla JavaScript (`web/static/js/ui.js`) | Komponen UI terstandar (6 varian tombol, 7 varian input validasi non-blocking, modal konfirmasi, badge, navbar mobile drawer, kalkulator harga real-time, filter fasilitas) |
| **Pengujian Otomatis** | Go `testing` & `net/http/httptest` (`main_test.go`) | 10 suite pengujian integrasi otomatis mencakup migrasi, seed, performa NFR-03, RBAC NFR-04, dan seluruh kebutuhan fungsional FR-01 s.d. FR-12 |

### 2.3 Skema Basis Data Relasional

Skema didefinisikan pada `db/migrations/001_initial_schema.sql` dengan lima tabel utama:

1. **`destination_info`** — Menyimpan profil wisata, tagline, deskripsi, alamat, harga tiket reguler (`harga_tiket_reguler`), harga tiket paket (`harga_tiket_paket`), jam operasional, koordinat (`latitude`, `longitude`), tautan Google Maps, nomor WhatsApp Business, nama merchant & gambar QRIS, daftar akun e-wallet (JSON), serta akun media sosial.
2. **`facilities`** — Menyimpan katalog daya tarik alam (`DAYA_TARIK`), fasilitas umum (`FASILITAS`), kuliner lokal (`KULINER`), dan produk UMKM (`UMKM`) lengkap dengan harga mulai, jam layanan, status ketersediaan, dan urutan tampilan.
3. **`bookings`** — Menyimpan transaksi reservasi tiket online dengan `kode_booking` unik (format `PR-YYYYXXXX`), data pemesan, jenis & jumlah tiket, total harga, metode pembayaran (`QRIS`, `DANA`, `OVO`, `GOPAY`, `SHOPEEPAY`), siklus status (`MENUNGGU_BAYAR`, `MENUNGGU_VERIFIKASI`, `TERKONFIRMASI`, `SELESAI`, `DIBATALKAN`), tautan bukti bayar, catatan, dan relasi `verified_by` ke tabel `users`.
4. **`reviews`** — Menyimpan ulasan pelanggan (`nama_wisatawan`, `rating` 1–5, `komentar`, `tanggal_kunjungan`, `is_published`).
5. **`users`** — Menyimpan akun resmi Pengelola Wisata (`PENGELOLA_WISATA`) dan Pokdarwis (`POKDARWIS`) dengan kata sandi terenkripsi `bcrypt`.

### 2.4 Peta Rute Aplikasi (Routing Map)

| Kategori | Metode & Rute | Fungsi Utama | Kebutuhan SRS |
| --- | --- | --- | --- |
| **Publik (Wisatawan)** | `GET /` | Beranda: profil, tiket, katalog fasilitas/UMKM + pencarian/filter, peta lokasi, ulasan & form ulasan | FR-01 – FR-04, FR-09, FR-10 |
| **Publik (Wisatawan)** | `GET /pesan`, `POST /pesan` | Formulir pemesanan tiket online & kalkulasi total harga real-time | FR-05, FR-06 |
| **Publik (Wisatawan)** | `GET /pembayaran/{kode}` | Instruksi QRIS/e-wallet, tombol salin, unggah bukti bayar, & E-Ticket Digital | FR-07, FR-08 |
| **Publik (Wisatawan)** | `POST /pembayaran/{kode}/konfirmasi` | Konfirmasi bayar & unggah bukti transfer (JPG/PNG/WEBP, maks 5 MB) | FR-07, FR-08 |
| **Publik (Wisatawan)** | `GET /api/bookings/{kode}/qr.svg` | Pembangkitan QR Code SVG E-Ticket unik per kode booking | FR-08 |
| **Publik (Wisatawan)** | `GET /cek-pesanan` | Pencarian status pesanan & E-Ticket via kode booking atau nomor telepon | FR-08 |
| **Publik (Wisatawan)** | `POST /ulasan` | Pengiriman rating (1–5 bintang) dan ulasan pengunjung | FR-10 |
| **Showcase UI** | `GET /ui-kit` | Pratinjau interaktif seluruh pustaka komponen UI & alur pengguna Figma PuncakGo (`05`–`13`) | Design System |
| **Admin (RBAC)** | `GET /admin/login`, `POST /admin/login`, `POST /admin/logout` | Autentikasi & manajemen sesi Pengelola Wisata / Pokdarwis | NFR-04 |
| **Admin (RBAC)** | `GET /admin/ringkasan` | Ringkasan statistik kunjungan, penjualan, ulasan, dan pesanan terbaru (Sidebar 260px) | FR-11, Figma 10.2 |
| **Admin (RBAC)** | `GET /admin/pemesanan`, `GET /admin/pemesanan/export.csv`, `POST /admin/pemesanan/{kode}/status` | Data pemesanan, seleksi baris, paginasi, ekspor CSV, modal bukti bayar, & ubah status (termasuk gagal bayar) | FR-11, Figma 11.1 |
| **Admin (RBAC)** | `GET /admin/pembayaran` | Data transaksi pembayaran QRIS & e-wallet terpisah dari status tiket | FR-11, Figma 11.2 |
| **Admin (RBAC)** | `GET /admin/laporan`, `GET /admin/laporan/pengunjung.csv` | Laporan pendapatan, agregasi data pengunjung, dan ekspor CSV pengunjung | Figma 10.2 & 13.2 |
| **Admin (RBAC)** | `GET /admin/ulasan`, `POST /admin/ulasan/{id}/toggle`, `POST /admin/ulasan/{id}/hapus` | Moderasi ulasan pengunjung (tayang, sembunyikan, hapus dengan modal aman) | Figma 13.2 |
| **Admin (RBAC)** | `GET /admin/pengaturan` | Ringkasan kanal pembayaran resmi QRIS/e-wallet, layanan, dan akun RBAC | Figma 10.2, NFR-04 |
| **Admin (RBAC)** | `GET /admin/konten`, `POST /admin/konten/destinasi`, `POST /admin/konten/fasilitas*` | Pembaruan profil wisata, harga tiket, QRIS/e-wallet, dan CRUD fasilitas/UMKM | FR-12, NFR-04 |
| **REST API & Health** | `GET /health`, `GET /api/destination`, `GET /api/facilities`, `GET /api/reviews`, `POST /api/bookings`, `GET /api/admin/bookings` | Endpoint JSON untuk integrasi, monitoring kesehatan layanan, dan verifikasi RBAC | FR-01 – FR-11 |

### 2.5 Alur Kerja (User Flow)

#### A. Alur Kerja Wisatawan (Pemesanan hingga Ulasan)

```mermaid
flowchart LR
    W1["1. Buka Beranda\n(/)"] --> W2["2. Lihat Profil, Harga Tiket,\nFasilitas/UMKM & Peta Lokasi"]
    W2 --> W3["3. Isi Form Pesan Tiket\n(/pesan)"]
    W3 --> W4["4. Terima Kode Booking\nStatus: MENUNGGU_BAYAR"]
    W4 --> W5["5. Bayar via QRIS / E-Wallet\n& Unggah Bukti Bayar"]
    W5 --> W6["6. Terima E-Ticket + QR Code\nStatus: MENUNGGU_VERIFIKASI"]
    W6 --> W7["7. Cek Status / Cetak E-Ticket\n(/cek-pesanan) & Berkunjung"]
    W7 --> W8["8. Kirim Rating & Ulasan\n(/#ulasan)"]
```

#### B. Alur Kerja Pengelola Wisata & Pokdarwis

```mermaid
flowchart LR
    A1["1. Login Pengelola\n(/admin/login)"] --> A2{"Sesi RBAC\nValid?"}
    A2 -- Tidak --> A1
    A2 -- Ya --> A3["2. Dashboard Pemesanan\n(/admin/pemesanan)"]
    A3 --> A4["3. Periksa Detail &\nBukti Bayar pada Modal"]
    A4 --> A5["4. Ubah Status:\nTerkonfirmasi / Selesai / Dibatalkan"]
    A3 --> A6["5. Kelola Konten Wisata\n(/admin/konten)"]
    A6 --> A7["6. Perbarui Profil, Harga Tiket,\nQRIS/E-Wallet & CRUD Fasilitas/UMKM"]
    A7 --> A8["7. Perubahan Langsung Tayang\ndi Halaman Publik Wisatawan"]
```

---

## 3. Panduan Penggunaan Langkah demi Langkah

### 3.1 Instalasi dan Menjalankan Aplikasi (Lingkungan Lokal)

**Prasyarat**: Go versi `1.22` atau lebih baru (diuji pada Go `1.27.4`).

1. Buka terminal (PowerShell / Command Prompt) pada direktori proyek `puncakGO`.
2. Jalankan migrasi skema SQLite dan pengisian data awal (*seed data*):
   ```powershell
   go run ./cmd/seed
   ```
3. Jalankan server web lokal:
   ```powershell
   go run . serve 127.0.0.1:8080
   ```
4. Buka peramban (*browser*) dan akses `http://127.0.0.1:8080`.
5. *(Opsional)* Jalankan seluruh pengujian otomatis untuk memastikan seluruh fitur berjalan normal:
   ```powershell
   go test -v ./...
   ```

---

### 3.2 Panduan Penggunaan untuk Wisatawan

#### Langkah 1: Eksplorasi Beranda, Profil Wisata, dan Harga Tiket (FR-01 & FR-02)
1. Akses halaman utama di `http://127.0.0.1:8080/`.
2. Pada bagian atas (*Hero Section*), wisatawan dapat membaca profil singkat Wisata Desa Puncak Ratu, jam operasional (`07.00 – 17.30 WIB`), rating rata-rata pengunjung, dan ringkasan harga tiket.
3. Gulir ke bagian **Harga Tiket Transparan & Terjangkau** untuk membandingkan **Tiket Masuk Reguler** (`Rp 10.000 / orang`) dan **Tiket Paket Wisata** (`Rp 35.000 / orang`).
4. Klik tombol **Pesan Tiket**, **Pesan Tiket Reguler**, atau **Pesan Tiket Paket** untuk melanjutkan ke formulir reservasi.

> **[TEMPAT SCREENSHOT 01: Halaman Beranda & Hero Section "Jelajahi Puncak Ratu" (Desktop & Mobile)]**
> *Keterangan lampiran: Tangkap layar penuh bagian atas beranda yang memperlihatkan bilah navigasi, judul utama H1 "Jelajahi Puncak Ratu", tombol aksi utama hijau emerald "Pesan Tiket", dan kartu "Ringkasan Kunjungan".*

> **[TEMPAT SCREENSHOT 02: Bagian Rincian Harga Tiket Reguler dan Tiket Paket Wisata]**
> *Keterangan lampiran: Tangkap layar kartu harga Tiket Masuk Reguler dan Tiket Paket Wisata.*

#### Langkah 2: Mencari & Menyaring Fasilitas, Daya Tarik, dan UMKM Lokal (FR-03)
1. Gulir ke bagian **Pengalaman Dekat dengan Alam** (`/#fasilitas`).
2. Ketik kata kunci (misalnya `Gardu`, `Spot Foto`, `Kopi`, atau `Batik`) pada kolom **Pencarian fasilitas & daya tarik** untuk menyaring kartu secara instan.
3. Klik salah satu tombol kategori (**Semua**, **Panorama Perbukitan**, **Gardu Pandang**, **Spot Foto**, **Wisata Keluarga**, **Area Istirahat**, atau **Kuliner & UMKM Lokal**) untuk melihat daftar sesuai minat.
4. Jika tidak ada hasil yang cocok, klik **Reset Pencarian** untuk menampilkan kembali seluruh katalog.

> **[TEMPAT SCREENSHOT 03: Katalog Fasilitas, Daya Tarik & UMKM dengan Bilah Pencarian dan Filter Kategori]**
> *Keterangan lampiran: Tangkap layar bagian katalog fasilitas dengan salah satu filter kategori aktif.*

#### Langkah 3: Melihat Lokasi, Panduan Rute, dan Akses Google Maps (FR-04)
1. Gulir ke bagian **Cara Menuju Wisata Desa Puncak Ratu** (`/#lokasi`).
2. Baca alamat lengkap (*Desa Tebul Barat, Kec. Pegantenan, Kab. Pamekasan, Jawa Timur 69361*), titik koordinat (`-7.039722, 113.489167`), serta panduan rute singkat dan informasi area parkir.
3. Periksa peta interaktif di sisi kanan atau klik tombol **Buka Google Maps** untuk membuka navigasi langsung di aplikasi Google Maps.

> **[TEMPAT SCREENSHOT 04: Bagian Lokasi, Panduan Rute, Peta Interaktif, dan Tombol Buka Google Maps]**
> *Keterangan lampiran: Tangkap layar bagian `#lokasi` yang menampilkan panduan rute, tombol Google Maps, dan embed peta.*

#### Langkah 4: Melakukan Pemesanan Tiket Online (FR-05 & FR-06)
1. Klik **Pesan Tiket** pada bilah navigasi atau buka `/pesan`.
2. Pilih **Jenis Tiket** (*Tiket Reguler* atau *Tiket Paket Wisata*).
3. Lengkapi data pengunjung:
   - **Nama lengkap** (minimal 3 karakter)
   - **Email** (format email aktif)
   - **Nomor telepon / WhatsApp** (10–13 digit)
   - **Tanggal kunjungan** (hanya menerima hari ini atau tanggal mendatang)
   - **Jumlah tiket** (minimal 1 tiket)
   - **Metode pembayaran digital pilihan** (`QRIS`, `DANA`, `OVO`, `GoPay`, atau `ShopeePay`)
   - **Catatan kunjungan** *(opsional)*
4. Perhatikan panel **Ringkasan Pesanan** di sisi kanan (desktop) atau bawah (mobile) yang menghitung **Total Pembayaran** secara *real-time*.
5. Klik **Lanjut ke Pembayaran**. Sistem menyimpan reservasi ke basis data dengan kode booking unik (contoh: `PR-2026XXXX`) dan status awal `MENUNGGU_BAYAR`, lalu mengarahkan ke halaman pembayaran.

> **[TEMPAT SCREENSHOT 05: Halaman Formulir Pemesanan Tiket Online & Ringkasan Pesanan Real-Time (`/pesan`)]**
> *Keterangan lampiran: Tangkap layar formulir `/pesan` saat terisi data valid beserta panel ringkasan harga otomatis.*

#### Langkah 5: Pembayaran Digital, Unggah Bukti Bayar, dan E-Ticket Digital (FR-07 & FR-08)
1. Pada halaman `/pembayaran/{kode_booking}`, periksa **Kode Booking** dan **Total Pembayaran**. Gunakan tombol **Salin Kode** atau **Salin Nominal** untuk menghindari kesalahan ketik.
2. Lakukan pembayaran melalui:
   - **QRIS Resmi** (*POKDARWIS PUNCAK RATU PAMEKASAN*) dengan memindai kode QR yang tampil, **atau**
   - **Transfer E-Wallet** (*DANA*, *OVO*, *GoPay*, atau *ShopeePay*) dengan menekan tombol **Salin Nomor** pada penyedia pilihan Anda.
3. Pada panel **2. Konfirmasi & Unggah Bukti Bayar**, pilih metode yang digunakan, unggah foto/tangkapan layar bukti pembayaran (format `.jpg`, `.jpeg`, `.png`, atau `.webp`, ukuran maksimal 5 MB), lalu klik **Konfirmasi Pembayaran**.
4. Status pesanan otomatis berubah menjadi **Menunggu Verifikasi**, dan kartu **E-Ticket Wisata Desa Puncak Ratu** langsung ditampilkan lengkap dengan **QR Code Tiket unik**, data pengunjung, serta status terkini.
5. Klik **Cetak / Simpan E-Ticket** untuk mencetak atau menyimpan sebagai PDF (tampilan cetak otomatis merapikan hanya kartu E-Ticket), atau klik **Kirim Konfirmasi ke WhatsApp** untuk mengabari pengelola.

> **[TEMPAT SCREENSHOT 06: Halaman Instruksi Pembayaran Digital QRIS, E-Wallet, dan Formulir Unggah Bukti Bayar]**
> *Keterangan lampiran: Tangkap layar halaman `/pembayaran/{kode}` sebelum konfirmasi pembayaran.*

> **[TEMPAT SCREENSHOT 07: Kartu E-Ticket Digital dengan QR Code SVG & Tombol Cetak/Simpan E-Ticket]**
> *Keterangan lampiran: Tangkap layar kartu `#eticket-card` setelah status berubah menjadi Menunggu Verifikasi / Terkonfirmasi.*

#### Langkah 6: Mengecek Status Pesanan & E-Ticket (FR-08)
1. Klik menu **Cek Pesanan** pada bilah navigasi atau buka `/cek-pesanan`.
2. Masukkan **Kode Booking** (misal `PR-20261212-001`) atau **Nomor Telepon** (misal `081234567101`) yang digunakan saat memesan, lalu klik **Cek Pesanan**.
3. Pada tabel hasil pencarian, periksa lencana status pesanan dan klik **Lihat E-Ticket** atau **Bayar Sekarang** untuk membuka halaman detail tiket.

> **[TEMPAT SCREENSHOT 08: Halaman Cek Pesanan & Hasil Pencarian E-Ticket (`/cek-pesanan`)]**
> *Keterangan lampiran: Tangkap layar `/cek-pesanan` yang menampilkan hasil pencarian pesanan beserta lencana status.*

#### Langkah 7: Menghubungi WhatsApp Business & Mengirim Ulasan (FR-09 & FR-10)
1. Untuk bantuan cepat di halaman mana pun, klik tombol mengambang **Hubungi Pengelola** di pojok kanan bawah layar. Wisatawan akan langsung diarahkan ke WhatsApp Business resmi pengelola dengan teks pesan otomatis (termasuk kode booking jika diakses dari halaman pembayaran).
2. Setelah berkunjung, gulir ke bagian **Cerita dari Pengunjung Puncak Ratu** (`/#ulasan`), isi formulir **Tulis Ulasan Kunjungan** (Nama, Rating 1–5 bintang, Tanggal kunjungan, dan Pengalaman kunjungan minimal 10 karakter), lalu klik **Kirim Ulasan**. Ulasan baru langsung tampil di daftar ulasan dan memperbarui rata-rata rating destinasi.

> **[TEMPAT SCREENSHOT 09: Bagian Ulasan Pengunjung, Formulir Kirim Rating 1–5 Bintang, dan Tombol Floating WhatsApp]**
> *Keterangan lampiran: Tangkap layar bagian `#ulasan` beserta notifikasi sukses pengiriman ulasan dan tombol floating WhatsApp.*

---

### 3.3 Panduan Penggunaan untuk Pengelola Wisata & Pokdarwis

#### Langkah 1: Masuk ke Dashboard Pengelola (NFR-04)
1. Klik tautan **Portal Pengelola** di bagian footer situs atau buka `/admin/login`. *(Upaya mengakses `/admin/*` tanpa login akan otomatis dialihkan ke `/admin/login`.)*
2. Masukkan email/username dan kata sandi akun resmi Pengelola Wisata atau Pokdarwis. Gunakan ikon mata pada kolom kata sandi jika perlu memeriksa ketikan.
   - **Akun Demo Pengelola Wisata**: `pengelola@puncakratu.id` (atau `pengelola`) / `PuncakRatu#2026`
   - **Akun Demo Pokdarwis**: `pokdarwis@puncakratu.id` (atau `pokdarwis`) / `Pokdarwis#2026`
3. Klik **Masuk ke Dashboard**. Sistem menampilkan ruang kerja pengelola lengkap dengan **Sidebar 260px** (desktop) / **Menu pengelola** (seluler) dan **Jejak halaman (Breadcrumb)** menuju menu **Ringkasan** (`/admin/ringkasan`), **Informasi Wisata**, **Pemesanan**, **Pembayaran**, **Laporan**, **Ulasan**, dan **Pengaturan**. Untuk keluar secara aman, klik tombol **Keluar** pada bagian bawah sidebar atau menu seluler.

> **[TEMPAT SCREENSHOT 10: Halaman Login Pengelola Wisata & Pokdarwis (`/admin/login`)]**
> *Keterangan lampiran: Tangkap layar formulir login pengelola dengan komponen input standar dan catatan akses terbatas NFR-04.*

#### Langkah 2: Memantau & Memverifikasi Pemesanan serta Pembayaran (FR-11, Figma 11 & 13.2)
1. Pada menu **Ringkasan** (`/admin/ringkasan`), pantau ringkasan kinerja pemesanan, pembayaran, pengunjung, ulasan, dan lima pesanan terbaru.
2. Buka menu **Pemesanan** (`/admin/pemesanan`) untuk meninjau **Data pemesanan**, menyaring berdasarkan **Kata kunci**, **Status pemesanan**, atau **Tanggal kunjungan**, berpindah halaman (*paginasi*), menandai baris (*checkbox*), serta mengunduh laporan CSV melalui tombol **Unduh data**.
3. Buka menu **Pembayaran** (`/admin/pembayaran`) untuk memantau **Data pembayaran** (`ID Transaksi`, `Referensi Pesanan`, `Metode`, `Total`, dan `Status Pembayaran`).
4. Klik **Detail** (desktop) atau **Lihat Detail** (seluler) pada baris yang ingin diperiksa untuk membuka **Modal Detail Pesanan**, memeriksa pratinjau **Bukti Pembayaran**, lalu memilih tindakan:
   - Klik **Terkonfirmasi** (tombol hijau) jika pembayaran sah agar status menjadi *Pembayaran Berhasil* dan *Tiket Aktif*.
   - Klik **Tandai Gagal Bayar** bila bukti tidak sah/buram agar wisatawan mendapat status *Pembayaran Gagal* dan dapat menekan **Ulangi Pembayaran** (tiket belum diterbitkan).
   - Klik **Tandai Selesai** (tombol utama) setelah wisatawan selesai berkunjung.
   - Klik **Batalkan Pesanan** (tombol merah) — sistem menampilkan **Modal Konfirmasi Pembatalan** (`Batalkan pemesanan ini?`) dengan fokus awal aman pada tombol **Kembali** sebelum mengubah status menjadi `DIBATALKAN`.

> **[TEMPAT SCREENSHOT 11: Dashboard Manajemen Pemesanan Tiket & Ringkasan Statistik (`/admin/pemesanan`)]**
> *Keterangan lampiran: Tangkap layar halaman `/admin/pemesanan` yang memperlihatkan sidebar 260px, jejak halaman, kepala halaman, 4 kartu statistik, bilah filter, dan tabel pemesanan.*

> **[TEMPAT SCREENSHOT 12: Modal Detail Pesanan, Pratinjau Bukti Bayar, dan Tombol Aksi Verifikasi Status]**
> *Keterangan lampiran: Tangkap layar modal detail pesanan terbuka di atas backdrop redup 40% dengan lencana terpisah serta tombol Terkonfirmasi, Tandai Gagal Bayar, Tandai Selesai, dan Batalkan Pesanan.*

#### Langkah 3: Mengelola Informasi Wisata, Laporan Pengunjung, Ulasan & Pengaturan (FR-12, Figma 13.2)
1. Klik menu **Informasi Wisata** pada sidebar admin (`/admin/konten`) untuk memperbarui profil wisata, jam operasional, harga tiket reguler/paket, alamat, tautan Google Maps, WhatsApp Business, nama merchant QRIS, rekening e-wallet, serta menambah/mengubah/menghapus fasilitas, daya tarik, kuliner, dan produk UMKM lokal.
2. Buka menu **Laporan** (`/admin/laporan`) untuk meninjau **Data pengunjung** teragregasi dan mengunduh CSV pengunjung melalui tombol **Unduh data**.
3. Buka menu **Ulasan** (`/admin/ulasan`) untuk mengelola penayangan (**Tampilkan di Publik** / **Sembunyikan**) atau menghapus ulasan pengunjung dengan modal konfirmasi aman.
4. Buka menu **Pengaturan** (`/admin/pengaturan`) untuk memeriksa kanal pembayaran resmi aktif serta daftar akun berwenang RBAC.

> **[TEMPAT SCREENSHOT 13: Halaman Kelola Informasi Wisata, Harga Tiket & Pembayaran Digital (`/admin/konten`)]**
> *Keterangan lampiran: Tangkap layar formulir pembaruan profil wisata, tarif tiket, dan rekening QRIS/e-wallet.*

> **[TEMPAT SCREENSHOT 14: Daftar Fasilitas/UMKM & Modal Ubah/Hapus Data pada `/admin/konten`]**
> *Keterangan lampiran: Tangkap layar tabel CRUD fasilitas/UMKM beserta salah satu modal edit/hapus.*

#### Pratinjau Pustaka Komponen UI (`/ui-kit`)
Untuk keperluan dokumentasi sistem desain, buka `http://127.0.0.1:8080/ui-kit` untuk melihat seluruh elevasi, 6 varian tombol beserta status nonaktif & memuat, 7 varian input formulir dengan validasi *real-time*, lencana semantik, dan dialog modal.

> **[TEMPAT SCREENSHOT 15: Halaman Showcase Pustaka Komponen UI Figma PuncakGo (`/ui-kit`)]**
> *Keterangan lampiran: Tangkap layar halaman `/ui-kit` yang menampilkan sistem elevasi, 6 varian tombol, dan 7 varian input.*

---

## 4. Daftar Modul yang Sudah Selesai dan Pengembangan Opsional Pasca-Rilis

### 4.1 Modul yang Sudah Selesai dan Terverifikasi (`v1.0.0` — Progres 100%)

Seluruh kebutuhan fungsional (`FR-01` s.d. `FR-12`), kebutuhan nonfungsional (`NFR-01` s.d. `NFR-04`), dan penyelarasan penuh **Design System serta Alur Pengguna Figma 01–13** telah selesai diimplementasikan dan lolos **13/13 pengujian integrasi otomatis** (`go test -v ./...`):

| No | Nama Modul | Cakupan Fungsional & Teknis | Status |
| --- | --- | --- | --- |
| 1 | **Fondasi Proyek, Migrasi `001`–`002` & Seeder SQLite** | Skema 5 tabel relasional + dukungan status `PEMBAYARAN_GAGAL` dan `kode_transaksi`, WAL mode, foreign keys, CLI migrasi & seed idempoten | **Selesai (100%)** |
| 2 | **Design System Figma Bagian 01–12** | Implementasi penuh **01–04 Fondasi**, **05 Elevasi**, **06 Tombol**, **07 Isian**, **08 Lencana Status** (tinggi 28px + ikon + pemisahan makna), **09 Kartu** (6 resep standar), **10 Navigasi** (navbar 80px, sidebar 260px, breadcrumb chevron, mobile drawer), **11 Tabel** (52px, tabular-nums, seleksi baris, paginasi, empty/loading state, kartu seluler), dan **12 Modal** (576px, backdrop 40%, bottom sheet seluler, focus trap, fokus awal aman) | **Selesai (100%)** |
| 3 | **Beranda, Eksplorasi, Pemesanan & Modal Konfirmasi (FR-01 – FR-06)** | Hero profil Puncak Ratu, kartu harga & fasilitas (`card.harga`, `card.fasilitas`), pencarian & filter kategori, peta lokasi, form `/pesan` + modal *Konfirmasi pemesanan* (`Periksa Lagi` / `Bayar Sekarang`) | **Selesai (100%)** |
| 4 | **Pembayaran Digital, Cabang Gagal Bayar & E-Ticket (FR-07, FR-08, Figma 13.1)** | QRIS & 4 e-wallet dengan tombol salin, unggah bukti bayar aman, pemisahan lencana Pembayaran/Pemesanan/Tiket, cabang *Pembayaran Gagal -> Ulangi Pembayaran* tanpa menerbitkan tiket prematur, E-Ticket + QR SVG, mode cetak, dan `/cek-pesanan` responsif | **Selesai (100%)** |
| 5 | **WhatsApp Business & Ulasan Pelanggan (FR-09 & FR-10)** | Floating WhatsApp kontekstual, kartu ulasan ber-avatar inisial (`card.ulasan`), rata-rata rating, dan formulir rating 1–5 bintang | **Selesai (100%)** |
| 6 | **Ruang Kerja Pengelola 260px, Pemesanan, Pembayaran, Laporan & Ulasan (FR-11, FR-12, Figma 10.2 & 13.2)** | Autentikasi `bcrypt` + HMAC-SHA256 (`NFR-04`), Sidebar 260px, Breadcrumb, `/admin/ringkasan`, `/admin/pemesanan` + ekspor CSV, `/admin/pembayaran` + verifikasi / gagal bayar, `/admin/laporan` (Data Pengunjung + CSV), `/admin/ulasan` (moderasi tayang/sembunyi/hapus), `/admin/konten`, dan `/admin/pengaturan` | **Selesai (100%)** |
| 7 | **Pengujian Otomatis & Uji Penerimaan SRS + Figma 01–13** | 13 suite pengujian integrasi otomatis (`main_test.go`), performa beranda < 3 detik (`NFR-03`), serta verifikasi visual desktop & mobile | **Selesai (100%)** |

### 4.2 Pengembangan Opsional Pasca-Rilis (Di Luar Lingkup MVP Lokal)

| No | Ide Pengembangan Lanjutan | Keterangan | Status |
| --- | --- | --- | --- |
| 1 | **Integrasi Payment Gateway Otomatis (Midtrans / Xendit)** | Pembangkitan QRIS dinamis per transaksi dan pembaruan status otomatis melalui *webhook* produksi | **Opsional Pasca-Rilis** |
| 2 | **Notifikasi Gateway Email/WhatsApp & Pemindai QR Kamera** | Pengiriman E-Ticket PDF otomatis serta pemindai QR berbasis kamera pada loket masuk | **Opsional Pasca-Rilis** |
| 3 | **Deployment Server Produksi & HTTPS** | Penyiapan domain resmi, sertifikat TLS/HTTPS, serta jadwal pencadangan database SQLite otomatis | **Opsional Pasca-Rilis** |

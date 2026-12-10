-- ============================================================================
-- Migrasi 001: Skema Awal PuncakGo
-- Sistem Informasi dan Reservasi Wisata Desa Puncak Ratu
-- Desa Tebul Barat, Kec. Pegantenan, Kab. Pamekasan
-- ============================================================================

PRAGMA foreign_keys = ON;

-- 1. Tabel DestinationInfo: profil wisata, tiket, jam operasional, lokasi, WA, QRIS/e-wallet
CREATE TABLE IF NOT EXISTS destination_info (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nama_wisata TEXT NOT NULL,
    tagline TEXT NOT NULL,
    deskripsi TEXT NOT NULL,
    alamat TEXT NOT NULL,
    harga_tiket_reguler INTEGER NOT NULL CHECK (harga_tiket_reguler >= 0),
    harga_tiket_paket INTEGER NOT NULL CHECK (harga_tiket_paket >= 0),
    keterangan_paket TEXT NOT NULL,
    jam_operasional TEXT NOT NULL,
    latitude REAL NOT NULL,
    longitude REAL NOT NULL,
    google_maps_url TEXT NOT NULL,
    whatsapp_number TEXT NOT NULL,
    whatsapp_display TEXT NOT NULL,
    qris_merchant_name TEXT NOT NULL,
    qris_image_url TEXT NOT NULL,
    ewallet_info TEXT NOT NULL,
    instagram_handle TEXT NOT NULL DEFAULT '',
    tiktok_handle TEXT NOT NULL DEFAULT '',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 2. Tabel Facilities: daya tarik wisata, fasilitas umum, kuliner & produk UMKM lokal
CREATE TABLE IF NOT EXISTS facilities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nama TEXT NOT NULL UNIQUE,
    kategori TEXT NOT NULL CHECK (kategori IN ('DAYA_TARIK', 'FASILITAS', 'KULINER', 'UMKM')),
    deskripsi TEXT NOT NULL,
    harga_mulai INTEGER NOT NULL DEFAULT 0 CHECK (harga_mulai >= 0),
    jam_layanan TEXT NOT NULL DEFAULT '',
    ikon TEXT NOT NULL DEFAULT '',
    gambar_url TEXT NOT NULL DEFAULT '',
    is_tersedia INTEGER NOT NULL DEFAULT 1 CHECK (is_tersedia IN (0, 1)),
    urutan INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_facilities_kategori ON facilities(kategori, urutan);

-- 3. Tabel Users: akun Pengelola Wisata & Pokdarwis (NFR-04 RBAC)
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nama_lengkap TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('PENGELOLA_WISATA', 'POKDARWIS')),
    jabatan TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- 4. Tabel Bookings: reservasi tiket online, pembayaran digital, status & e-ticket
CREATE TABLE IF NOT EXISTS bookings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    kode_booking TEXT NOT NULL UNIQUE,
    nama_lengkap TEXT NOT NULL,
    email TEXT NOT NULL,
    nomor_telepon TEXT NOT NULL,
    jenis_tiket TEXT NOT NULL DEFAULT 'REGULER' CHECK (jenis_tiket IN ('REGULER', 'PAKET')),
    tanggal_kunjungan TEXT NOT NULL,
    jumlah_tiket INTEGER NOT NULL CHECK (jumlah_tiket >= 1),
    total_harga INTEGER NOT NULL CHECK (total_harga >= 0),
    metode_pembayaran TEXT NOT NULL CHECK (metode_pembayaran IN ('QRIS', 'DANA', 'OVO', 'GOPAY', 'SHOPEEPAY')),
    status_pembayaran TEXT NOT NULL DEFAULT 'MENUNGGU_BAYAR' CHECK (
        status_pembayaran IN (
            'MENUNGGU_BAYAR',
            'MENUNGGU_VERIFIKASI',
            'TERKONFIRMASI',
            'SELESAI',
            'DIBATALKAN'
        )
    ),
    bukti_pembayaran_url TEXT NOT NULL DEFAULT '',
    catatan TEXT NOT NULL DEFAULT '',
    verified_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings(status_pembayaran);
CREATE INDEX IF NOT EXISTS idx_bookings_tanggal ON bookings(tanggal_kunjungan);

-- 5. Tabel Reviews: ulasan pelanggan pasca kunjungan
CREATE TABLE IF NOT EXISTS reviews (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nama_wisatawan TEXT NOT NULL,
    rating INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
    komentar TEXT NOT NULL,
    tanggal_kunjungan TEXT NOT NULL,
    is_published INTEGER NOT NULL DEFAULT 1 CHECK (is_published IN (0, 1)),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_reviews_published ON reviews(is_published, created_at DESC);

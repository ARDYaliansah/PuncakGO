-- ============================================================================
-- Migrasi 002: Status Pembayaran Gagal & Kolom Transaksi (Figma 08, 11, 13)
-- ============================================================================

PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS bookings_v2 (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    kode_booking TEXT NOT NULL UNIQUE,
    kode_transaksi TEXT NOT NULL DEFAULT '',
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
            'PEMBAYARAN_GAGAL',
            'TERKONFIRMASI',
            'SELESAI',
            'DIBATALKAN'
        )
    ),
    bukti_pembayaran_url TEXT NOT NULL DEFAULT '',
    catatan TEXT NOT NULL DEFAULT '',
    catatan_pembayaran TEXT NOT NULL DEFAULT '',
    verified_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO bookings_v2 (
    id, kode_booking, kode_transaksi, nama_lengkap, email, nomor_telepon,
    jenis_tiket, tanggal_kunjungan, jumlah_tiket, total_harga,
    metode_pembayaran, status_pembayaran, bukti_pembayaran_url, catatan,
    catatan_pembayaran, verified_by, created_at, updated_at
)
SELECT
    id,
    kode_booking,
    'TRX-' || REPLACE(kode_booking, 'PR-', ''),
    nama_lengkap,
    email,
    nomor_telepon,
    jenis_tiket,
    tanggal_kunjungan,
    jumlah_tiket,
    total_harga,
    metode_pembayaran,
    status_pembayaran,
    bukti_pembayaran_url,
    catatan,
    '',
    verified_by,
    created_at,
    updated_at
FROM bookings;

DROP TABLE bookings;
ALTER TABLE bookings_v2 RENAME TO bookings;

CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings(status_pembayaran);
CREATE INDEX IF NOT EXISTS idx_bookings_tanggal ON bookings(tanggal_kunjungan);

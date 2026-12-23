import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen 08 — Lencana Status (Figma PuncakGo)
 *
 * Spesifikasi:
 * - Tinggi minimal 28px, inset 12 x 4 px, radius 999px (radius.full), label 12/16 SemiBold
 * - Simbol selalu menyertai teks; warna tidak pernah berdiri sendiri
 * - Memisahkan konteks ketersediaan, pembayaran, pemesanan, dan siklus tiket
 */
export type BadgeVariant =
  | 'primary'
  | 'success'
  | 'warning'
  | 'danger'
  | 'information'
  | 'neutral';

export type StatusBadgeKey =
  | 'tersedia'
  | 'tidak_tersedia'
  | 'menunggu_pembayaran'
  | 'pembayaran_berhasil'
  | 'pembayaran_gagal'
  | 'pemesanan_berhasil'
  | 'pemesanan_dibatalkan'
  | 'tiket_aktif';

export type StatusContext = 'Ketersediaan' | 'Pembayaran' | 'Pemesanan' | 'Tiket';

export interface StatusBadgeSpec {
  label: string;
  context: StatusContext;
  variant: BadgeVariant;
  iconHtml: string;
  meaning: string;
}

export const STATUS_BADGE_CATALOG: Record<StatusBadgeKey, StatusBadgeSpec> = {
  tersedia: {
    label: 'Tersedia',
    context: 'Ketersediaan',
    variant: 'primary',
    iconHtml: UI_ICONS.checkCircle,
    meaning: 'Pilihan dapat dipesan pada konteks dan tanggal yang ditampilkan.',
  },
  tidak_tersedia: {
    label: 'Tidak Tersedia',
    context: 'Ketersediaan',
    variant: 'neutral',
    iconHtml: UI_ICONS.xCircle,
    meaning: 'Pilihan belum dapat dipesan. Jelaskan alasannya pada konten pendamping.',
  },
  menunggu_pembayaran: {
    label: 'Menunggu Pembayaran',
    context: 'Pembayaran',
    variant: 'warning',
    iconHtml: UI_ICONS.clock,
    meaning: 'Tagihan belum dilunasi. Bukan berarti pemesanan telah dibatalkan.',
  },
  pembayaran_berhasil: {
    label: 'Pembayaran Berhasil',
    context: 'Pembayaran',
    variant: 'success',
    iconHtml: UI_ICONS.checkCircle,
    meaning: 'Dana untuk transaksi ini telah terkonfirmasi; bukan status pemakaian tiket.',
  },
  pembayaran_gagal: {
    label: 'Pembayaran Gagal',
    context: 'Pembayaran',
    variant: 'danger',
    iconHtml: UI_ICONS.xCircle,
    meaning: 'Pembayaran gagal atau ditolak; ulangi pembayaran dan tiket belum diterbitkan.',
  },
  pemesanan_berhasil: {
    label: 'Pemesanan Berhasil',
    context: 'Pemesanan',
    variant: 'success',
    iconHtml: UI_ICONS.checkCircle,
    meaning: 'Pesanan tercatat dan terkonfirmasi. Tampilkan terpisah dari status transaksi.',
  },
  pemesanan_dibatalkan: {
    label: 'Pemesanan Dibatalkan',
    context: 'Pemesanan',
    variant: 'danger',
    iconHtml: UI_ICONS.xCircle,
    meaning: 'Pesanan dibatalkan. Jangan mengartikan status ini sebagai dana telah dikembalikan.',
  },
  tiket_aktif: {
    label: 'Tiket Aktif',
    context: 'Tiket',
    variant: 'information',
    iconHtml: UI_ICONS.checkCircle,
    meaning: 'Tiket siap digunakan sesuai tanggal kunjungan; bukan penanda pembayaran.',
  },
};

export interface BadgeProps {
  label: string;
  variant?: BadgeVariant;
  iconHtml?: string;
  className?: string;
  ariaLabel?: string;
}

export function renderBadge(props: BadgeProps): string {
  const {
    label,
    variant = 'primary',
    iconHtml,
    className,
    ariaLabel,
  } = props;

  const ariaAttr = ariaLabel ? ` aria-label="${escapeHtml(ariaLabel)}"` : '';
  return `<span class="${cn('pg-badge', `pg-badge--${variant}`, className)}"${ariaAttr}>${iconHtml ? `<span class="pg-badge-icon" aria-hidden="true">${iconHtml}</span>` : ''}<span>${escapeHtml(label)}</span></span>`;
}

export function renderStatusBadge(
  key: StatusBadgeKey,
  className?: string,
  customLabel?: string,
): string {
  const spec = STATUS_BADGE_CATALOG[key];
  return renderBadge({
    label: customLabel ?? spec.label,
    variant: spec.variant,
    iconHtml: spec.iconHtml,
    className,
    ariaLabel: `${spec.context}: ${customLabel ?? spec.label}`,
  });
}

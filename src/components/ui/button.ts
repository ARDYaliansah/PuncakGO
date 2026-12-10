import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen 06 — Button (Figma PuncakGo)
 *
 * Spesifikasi:
 * - Tinggi tetap: 48px
 * - Padding horizontal: 20px (space.5)
 * - Border-radius: 8px (radius.sm)
 * - Gap ikon ke teks: 8px (space.2)
 * - Font: 14px/20px SemiBold (type.button)
 * - Focus ring: 2px solid #1D4ED8 dengan outline-offset: 2px
 */
export type ButtonVariant =
  | 'primary'
  | 'outline'
  | 'ghost'
  | 'danger'
  | 'success'
  | 'loading';

/** Pola copywriting resmi "Kata kerja, lalu tujuan" (Figma 06). */
export const BUTTON_COPY_PRESETS = {
  pesanTiket: 'Pesan Tiket',
  lihatDetail: 'Lihat Detail',
  bayarSekarang: 'Bayar Sekarang',
  batalkanPesanan: 'Batalkan Pesanan',
  tandaiSelesai: 'Tandai Selesai',
  hubungiPengelola: 'Hubungi Pengelola',
  memprosesPembayaran: 'Memproses pembayaran...',
} as const;

export interface ButtonProps {
  label: string;
  variant?: ButtonVariant;
  type?: 'button' | 'submit' | 'reset';
  href?: string;
  target?: '_self' | '_blank';
  disabled?: boolean;
  /** Label status aktif saat varian loading atau ketika status loading diaktifkan. */
  loadingLabel?: string;
  /** Ikon SVG opsional di sebelah kiri teks (jarak 8px). */
  iconHtml?: string;
  /** Untuk varian danger: wajib tentukan ID modal konfirmasi sebelum aksi destruktif. */
  confirmModalId?: string;
  confirmTitle?: string;
  confirmMessage?: string;
  fullWidth?: boolean;
  id?: string;
  name?: string;
  className?: string;
  ariaLabel?: string;
}

export function renderButton(props: ButtonProps): string {
  const {
    label,
    variant = 'primary',
    type = 'button',
    href,
    target,
    disabled = false,
    loadingLabel,
    iconHtml,
    confirmModalId,
    confirmTitle,
    confirmMessage,
    fullWidth = false,
    id,
    name,
    className,
    ariaLabel,
  } = props;

  const isLoading = variant === 'loading';
  const isDisabled = disabled || isLoading;
  const displayLabel = isLoading ? (loadingLabel ?? label) : label;
  const classes = cn(
    'pg-btn',
    `pg-btn--${variant}`,
    fullWidth && 'pg-btn--full',
    className,
  );

  const innerHtml = isLoading
    ? `${UI_ICONS.spinner}<span>${escapeHtml(displayLabel)}</span>`
    : `${iconHtml ? `<span class="pg-btn-icon">${iconHtml}</span>` : ''}<span>${escapeHtml(displayLabel)}</span>`;

  const commonAttrs: string[] = [`class="${classes}"`];
  if (id) commonAttrs.push(`id="${escapeHtml(id)}"`);
  if (ariaLabel) commonAttrs.push(`aria-label="${escapeHtml(ariaLabel)}"`);
  if (isLoading) {
    commonAttrs.push('aria-busy="true"');
    commonAttrs.push('aria-live="polite"');
  }
  if (variant === 'danger') {
    commonAttrs.push('data-pg-danger-action="true"');
    if (confirmModalId) {
      commonAttrs.push(`data-pg-open-modal="${escapeHtml(confirmModalId)}"`);
    }
    if (confirmTitle) {
      commonAttrs.push(`data-pg-confirm-title="${escapeHtml(confirmTitle)}"`);
    }
    if (confirmMessage) {
      commonAttrs.push(`data-pg-confirm-message="${escapeHtml(confirmMessage)}"`);
    }
  }

  if (href && !isDisabled) {
    const relAttr = target === '_blank' ? ' rel="noopener noreferrer"' : '';
    const targetAttr = target ? ` target="${target}"` : '';
    return `<a href="${escapeHtml(href)}"${targetAttr}${relAttr} ${commonAttrs.join(' ')}>${innerHtml}</a>`;
  }

  if (name) commonAttrs.push(`name="${escapeHtml(name)}"`);
  if (isDisabled) commonAttrs.push('disabled');

  return `<button type="${type}" ${commonAttrs.join(' ')}>${innerHtml}</button>`;
}

/**
 * Mengubah tombol yang sudah dirender ke state loading secara programatik
 * (otomatis menonaktifkan tombol & menampilkan spinner + label status aktif).
 */
export function setButtonLoading(
  button: HTMLButtonElement,
  loading: boolean,
  activeLabel = BUTTON_COPY_PRESETS.memprosesPembayaran,
): void {
  if (loading) {
    if (!button.dataset.originalHtml) {
      button.dataset.originalHtml = button.innerHTML;
    }
    button.disabled = true;
    button.setAttribute('aria-busy', 'true');
    button.classList.add('pg-btn--loading');
    button.innerHTML = `${UI_ICONS.spinner}<span>${escapeHtml(activeLabel)}</span>`;
    return;
  }

  button.disabled = false;
  button.removeAttribute('aria-busy');
  button.classList.remove('pg-btn--loading');
  if (button.dataset.originalHtml) {
    button.innerHTML = button.dataset.originalHtml;
    delete button.dataset.originalHtml;
  }
}

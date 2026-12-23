import { renderStatusBadge, type StatusBadgeKey } from './badge';
import { renderButton } from './button';
import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen 09 — Kartu (Figma PuncakGo)
 *
 * Enam resep standar menyatukan konteks wisata, fasilitas, harga tiket,
 * ringkasan pemesanan, statistik pengelola, dan ulasan pengunjung.
 * Aturan komposisi: padding 24px, gap 16px, radius 16px, elevation.light,
 * judul 20/32, isi 16/24, metadata 12/16, satu tujuan utama per kartu.
 */
export interface CardKeyValueRow {
  label: string;
  value: string;
}

export interface WisataCardProps {
  meta: string;
  title: string;
  description: string;
  statusKey?: StatusBadgeKey;
  rows?: CardKeyValueRow[];
  ctaLabel?: string;
  ctaHref?: string;
  footnote?: string;
  className?: string;
}

export interface FasilitasCardProps {
  meta: string;
  title: string;
  description: string;
  statusKey?: StatusBadgeKey;
  rows?: CardKeyValueRow[];
  ctaLabel?: string;
  ctaHref?: string;
  footnote?: string;
  className?: string;
}

export interface HargaCardProps {
  meta: string;
  title: string;
  priceText: string;
  unitText?: string;
  statusKey?: StatusBadgeKey;
  description: string;
  summaryRow?: CardKeyValueRow;
  ctaLabel?: string;
  ctaHref?: string;
  ctaVariant?: 'primary' | 'outline';
  footnote?: string;
  className?: string;
}

export interface PemesananCardProps {
  meta: string;
  title: string;
  subtitle: string;
  bookingStatusKey: StatusBadgeKey;
  rows: CardKeyValueRow[];
  paymentStatusKey: StatusBadgeKey;
  ticketStatusKey?: StatusBadgeKey;
  ctaLabel?: string;
  ctaHref?: string;
  className?: string;
}

export interface StatistikCardProps {
  meta: string;
  title: string;
  metricValue: string;
  statusKey?: StatusBadgeKey;
  statusLabel?: string;
  rows?: CardKeyValueRow[];
  deltaText?: string;
  ctaLabel?: string;
  ctaHref?: string;
  footnote?: string;
  className?: string;
}

export interface UlasanCardProps {
  authorName: string;
  meta: string;
  rating: number;
  verifiedStatusKey?: StatusBadgeKey;
  quote: string;
  actionLabel?: string;
  actionHref?: string;
  footnote?: string;
  className?: string;
}

function renderKeyValueRows(rows?: CardKeyValueRow[]): string {
  if (!rows || rows.length === 0) return '';
  const body = rows
    .map(
      (row) =>
        `<div class="pg-card-row"><span class="text-secondary">${escapeHtml(row.label)}</span><strong>${escapeHtml(row.value)}</strong></div>`,
    )
    .join('');
  return `<div class="pg-card-rows">${body}</div>`;
}

function initialsFromName(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return 'PG';
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
}

export function renderWisataCard(props: WisataCardProps): string {
  const cta = props.ctaLabel
    ? `<div>${renderButton({ label: props.ctaLabel, href: props.ctaHref ?? '#informasi', variant: 'primary' })}</div>`
    : '';
  return `<article class="${cn('pg-card pg-elevation-light', props.className)}">
  <div class="pg-card-meta"><span>${escapeHtml(props.meta)}</span><span class="pg-card-icon-badge" aria-hidden="true">${UI_ICONS.mapPin}</span></div>
  <h3 class="type-h3">${escapeHtml(props.title)}</h3>
  <p class="type-body text-secondary">${escapeHtml(props.description)}</p>
  <div>${renderStatusBadge(props.statusKey ?? 'tersedia')}</div>
  ${renderKeyValueRows(props.rows)}
  ${cta}
  ${props.footnote ? `<p class="pg-card-footnote">${escapeHtml(props.footnote)}</p>` : ''}
</article>`;
}

export function renderFasilitasCard(props: FasilitasCardProps): string {
  const cta = props.ctaLabel
    ? `<div>${renderButton({ label: props.ctaLabel, href: props.ctaHref ?? '#lokasi', variant: 'outline' })}</div>`
    : '';
  return `<article class="${cn('pg-card pg-elevation-light', props.className)}">
  <div class="pg-card-meta"><span>${escapeHtml(props.meta)}</span><span class="pg-card-icon-badge" aria-hidden="true">${UI_ICONS.ticket}</span></div>
  <h3 class="type-h3">${escapeHtml(props.title)}</h3>
  <p class="type-body text-secondary">${escapeHtml(props.description)}</p>
  <div>${renderStatusBadge(props.statusKey ?? 'tersedia')}</div>
  ${renderKeyValueRows(props.rows)}
  ${cta}
  ${props.footnote ? `<p class="pg-card-footnote">${escapeHtml(props.footnote)}</p>` : ''}
</article>`;
}

export function renderHargaCard(props: HargaCardProps): string {
  const cta = props.ctaLabel
    ? `<div>${renderButton({ label: props.ctaLabel, href: props.ctaHref ?? '/pesan', variant: props.ctaVariant ?? 'primary' })}</div>`
    : '';
  return `<article class="${cn('pg-card pg-elevation-light', props.className)}">
  <div class="pg-card-meta"><span>${escapeHtml(props.meta)}</span></div>
  <h3 class="type-h3">${escapeHtml(props.title)}</h3>
  <div class="pg-card-price"><span class="pg-card-price-value">${escapeHtml(props.priceText)}</span>${props.unitText ? `<span class="pg-card-price-unit">${escapeHtml(props.unitText)}</span>` : ''}</div>
  <div>${renderStatusBadge(props.statusKey ?? 'tersedia')}</div>
  <p class="type-body text-secondary">${escapeHtml(props.description)}</p>
  ${renderKeyValueRows(props.summaryRow ? [props.summaryRow] : undefined)}
  ${cta}
  ${props.footnote ? `<p class="pg-card-footnote">${escapeHtml(props.footnote)}</p>` : ''}
</article>`;
}

export function renderPemesananCard(props: PemesananCardProps): string {
  const cta = props.ctaLabel
    ? `<div>${renderButton({ label: props.ctaLabel, href: props.ctaHref ?? '/cek-pesanan', variant: 'primary' })}</div>`
    : '';
  return `<article class="${cn('pg-card pg-elevation-light', props.className)}">
  <div class="pg-card-meta"><span class="pg-code-mono">${escapeHtml(props.meta)}</span></div>
  <div class="pg-card-header">
    <h3 class="type-h3">${escapeHtml(props.title)}</h3>
    <p class="type-caption text-secondary">${escapeHtml(props.subtitle)}</p>
  </div>
  <div>${renderStatusBadge(props.bookingStatusKey)}</div>
  ${renderKeyValueRows(props.rows)}
  <div class="pg-status-group">
    <div>${renderStatusBadge(props.paymentStatusKey)}</div>
    ${props.ticketStatusKey ? `<div>${renderStatusBadge(props.ticketStatusKey)}</div>` : ''}
  </div>
  ${cta}
</article>`;
}

export function renderStatistikCard(props: StatistikCardProps): string {
  const cta = props.ctaLabel
    ? `<div>${renderButton({ label: props.ctaLabel, href: props.ctaHref ?? '/admin/laporan', variant: 'outline' })}</div>`
    : '';
  return `<article class="${cn('pg-card pg-elevation-light', props.className)}">
  <div class="pg-card-meta"><span>${escapeHtml(props.meta)}</span><span class="pg-card-icon-badge" aria-hidden="true">${UI_ICONS.trendUp}</span></div>
  <h3 class="type-h3">${escapeHtml(props.title)}</h3>
  <div class="type-h1 pg-tabular">${escapeHtml(props.metricValue)}</div>
  ${props.statusKey ? `<div>${renderStatusBadge(props.statusKey, undefined, props.statusLabel)}</div>` : ''}
  ${renderKeyValueRows(props.rows)}
  ${props.deltaText ? `<p class="pg-card-delta">${escapeHtml(props.deltaText)}</p>` : ''}
  ${cta}
  ${props.footnote ? `<p class="pg-card-footnote">${escapeHtml(props.footnote)}</p>` : ''}
</article>`;
}

export function renderUlasanCard(props: UlasanCardProps): string {
  const clamped = Math.max(1, Math.min(5, Math.round(props.rating)));
  const stars = `${'★'.repeat(clamped)}${'☆'.repeat(5 - clamped)}`;
  const action = props.actionLabel
    ? `<div>${renderButton({ label: props.actionLabel, href: props.actionHref ?? '#ulasan', variant: 'ghost' })}</div>`
    : '';

  return `<article class="${cn('pg-card pg-elevation-light', props.className)}">
  <div class="pg-review-header">
    <span class="pg-avatar" aria-hidden="true">${escapeHtml(initialsFromName(props.authorName))}</span>
    <div>
      <strong class="type-body">${escapeHtml(props.authorName)}</strong>
      <div class="type-caption text-secondary">${escapeHtml(props.meta)}</div>
    </div>
  </div>
  <div class="pg-review-stars" aria-label="Rating ${clamped} dari 5">
    <span class="pg-star-glyphs" aria-hidden="true">${stars}</span>
    <span>${clamped} dari 5</span>
  </div>
  ${props.verifiedStatusKey ? `<div>${renderStatusBadge(props.verifiedStatusKey)}</div>` : ''}
  <p class="type-body text-secondary">"${escapeHtml(props.quote)}"</p>
  ${action}
  ${props.footnote ? `<p class="pg-card-footnote">${escapeHtml(props.footnote)}</p>` : ''}
</article>`;
}

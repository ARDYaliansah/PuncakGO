import { cn, escapeHtml } from './utils';

/**
 * Komponen 05 — Elevation & Containers (Figma PuncakGo)
 *
 * Aturan sistem desain:
 * - Seluruh bayangan berbasis neutral.900 (#0F172A).
 * - Tabel, formulir, dan kontainer konten datar memakai border 1px neutral.200 (#E2E8F0).
 * - Jangan menumpuk shadow di dalam kartu yang sudah memiliki shadow.
 */
export const ELEVATION_TOKENS = {
  light: '0 2px 8px 0 rgba(15, 23, 42, 0.06)',
  medium: '0 8px 24px 0 rgba(15, 23, 42, 0.10)',
  high: '0 24px 48px 0 rgba(15, 23, 42, 0.16)',
} as const;

export type ElevationLevel = keyof typeof ELEVATION_TOKENS;

export interface CardProps {
  title?: string;
  subtitle?: string;
  contentHtml: string;
  footerHtml?: string;
  /** Default true (elevation.light). Set false bila kartu berada di dalam permukaan berbayangan agar tidak menumpuk shadow. */
  elevated?: boolean;
  className?: string;
  id?: string;
}

export interface FlatContainerProps {
  contentHtml: string;
  variant?: 'form' | 'panel' | 'table';
  className?: string;
  id?: string;
}

/**
 * Kartu Informasi & Kartu Fasilitas:
 * padding 24px (space.6), gap 16px (space.4), radius 16px (radius.lg), elevation.light.
 */
export function renderCard(props: CardProps): string {
  const {
    title,
    subtitle,
    contentHtml,
    footerHtml,
    elevated = true,
    className,
    id,
  } = props;

  const classes = cn(
    'pg-card',
    elevated ? 'pg-elevation-light' : 'pg-surface-flat',
    className,
  );
  const idAttr = id ? ` id="${escapeHtml(id)}"` : '';

  return `<article${idAttr} class="${classes}">
  ${title || subtitle ? `<header class="pg-card-header">${title ? `<h3 class="type-h3">${escapeHtml(title)}</h3>` : ''}${subtitle ? `<p class="type-caption text-secondary">${escapeHtml(subtitle)}</p>` : ''}</header>` : ''}
  <div class="pg-card-body">${contentHtml}</div>
  ${footerHtml ? `<footer class="pg-card-footer">${footerHtml}</footer>` : ''}
</article>`;
}

/**
 * Kontainer datar (tabel, formulir, panel dalam kartu):
 * cukup border 1px neutral.200 (#E2E8F0), tanpa bayangan tambahan.
 */
export function renderFlatContainer(props: FlatContainerProps): string {
  const { contentHtml, variant = 'panel', className, id } = props;
  const variantClass =
    variant === 'table'
      ? 'pg-table-container'
      : variant === 'form'
        ? 'pg-form-container'
        : 'pg-flat-panel';
  const idAttr = id ? ` id="${escapeHtml(id)}"` : '';

  return `<div${idAttr} class="${cn(variantClass, className)}">${contentHtml}</div>`;
}

import { cn, escapeHtml } from './utils';

/**
 * Komponen Badge (Figma PuncakGo)
 *
 * Menggunakan radius.full (999px) dan pasangan warna semantik WCAG AA >= 4.5:1:
 * - primary: primary.800 / primary.50
 * - success: success.800 / success.50
 * - warning: warning.800 / warning.50
 * - danger: danger.700 / danger.50
 * - information: information.700 / information.50
 * - neutral: neutral.700 / neutral.100
 */
export type BadgeVariant =
  | 'primary'
  | 'success'
  | 'warning'
  | 'danger'
  | 'information'
  | 'neutral';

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

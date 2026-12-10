import { cn, escapeHtml } from './utils';

/**
 * Komponen Footer (Figma PuncakGo)
 */
export interface FooterProps {
  destinationName: string;
  address: string;
  instagramHandle?: string;
  tiktokHandle?: string;
  version?: string;
  className?: string;
}

export function renderFooter(props: FooterProps): string {
  const {
    destinationName,
    address,
    instagramHandle = '@puncakratu.pamekasan',
    tiktokHandle = '@puncakratu.official',
    version = '1.0.0',
    className,
  } = props;

  return `<footer class="${cn('pg-footer', className)}">
  <div class="container pg-footer-inner">
    <div class="stack-2">
      <strong>${escapeHtml(destinationName)}</strong>
      <span class="type-caption text-secondary">${escapeHtml(address)}</span>
    </div>
    <div class="row-wrap type-caption text-secondary">
      <span>Instagram: ${escapeHtml(instagramHandle)}</span>
      <span aria-hidden="true">·</span>
      <span>TikTok: ${escapeHtml(tiktokHandle)}</span>
      <span aria-hidden="true">·</span>
      <span>PuncakGo v${escapeHtml(version)}</span>
    </div>
  </div>
</footer>`;
}

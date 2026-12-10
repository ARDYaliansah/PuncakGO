import { BUTTON_COPY_PRESETS, renderButton } from './button';
import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen Navbar (Figma PuncakGo — elevation.medium)
 * Responsif mobile-first & desktop dengan menu drawer mobile yang mudah dijangkau.
 */
export interface NavItem {
  label: string;
  href: string;
  active?: boolean;
}

export interface NavbarProps {
  brandName?: string;
  brandSubtitle?: string;
  logoSrc?: string;
  items: NavItem[];
  ctaLabel?: string;
  ctaHref?: string;
  ctaTarget?: '_self' | '_blank';
  className?: string;
}

export function renderNavbar(props: NavbarProps): string {
  const {
    brandName = 'PuncakGo',
    brandSubtitle = 'Wisata Desa Puncak Ratu · Pamekasan',
    logoSrc = '/static/img/logo-puncakgo.svg',
    items,
    ctaLabel = BUTTON_COPY_PRESETS.hubungiPengelola,
    ctaHref = '#tiket',
    ctaTarget = '_self',
    className,
  } = props;

  const desktopLinks = items
    .map(
      (item) =>
        `<li><a href="${escapeHtml(item.href)}" class="${cn('pg-nav-link', item.active && 'is-active')}"${item.active ? ' aria-current="page"' : ''}>${escapeHtml(item.label)}</a></li>`,
    )
    .join('');

  const mobileLinks = items
    .map(
      (item) =>
        `<li><a href="${escapeHtml(item.href)}" class="${cn('pg-mobile-nav-link', item.active && 'is-active')}"${item.active ? ' aria-current="page"' : ''}>${escapeHtml(item.label)}</a></li>`,
    )
    .join('');

  const ctaButton = renderButton({
    label: ctaLabel,
    href: ctaHref,
    target: ctaTarget,
    variant: 'primary',
  });

  return `<header class="${cn('pg-navbar pg-elevation-medium', className)}">
  <div class="container pg-navbar-inner">
    <a href="/" class="pg-brand" aria-label="Beranda ${escapeHtml(brandName)}">
      <img src="${escapeHtml(logoSrc)}" alt="Logo ${escapeHtml(brandName)}" width="36" height="36">
      <div>
        <div class="pg-brand-title">${escapeHtml(brandName)}</div>
        <div class="pg-brand-subtitle">${escapeHtml(brandSubtitle)}</div>
      </div>
    </a>

    <nav aria-label="Navigasi utama">
      <ul class="pg-nav-links">${desktopLinks}</ul>
    </nav>

    <div class="pg-navbar-actions">
      <div class="pg-navbar-cta">${ctaButton}</div>
      <button type="button" class="pg-nav-toggle" data-pg-nav-toggle="pg-mobile-drawer" aria-expanded="false" aria-controls="pg-mobile-drawer" aria-label="Buka menu navigasi">
        ${UI_ICONS.menu}
      </button>
    </div>
  </div>

  <div id="pg-mobile-drawer" class="pg-mobile-drawer" hidden>
    <div class="container pg-mobile-drawer-inner">
      <ul class="pg-mobile-nav-list">${mobileLinks}</ul>
      <div class="pg-mobile-drawer-cta">
        ${renderButton({ label: ctaLabel, href: ctaHref, target: ctaTarget, variant: 'primary', fullWidth: true })}
      </div>
    </div>
  </div>
</header>`;
}

export function bindNavbar(root: ParentNode = document): void {
  root.querySelectorAll<HTMLButtonElement>('[data-pg-nav-toggle]').forEach((toggle) => {
    toggle.addEventListener('click', () => {
      const targetId = toggle.dataset.pgNavToggle;
      if (!targetId) return;
      const drawer = document.getElementById(targetId);
      if (!drawer) return;

      const isOpen = !drawer.hidden;
      drawer.hidden = isOpen;
      toggle.setAttribute('aria-expanded', String(!isOpen));
      toggle.setAttribute('aria-label', isOpen ? 'Buka menu navigasi' : 'Tutup menu navigasi');
      toggle.innerHTML = isOpen ? UI_ICONS.menu : UI_ICONS.close;
    });
  });
}

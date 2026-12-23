import { BUTTON_COPY_PRESETS, renderButton } from './button';
import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen 10 — Navigasi (Figma PuncakGo)
 *
 * - 10.1 Bilah navigasi wisatawan: desktop 80px, 5 tujuan, latar primary.50 + teks primary.700 + garis bawah
 * - 10.2 Ruang kerja pengelola: sidebar lebar 260px, breadcrumb pemisah chevron, kepala halaman
 * - 10.3 Adaptasi seluler: target sentuh 48px, garis 3px di sisi awal pada menu aktif
 * - 10.4 Panduan orientasi: aria-current="page", fokus masuk drawer saat dibuka, kembali ke pemicu saat ditutup
 */
export interface NavItem {
  label: string;
  href: string;
  active?: boolean;
  iconHtml?: string;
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

export interface AdminSidebarProps {
  brandName?: string;
  roleLabel: string;
  destinationSubtitle?: string;
  logoSrc?: string;
  items: NavItem[];
  logoutAction?: string;
  className?: string;
}

export interface BreadcrumbItem {
  label: string;
  href?: string;
}

export interface PageHeaderProps {
  title: string;
  subtitle?: string;
  metaText?: string;
  actionLabel?: string;
  actionHref?: string;
  className?: string;
}

export function renderNavbar(props: NavbarProps): string {
  const {
    brandName = 'PuncakGo',
    brandSubtitle = 'Wisata Desa Puncak Ratu · Pamekasan',
    logoSrc = '/static/img/logo-puncakgo.svg',
    items,
    ctaLabel = BUTTON_COPY_PRESETS.pesanTiket,
    ctaHref = '/pesan',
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
      <button type="button" class="pg-nav-toggle" data-pg-nav-toggle="pg-mobile-drawer" aria-expanded="false" aria-controls="pg-mobile-drawer" aria-label="Buka menu utama">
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

export function renderAdminSidebar(props: AdminSidebarProps): string {
  const {
    brandName = 'PuncakGo',
    roleLabel,
    destinationSubtitle = 'Desa Wisata Puncak Ratu',
    logoSrc = '/static/img/logo-puncakgo.svg',
    items,
    logoutAction = '/admin/logout',
    className,
  } = props;

  const links = items
    .map(
      (item) =>
        `<li><a href="${escapeHtml(item.href)}" class="${cn('pg-sidebar-link', item.active && 'is-active')}"${item.active ? ' aria-current="page"' : ''}>${item.iconHtml ? `<span aria-hidden="true">${item.iconHtml}</span>` : ''}<span>${escapeHtml(item.label)}</span></a></li>`,
    )
    .join('');

  return `<aside class="${cn('pg-admin-sidebar', className)}" aria-label="Navigasi ruang kerja pengelola">
  <a href="/admin/ringkasan" class="pg-brand">
    <img src="${escapeHtml(logoSrc)}" alt="Logo ${escapeHtml(brandName)}" width="36" height="36">
    <div class="pg-brand-title">${escapeHtml(brandName)}</div>
  </a>
  <div class="pg-sidebar-role">
    <strong class="type-button">${escapeHtml(roleLabel)}</strong>
    <span class="type-caption text-secondary">${escapeHtml(destinationSubtitle)}</span>
  </div>
  <ul class="pg-sidebar-nav">${links}</ul>
  <div class="pg-sidebar-footer">
    <a href="/" class="pg-sidebar-link" target="_blank" rel="noopener noreferrer">Lihat Situs Publik</a>
    <form action="${escapeHtml(logoutAction)}" method="post">
      <button type="submit" class="pg-btn pg-btn--outline pg-btn--full">Keluar</button>
    </form>
  </div>
</aside>`;
}

export function renderBreadcrumb(items: BreadcrumbItem[], className?: string): string {
  const rendered = items
    .map((item, idx) => {
      const isLast = idx === items.length - 1;
      const node =
        !isLast && item.href
          ? `<a href="${escapeHtml(item.href)}" class="pg-breadcrumb-link">${escapeHtml(item.label)}</a>`
          : `<span class="pg-breadcrumb-current"${isLast ? ' aria-current="page"' : ''}>${escapeHtml(item.label)}</span>`;
      const sep = !isLast
        ? `<span class="pg-breadcrumb-sep" aria-hidden="true">${UI_ICONS.chevronRight}</span>`
        : '';
      return node + sep;
    })
    .join('');

  return `<nav class="${cn('pg-breadcrumb', className)}" aria-label="Jejak halaman">${rendered}</nav>`;
}

export function renderPageHeader(props: PageHeaderProps): string {
  const action =
    props.actionLabel && props.actionHref
      ? renderButton({ label: props.actionLabel, href: props.actionHref, variant: 'outline' })
      : '';

  return `<section class="${cn('pg-page-header', props.className)}">
  <div class="pg-page-header-top">
    <div class="stack-2">
      <h1 class="type-h1">${escapeHtml(props.title)}</h1>
      ${props.subtitle ? `<p class="type-body text-secondary">${escapeHtml(props.subtitle)}</p>` : ''}
    </div>
    ${action}
  </div>
  ${props.metaText ? `<div class="pg-page-header-meta"><span>${escapeHtml(props.metaText)}</span></div>` : ''}
</section>`;
}

export function bindNavbar(root: ParentNode = document): void {
  root.querySelectorAll<HTMLButtonElement>('[data-pg-nav-toggle]').forEach((toggle) => {
    const targetId = toggle.dataset.pgNavToggle;
    if (!targetId) return;
    const drawer = document.getElementById(targetId);
    if (!drawer) return;

    const setOpen = (open: boolean): void => {
      drawer.hidden = !open;
      toggle.setAttribute('aria-expanded', String(open));
      toggle.setAttribute('aria-label', open ? 'Tutup menu utama' : 'Buka menu utama');
      toggle.innerHTML = open ? UI_ICONS.close : UI_ICONS.menu;

      if (open) {
        const firstInteractive = drawer.querySelector<HTMLElement>('a, button');
        firstInteractive?.focus();
      } else {
        toggle.focus();
      }
    };

    toggle.addEventListener('click', () => {
      const nextOpen = drawer.hidden;
      setOpen(nextOpen);
    });

    drawer.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && !drawer.hidden) {
        setOpen(false);
      }
    });
  });
}

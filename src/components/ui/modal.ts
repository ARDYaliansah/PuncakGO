import { renderButton } from './button';
import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen 12 — Modal & Dialog (Figma PuncakGo)
 *
 * Spesifikasi:
 * - Desktop: dialog terpusat, lebar maksimum 576px, radius.xl (24px), padding 24px, gap 16px, elevation.high
 * - Seluler (<= 640px): lembar bawah (bottom sheet), sudut atas 24px, inset 24px, ruang aman 32px di bawah
 * - Latar backdrop: neutral.900 / 40% (rgba(15, 23, 42, 0.40))
 * - Aksesibilitas: focus trap (Tab/Shift+Tab), fokus awal aman (Kembali/Periksa Lagi bukan tombol bahaya),
 *   tombol tutup berlabel "Tutup dialog", ESC/klik latar tidak mengonfirmasi aksi berbahaya,
 *   dan mengembalikan fokus ke tombol pemicu saat ditutup.
 */
export interface ModalProps {
  id: string;
  title: string;
  description?: string;
  bodyHtml?: string;
  iconVariant?: 'primary' | 'success' | 'danger' | 'information';
  primaryActionLabel?: string;
  primaryActionVariant?: 'primary' | 'danger' | 'success';
  secondaryActionLabel?: string;
  destructive?: boolean;
  open?: boolean;
  className?: string;
}

const openerMap = new Map<string, HTMLElement>();

function getFocusableElements(container: HTMLElement): HTMLElement[] {
  const selector =
    'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';
  return Array.from(container.querySelectorAll<HTMLElement>(selector)).filter(
    (el) => !el.hasAttribute('hidden') && el.offsetParent !== null,
  );
}

export function renderModal(props: ModalProps): string {
  const {
    id,
    title,
    description,
    bodyHtml = '',
    iconVariant = 'primary',
    primaryActionLabel = 'Saya Mengerti',
    primaryActionVariant = 'primary',
    secondaryActionLabel,
    destructive = primaryActionVariant === 'danger',
    open = false,
    className,
  } = props;

  const titleId = `${id}-title`;
  const descId = `${id}-desc`;

  const iconGlyph =
    iconVariant === 'danger'
      ? UI_ICONS.warningTriangle
      : iconVariant === 'success'
        ? UI_ICONS.checkCircle
        : UI_ICONS.ticket;

  const secondaryHtml = secondaryActionLabel
    ? renderButton({
        label: secondaryActionLabel,
        variant: 'outline',
        className: 'pg-modal-close-trigger pg-modal-safe-action',
      })
    : '';

  const primaryHtml = renderButton({
    label: primaryActionLabel,
    variant: primaryActionVariant,
    className: 'pg-modal-confirm-trigger',
  });

  return `<div id="${escapeHtml(id)}" class="${cn('pg-modal-backdrop', open && 'is-open', className)}" role="dialog" aria-modal="true" aria-labelledby="${escapeHtml(titleId)}"${description ? ` aria-describedby="${escapeHtml(descId)}"` : ''}${destructive ? ' data-pg-destructive="true"' : ''} ${open ? '' : 'hidden'}>
  <div class="pg-modal-dialog pg-elevation-high" tabindex="-1">
    <span class="pg-modal-handle" aria-hidden="true"></span>
    <div class="pg-modal-header">
      <div class="pg-modal-title-group">
        <span class="pg-modal-icon pg-modal-icon--${iconVariant}" aria-hidden="true">${iconGlyph}</span>
        <div class="stack-2" style="gap: 4px;">
          <h2 id="${escapeHtml(titleId)}" class="type-h3">${escapeHtml(title)}</h2>
          ${description ? `<p id="${escapeHtml(descId)}" class="type-body text-secondary">${escapeHtml(description)}</p>` : ''}
        </div>
      </div>
      <button type="button" class="pg-modal-close-btn" data-pg-close-modal="${escapeHtml(id)}" aria-label="Tutup dialog">
        ${UI_ICONS.close}
      </button>
    </div>
    ${bodyHtml ? `<div class="pg-modal-body">${bodyHtml}</div>` : ''}
    <div class="pg-modal-footer">
      ${secondaryHtml}
      ${primaryHtml}
    </div>
  </div>
</div>`;
}

export function openModal(modalId: string, trigger?: HTMLElement | null): void {
  const modal = document.getElementById(modalId);
  if (!modal) return;
  const active = trigger ?? (document.activeElement as HTMLElement | null);
  if (active) {
    openerMap.set(modalId, active);
  }
  modal.hidden = false;
  modal.classList.add('is-open');
  document.body.classList.add('pg-modal-open');

  const dialog = modal.querySelector<HTMLElement>('.pg-modal-dialog');
  if (!dialog) return;

  // Komponen 12.3: Fokus awal aman (tombol aman seperti Kembali/Periksa Lagi, bukan tombol bahaya)
  const safeFocus =
    dialog.querySelector<HTMLElement>('.pg-modal-safe-action') ??
    getFocusableElements(dialog).find((el) => !el.classList.contains('pg-btn--danger')) ??
    dialog;
  safeFocus.focus();
}

export function closeModal(modalId: string): void {
  const modal = document.getElementById(modalId);
  if (!modal) return;
  modal.classList.remove('is-open');
  modal.hidden = true;
  if (!document.querySelector('.pg-modal-backdrop.is-open')) {
    document.body.classList.remove('pg-modal-open');
  }

  const opener = openerMap.get(modalId);
  if (opener && typeof opener.focus === 'function') {
    opener.focus();
  }
  openerMap.delete(modalId);
}

/**
 * Menghubungkan tombol buka/tutup modal, focus trap Tab/Shift+Tab,
 * penutupan via backdrop/ESC yang aman, serta pengembalian fokus ke pemicu.
 */
export function bindModals(root: ParentNode = document): void {
  root.querySelectorAll<HTMLElement>('[data-pg-open-modal]').forEach((trigger) => {
    trigger.addEventListener('click', () => {
      const targetId = trigger.dataset.pgOpenModal;
      if (!targetId) return;

      const modal = document.getElementById(targetId);
      if (modal) {
        if (trigger.dataset.pgConfirmTitle) {
          const titleEl = modal.querySelector(`#${targetId}-title`);
          if (titleEl) titleEl.textContent = trigger.dataset.pgConfirmTitle;
        }
        if (trigger.dataset.pgConfirmMessage) {
          const descEl = modal.querySelector(`#${targetId}-desc`);
          if (descEl) descEl.textContent = trigger.dataset.pgConfirmMessage;
        }
      }
      openModal(targetId, trigger);
    });
  });

  root.querySelectorAll<HTMLElement>('[data-pg-close-modal]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const targetId = btn.dataset.pgCloseModal;
      if (targetId) closeModal(targetId);
    });
  });

  root.querySelectorAll<HTMLElement>('.pg-modal-backdrop').forEach((backdrop) => {
    backdrop.addEventListener('click', (event) => {
      if (event.target === backdrop) {
        closeModal(backdrop.id);
      }
    });

    backdrop.querySelectorAll<HTMLElement>('.pg-modal-close-trigger').forEach((btn) => {
      btn.addEventListener('click', () => closeModal(backdrop.id));
    });
  });

  document.addEventListener('keydown', (event) => {
    const openModals = Array.from(
      document.querySelectorAll<HTMLElement>('.pg-modal-backdrop.is-open'),
    );
    const activeModal = openModals[openModals.length - 1];
    if (!activeModal) return;

    if (event.key === 'Escape') {
      event.preventDefault();
      closeModal(activeModal.id);
      return;
    }

    if (event.key === 'Tab') {
      const dialog = activeModal.querySelector<HTMLElement>('.pg-modal-dialog');
      if (!dialog) return;
      const focusables = getFocusableElements(dialog);
      if (focusables.length === 0) {
        event.preventDefault();
        dialog.focus();
        return;
      }
      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }
  });
}

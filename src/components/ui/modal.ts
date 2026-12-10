import { renderButton } from './button';
import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen Modal & Dialog (Figma PuncakGo — Komponen 04 & 05)
 *
 * Spesifikasi:
 * - Border-radius: 24px (radius.xl)
 * - Elevasi: elevation.high (0 24px 48px 0 rgba(15, 23, 42, 0.16))
 * - Backdrop redup: rgba(15, 23, 42, 0.56)
 * - Padding: 24px (space.6), Gap: 16px (space.4)
 */
export interface ModalProps {
  id: string;
  title: string;
  description?: string;
  bodyHtml?: string;
  primaryActionLabel?: string;
  primaryActionVariant?: 'primary' | 'danger' | 'success';
  secondaryActionLabel?: string;
  open?: boolean;
  className?: string;
}

export function renderModal(props: ModalProps): string {
  const {
    id,
    title,
    description,
    bodyHtml = '',
    primaryActionLabel = 'Saya Mengerti',
    primaryActionVariant = 'primary',
    secondaryActionLabel,
    open = false,
    className,
  } = props;

  const titleId = `${id}-title`;
  const descId = `${id}-desc`;

  const secondaryHtml = secondaryActionLabel
    ? renderButton({
        label: secondaryActionLabel,
        variant: 'outline',
        className: 'pg-modal-close-trigger',
      })
    : '';

  const primaryHtml = renderButton({
    label: primaryActionLabel,
    variant: primaryActionVariant,
    className: 'pg-modal-confirm-trigger',
  });

  return `<div id="${escapeHtml(id)}" class="${cn('pg-modal-backdrop', open && 'is-open', className)}" role="dialog" aria-modal="true" aria-labelledby="${escapeHtml(titleId)}"${description ? ` aria-describedby="${escapeHtml(descId)}"` : ''} ${open ? '' : 'hidden'}>
  <div class="pg-modal-dialog pg-elevation-high" tabindex="-1">
    <div class="pg-modal-header">
      <h2 id="${escapeHtml(titleId)}" class="type-h3">${escapeHtml(title)}</h2>
      <button type="button" class="pg-modal-close-btn" data-pg-close-modal="${escapeHtml(id)}" aria-label="Tutup dialog">
        ${UI_ICONS.close}
      </button>
    </div>
    ${description ? `<p id="${escapeHtml(descId)}" class="type-body text-secondary">${escapeHtml(description)}</p>` : ''}
    ${bodyHtml ? `<div class="pg-modal-body">${bodyHtml}</div>` : ''}
    <div class="pg-modal-footer">
      ${secondaryHtml}
      ${primaryHtml}
    </div>
  </div>
</div>`;
}

export function openModal(modalId: string): void {
  const modal = document.getElementById(modalId);
  if (!modal) return;
  modal.hidden = false;
  modal.classList.add('is-open');
  document.body.classList.add('pg-modal-open');
  const dialog = modal.querySelector<HTMLElement>('.pg-modal-dialog');
  dialog?.focus();
}

export function closeModal(modalId: string): void {
  const modal = document.getElementById(modalId);
  if (!modal) return;
  modal.classList.remove('is-open');
  modal.hidden = true;
  document.body.classList.remove('pg-modal-open');
}

/**
 * Menghubungkan tombol buka/tutup modal, penutupan via backdrop/ESC,
 * serta konfirmasi wajib untuk tombol danger.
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
      openModal(targetId);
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
    if (event.key !== 'Escape') return;
    document.querySelectorAll<HTMLElement>('.pg-modal-backdrop.is-open').forEach((modal) => {
      closeModal(modal.id);
    });
  });
}

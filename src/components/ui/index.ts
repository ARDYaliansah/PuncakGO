export { UI_ICONS, cn, escapeHtml } from './utils';
export {
  ELEVATION_TOKENS,
  renderCard,
  renderFlatContainer,
  type CardProps,
  type ElevationLevel,
  type FlatContainerProps,
} from './elevation';
export {
  BUTTON_COPY_PRESETS,
  renderButton,
  setButtonLoading,
  type ButtonProps,
  type ButtonVariant,
} from './button';
export {
  INPUT_VARIANT_PRESETS,
  bindFormInputs,
  renderFormInput,
  validateInputValue,
  type FormInputProps,
  type InputValidationState,
  type InputVariant,
  type ValidationResult,
} from './form-inputs';
export { renderBadge, type BadgeProps, type BadgeVariant } from './badge';
export {
  bindModals,
  closeModal,
  openModal,
  renderModal,
  type ModalProps,
} from './modal';
export {
  bindNavbar,
  renderNavbar,
  type NavItem,
  type NavbarProps,
} from './navbar';
export { renderFooter, type FooterProps } from './footer';

import { bindFormInputs } from './form-inputs';
import { bindModals } from './modal';
import { bindNavbar } from './navbar';

/**
 * Menginisialisasi seluruh interaksi pustaka komponen UI PuncakGo pada dokumen aktif.
 */
export function initPuncakGoUI(root: ParentNode = document): void {
  bindNavbar(root);
  bindFormInputs(root);
  bindModals(root);
}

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
export {
  STATUS_BADGE_CATALOG,
  renderBadge,
  renderStatusBadge,
  type BadgeProps,
  type BadgeVariant,
  type StatusBadgeKey,
  type StatusBadgeSpec,
  type StatusContext,
} from './badge';
export {
  renderFasilitasCard,
  renderHargaCard,
  renderPemesananCard,
  renderStatistikCard,
  renderUlasanCard,
  renderWisataCard,
  type CardKeyValueRow,
  type FasilitasCardProps,
  type HargaCardProps,
  type PemesananCardProps,
  type StatistikCardProps,
  type UlasanCardProps,
  type WisataCardProps,
} from './card';
export {
  bindModals,
  closeModal,
  openModal,
  renderModal,
  type ModalProps,
} from './modal';
export {
  bindNavbar,
  renderAdminSidebar,
  renderBreadcrumb,
  renderNavbar,
  renderPageHeader,
  type AdminSidebarProps,
  type BreadcrumbItem,
  type NavItem,
  type NavbarProps,
  type PageHeaderProps,
} from './navbar';
export {
  bindDataTables,
  renderDataTable,
  renderTableEmptyState,
  renderTableLoadingState,
  renderTablePagination,
  type DataTableProps,
  type TableColumn,
  type TableRowData,
} from './table';
export { renderFooter, type FooterProps } from './footer';

import { bindFormInputs } from './form-inputs';
import { bindModals } from './modal';
import { bindNavbar } from './navbar';
import { bindDataTables } from './table';

/**
 * Menginisialisasi seluruh interaksi pustaka komponen UI PuncakGo pada dokumen aktif.
 */
export function initPuncakGoUI(root: ParentNode = document): void {
  bindNavbar(root);
  bindFormInputs(root);
  bindDataTables(root);
  bindModals(root);
}

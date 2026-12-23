import { renderButton } from './button';
import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen 11 — Tabel (Figma PuncakGo)
 *
 * Spesifikasi:
 * - Tinggi baris 52px, isi 14/20, header 12/16 SemiBold, tabular-nums untuk angka/tanggal
 * - Mendukung seleksi baris opsional (latar primary.50 saat terpilih)
 * - Keadaan kosong ("Tidak ada data yang cocok" + "Hapus filter") dan keadaan memuat (skeleton)
 * - Transformasi ke kartu berpasangan pada layar seluler
 */
export interface TableColumn {
  key: string;
  label: string;
  tabular?: boolean;
}

export interface TableRowData {
  id: string;
  selected?: boolean;
  cellsHtml: Record<string, string>;
  mobilePairs: Array<{ label: string; valueHtml: string }>;
  mobileStatusHtml?: string;
  mobileActionHtml?: string;
}

export interface DataTableProps {
  id: string;
  title: string;
  subtitle?: string;
  columns: TableColumn[];
  rows: TableRowData[];
  selectable?: boolean;
  page?: number;
  totalPages?: number;
  totalCount?: number;
  emptyResetHref?: string;
  className?: string;
}

export function renderTableEmptyState(resetHref?: string): string {
  const action = resetHref
    ? renderButton({ label: 'Hapus filter', href: resetHref, variant: 'outline' })
    : renderButton({ label: 'Hapus filter', type: 'button', variant: 'outline' });

  return `<div class="pg-table-empty">
  <span class="pg-table-empty-icon" aria-hidden="true">${UI_ICONS.search}</span>
  <h3 class="type-h3">Tidak ada data yang cocok</h3>
  <p class="type-body text-secondary">Coba kata kunci lain atau hapus filter tanggal dan status.</p>
  <div>${action}</div>
</div>`;
}

export function renderTableLoadingState(label = 'Memuat data pemesanan...'): string {
  const skeletonRows = Array.from({ length: 3 })
    .map(
      () =>
        `<div class="pg-skeleton-row"><div class="pg-skeleton-bar"></div><div class="pg-skeleton-bar"></div><div class="pg-skeleton-bar"></div></div>`,
    )
    .join('');

  return `<div class="pg-table-loading" role="status" aria-live="polite">
  <div class="pg-table-loading-head">${UI_ICONS.spinner}<span>${escapeHtml(label)}</span></div>
  ${skeletonRows}
  <p class="type-caption text-secondary">Tunggu hingga data siap; aksi tabel belum tersedia.</p>
</div>`;
}

export function renderTablePagination(
  page: number,
  totalPages: number,
  shownCount: number,
  totalCount: number,
): string {
  const prevDisabled = page <= 1 ? ' disabled aria-disabled="true"' : '';
  const nextDisabled = page >= totalPages ? ' disabled aria-disabled="true"' : '';

  return `<div class="pg-table-pagination">
  <span class="type-caption text-secondary pg-tabular">Menampilkan ${shownCount} dari ${totalCount} data · Halaman ${page} dari ${totalPages}</span>
  <div class="pg-page-controls">
    <button type="button" class="pg-page-btn"${prevDisabled}>Sebelumnya</button>
    <span class="pg-page-btn is-active pg-tabular" aria-current="page">${page}</span>
    <button type="button" class="pg-page-btn"${nextDisabled}>Berikutnya</button>
  </div>
</div>`;
}

export function renderDataTable(props: DataTableProps): string {
  const {
    id,
    title,
    subtitle,
    columns,
    rows,
    selectable = false,
    page = 1,
    totalPages = 1,
    totalCount = rows.length,
    emptyResetHref,
    className,
  } = props;

  const headerCheckbox = selectable
    ? `<th scope="col"><input type="checkbox" class="pg-checkbox" data-pg-select-all="${escapeHtml(id)}" aria-label="Pilih semua baris"></th>`
    : '';
  const headerCells = columns
    .map((col) => `<th scope="col">${escapeHtml(col.label)}</th>`)
    .join('');

  const desktopBody =
    rows.length === 0
      ? renderTableEmptyState(emptyResetHref)
      : `<div class="pg-table-desktop">
  <table class="pg-table" data-pg-table="${escapeHtml(id)}">
    <thead><tr>${headerCheckbox}${headerCells}</tr></thead>
    <tbody>
      ${rows
        .map((row) => {
          const selectCell = selectable
            ? `<td><input type="checkbox" class="pg-checkbox" data-pg-row-select="${escapeHtml(id)}" data-row-id="${escapeHtml(row.id)}"${row.selected ? ' checked' : ''} aria-label="Pilih baris ${escapeHtml(row.id)}"></td>`
            : '';
          const cells = columns
            .map(
              (col) =>
                `<td${col.tabular ? ' class="pg-tabular"' : ''}>${row.cellsHtml[col.key] ?? ''}</td>`,
            )
            .join('');
          return `<tr data-pg-row-id="${escapeHtml(row.id)}"${row.selected ? ' class="is-selected"' : ''}>${selectCell}${cells}</tr>`;
        })
        .join('')}
    </tbody>
  </table>
</div>
<div class="pg-table-mobile">
  ${rows
    .map((row) => {
      const pairs = row.mobilePairs
        .map(
          (pair) =>
            `<div class="pg-summary-row"><span class="text-secondary">${escapeHtml(pair.label)}</span><strong>${pair.valueHtml}</strong></div>`,
        )
        .join('');
      return `<article class="${cn('pg-table-mobile-card', row.selected && 'is-selected')}" data-pg-mobile-row-id="${escapeHtml(row.id)}">
    <div class="pg-summary-row">
      <strong class="pg-code-mono">${escapeHtml(row.id)}</strong>
      ${row.mobileStatusHtml ?? ''}
    </div>
    ${pairs}
    ${row.mobileActionHtml ? `<div>${row.mobileActionHtml}</div>` : ''}
  </article>`;
    })
    .join('')}
</div>`;

  return `<section class="${cn('pg-table-card', className)}" id="${escapeHtml(id)}">
  <div class="pg-table-card-header">
    <div class="stack-2" style="gap: 2px;">
      <h2 class="type-h3">${escapeHtml(title)}</h2>
      ${subtitle ? `<p class="type-caption text-secondary">${escapeHtml(subtitle)}</p>` : ''}
    </div>
    <span class="type-caption text-secondary pg-tabular">${totalCount} data ditemukan</span>
  </div>
  ${desktopBody}
  ${rows.length > 0 ? renderTablePagination(page, totalPages, rows.length, totalCount) : ''}
</section>`;
}

export function bindDataTables(root: ParentNode = document): void {
  root.querySelectorAll<HTMLInputElement>('[data-pg-select-all]').forEach((master) => {
    const tableId = master.dataset.pgSelectAll;
    if (!tableId) return;
    const rowBoxes = root.querySelectorAll<HTMLInputElement>(
      `[data-pg-row-select="${tableId}"]`,
    );

    const syncRowClass = (box: HTMLInputElement): void => {
      const row = box.closest('tr');
      row?.classList.toggle('is-selected', box.checked);
      const rowId = box.dataset.rowId;
      if (rowId) {
        const mobileCard = root.querySelector<HTMLElement>(
          `[data-pg-mobile-row-id="${rowId}"]`,
        );
        mobileCard?.classList.toggle('is-selected', box.checked);
      }
    };

    master.addEventListener('change', () => {
      rowBoxes.forEach((box) => {
        box.checked = master.checked;
        syncRowClass(box);
      });
    });

    rowBoxes.forEach((box) => {
      box.addEventListener('change', () => {
        syncRowClass(box);
        const allChecked = Array.from(rowBoxes).every((item) => item.checked);
        master.checked = rowBoxes.length > 0 && allChecked;
      });
    });
  });
}

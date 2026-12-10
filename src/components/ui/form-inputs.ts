import { UI_ICONS, cn, escapeHtml } from './utils';

/**
 * Komponen 07 — Form Inputs (Figma PuncakGo)
 *
 * Spesifikasi:
 * - Tinggi tetap: 48px
 * - Inset horizontal: 16px (space.4)
 * - Border-radius: 8px (radius.sm)
 * - Jarak label ke input: 8px (space.2)
 * - 7 varian spesifik PuncakGo + validasi non-blocking (feedback hijau #15803D saat valid,
 *   pesan perbaikan merah #BE123C saat tidak valid).
 */
export type InputVariant =
  | 'nama_pengguna'
  | 'email'
  | 'nomor_telepon'
  | 'tanggal_kunjungan'
  | 'jumlah_tiket'
  | 'pencarian_wisata'
  | 'kata_sandi';

export type InputValidationState = 'idle' | 'valid' | 'error';

export interface ValidationResult {
  state: InputValidationState;
  message: string;
}

export interface FormInputProps {
  id: string;
  name: string;
  variant: InputVariant;
  label?: string;
  placeholder?: string;
  value?: string;
  helperText?: string;
  errorText?: string;
  validText?: string;
  required?: boolean;
  disabled?: boolean;
  min?: string;
  max?: string;
  autocomplete?: string;
  className?: string;
}

interface VariantPreset {
  inputType: 'text' | 'email' | 'tel' | 'date' | 'number' | 'search' | 'password';
  defaultLabel: string;
  defaultPlaceholder: string;
  defaultHelper: string;
  defaultValidText: string;
  defaultAutocomplete: string;
  leadingIcon?: string;
  trailingIcon?: string;
  hasPasswordToggle?: boolean;
  inputMode?: string;
}

export const INPUT_VARIANT_PRESETS: Record<InputVariant, VariantPreset> = {
  nama_pengguna: {
    inputType: 'text',
    defaultLabel: 'Nama lengkap',
    defaultPlaceholder: 'Masukkan nama lengkap Anda',
    defaultHelper: 'Gunakan nama asli untuk keperluan konfirmasi e-ticket.',
    defaultValidText: 'Nama lengkap sudah sesuai.',
    defaultAutocomplete: 'name',
  },
  email: {
    inputType: 'email',
    defaultLabel: 'Email',
    defaultPlaceholder: 'contoh@email.id',
    defaultHelper: 'Konfirmasi pemesanan dan e-ticket akan dikirim ke email ini.',
    defaultValidText: 'Format alamat email sudah valid.',
    defaultAutocomplete: 'email',
    inputMode: 'email',
  },
  nomor_telepon: {
    inputType: 'tel',
    defaultLabel: 'Nomor telepon / WhatsApp',
    defaultPlaceholder: '081234567890',
    defaultHelper: 'Masukkan 10–13 digit nomor aktif untuk koordinasi kunjungan.',
    defaultValidText: 'Nomor telepon siap dihubungi.',
    defaultAutocomplete: 'tel',
    inputMode: 'numeric',
  },
  tanggal_kunjungan: {
    inputType: 'date',
    defaultLabel: 'Tanggal kunjungan',
    defaultPlaceholder: 'Pilih tanggal kunjungan',
    defaultHelper: 'Jam operasional Puncak Ratu: setiap hari 07.00 – 17.30 WIB.',
    defaultValidText: 'Tanggal kunjungan tersedia.',
    defaultAutocomplete: 'off',
    trailingIcon: UI_ICONS.calendar,
  },
  jumlah_tiket: {
    inputType: 'number',
    defaultLabel: 'Jumlah tiket',
    defaultPlaceholder: 'Masukkan jumlah tiket',
    defaultHelper: 'Minimal 1 tiket per pemesanan.',
    defaultValidText: 'Jumlah tiket valid.',
    defaultAutocomplete: 'off',
    inputMode: 'numeric',
  },
  pencarian_wisata: {
    inputType: 'search',
    defaultLabel: 'Pencarian wisata',
    defaultPlaceholder: 'Cari spot foto, fasilitas, atau UMKM Puncak Ratu',
    defaultHelper: 'Ketik minimal 2 karakter untuk menyaring informasi wisata.',
    defaultValidText: 'Kata kunci pencarian siap digunakan.',
    defaultAutocomplete: 'off',
    leadingIcon: UI_ICONS.search,
  },
  kata_sandi: {
    inputType: 'password',
    defaultLabel: 'Kata sandi',
    defaultPlaceholder: 'Masukkan kata sandi',
    defaultHelper: 'Minimal 8 karakter untuk keamanan akun pengelola.',
    defaultValidText: 'Panjang kata sandi sudah memenuhi syarat.',
    defaultAutocomplete: 'current-password',
    hasPasswordToggle: true,
  },
};

/**
 * Validasi non-blocking sesuai aturan Komponen 07 Figma PuncakGo.
 */
export function validateInputValue(
  variant: InputVariant,
  rawValue: string,
  required = true,
): ValidationResult {
  const value = rawValue.trim();

  if (value === '') {
    if (!required) {
      return { state: 'idle', message: '' };
    }
    const preset = INPUT_VARIANT_PRESETS[variant];
    return {
      state: 'error',
      message: `Kesalahan: ${preset.defaultLabel} wajib diisi.`,
    };
  }

  switch (variant) {
    case 'nama_pengguna': {
      if (value.length < 3) {
        return {
          state: 'error',
          message: 'Kesalahan: Masukkan minimal 3 karakter.',
        };
      }
      return { state: 'valid', message: INPUT_VARIANT_PRESETS.nama_pengguna.defaultValidText };
    }
    case 'email': {
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;
      if (!emailRegex.test(value)) {
        return {
          state: 'error',
          message: 'Kesalahan: Masukkan alamat email yang valid (contoh: nama@email.id).',
        };
      }
      return { state: 'valid', message: INPUT_VARIANT_PRESETS.email.defaultValidText };
    }
    case 'nomor_telepon': {
      const digitsOnly = value.replace(/[\s\-()+]/g, '');
      if (!/^\d{10,13}$/.test(digitsOnly)) {
        return {
          state: 'error',
          message: 'Kesalahan: Nomor telepon harus 10–13 digit.',
        };
      }
      return { state: 'valid', message: INPUT_VARIANT_PRESETS.nomor_telepon.defaultValidText };
    }
    case 'tanggal_kunjungan': {
      const parsed = new Date(`${value}T00:00:00`);
      if (Number.isNaN(parsed.getTime())) {
        return {
          state: 'error',
          message: 'Kesalahan: Pilih tanggal kunjungan yang valid.',
        };
      }
      const today = new Date();
      today.setHours(0, 0, 0, 0);
      if (parsed < today) {
        return {
          state: 'error',
          message: 'Kesalahan: Pilih tanggal kunjungan hari ini atau mendatang.',
        };
      }
      return { state: 'valid', message: INPUT_VARIANT_PRESETS.tanggal_kunjungan.defaultValidText };
    }
    case 'jumlah_tiket': {
      const num = Number(value);
      if (!Number.isInteger(num) || num < 1) {
        return {
          state: 'error',
          message: 'Kesalahan: Jumlah tiket minimal 1.',
        };
      }
      if (num > 100) {
        return {
          state: 'error',
          message: 'Kesalahan: Pemesanan di atas 100 tiket silakan hubungi pengelola via WhatsApp.',
        };
      }
      return { state: 'valid', message: INPUT_VARIANT_PRESETS.jumlah_tiket.defaultValidText };
    }
    case 'pencarian_wisata': {
      if (value.length < 2) {
        return {
          state: 'error',
          message: 'Kesalahan: Masukkan minimal 2 karakter pencarian.',
        };
      }
      return { state: 'valid', message: INPUT_VARIANT_PRESETS.pencarian_wisata.defaultValidText };
    }
    case 'kata_sandi': {
      if (value.length < 8) {
        return {
          state: 'error',
          message: 'Kesalahan: Kata sandi minimal 8 karakter.',
        };
      }
      return { state: 'valid', message: INPUT_VARIANT_PRESETS.kata_sandi.defaultValidText };
    }
  }
}

export function renderFormInput(props: FormInputProps): string {
  const preset = INPUT_VARIANT_PRESETS[props.variant];
  const label = props.label ?? preset.defaultLabel;
  const placeholder = props.placeholder ?? preset.defaultPlaceholder;
  const helper = props.helperText ?? preset.defaultHelper;
  const required = props.required ?? props.variant !== 'pencarian_wisata';
  const feedbackId = `${props.id}-feedback`;

  const initialState: InputValidationState = props.errorText
    ? 'error'
    : props.validText
      ? 'valid'
      : 'idle';

  const hasLeading = Boolean(preset.leadingIcon);
  const hasTrailing = Boolean(preset.trailingIcon || preset.hasPasswordToggle);

  const inputClasses = cn(
    'pg-input',
    hasLeading && 'pg-input--has-leading',
    hasTrailing && 'pg-input--has-trailing',
    props.variant === 'tanggal_kunjungan' && 'pg-input--date',
    initialState === 'error' && 'is-error',
    initialState === 'valid' && 'is-valid',
  );

  const attrs: string[] = [
    `id="${escapeHtml(props.id)}"`,
    `name="${escapeHtml(props.name)}"`,
    `type="${preset.inputType}"`,
    `class="${inputClasses}"`,
    `placeholder="${escapeHtml(placeholder)}"`,
    `autocomplete="${escapeHtml(props.autocomplete ?? preset.defaultAutocomplete)}"`,
    `aria-describedby="${escapeHtml(feedbackId)}"`,
    `data-pg-input="${props.variant}"`,
    `data-pg-helper="${escapeHtml(helper)}"`,
  ];

  if (preset.inputMode) attrs.push(`inputmode="${preset.inputMode}"`);
  if (props.value !== undefined) attrs.push(`value="${escapeHtml(props.value)}"`);
  if (required) attrs.push('required');
  if (props.disabled) attrs.push('disabled');
  if (props.variant === 'jumlah_tiket') {
    attrs.push(`min="${escapeHtml(props.min ?? '1')}"`);
    attrs.push(`max="${escapeHtml(props.max ?? '100')}"`);
  } else {
    if (props.min) attrs.push(`min="${escapeHtml(props.min)}"`);
    if (props.max) attrs.push(`max="${escapeHtml(props.max)}"`);
  }
  if (initialState === 'error') attrs.push('aria-invalid="true"');

  const feedbackClass =
    initialState === 'error'
      ? 'pg-field-feedback is-error'
      : initialState === 'valid'
        ? 'pg-field-feedback is-valid'
        : 'pg-field-feedback';
  const feedbackMessage =
    initialState === 'error'
      ? (props.errorText ?? '')
      : initialState === 'valid'
        ? (props.validText ?? preset.defaultValidText)
        : helper;

  const passwordToggleHtml = preset.hasPasswordToggle
    ? `<button type="button" class="pg-input-action" data-pg-toggle-password="${escapeHtml(props.id)}" aria-label="Tampilkan kata sandi" aria-pressed="false">${UI_ICONS.eye}</button>`
    : '';

  const trailingIconHtml =
    !preset.hasPasswordToggle && preset.trailingIcon
      ? `<span class="pg-input-icon pg-input-icon--trailing" aria-hidden="true">${preset.trailingIcon}</span>`
      : '';

  const leadingIconHtml = preset.leadingIcon
    ? `<span class="pg-input-icon pg-input-icon--leading" aria-hidden="true">${preset.leadingIcon}</span>`
    : '';

  return `<div class="${cn('pg-field', props.className)}">
  <label for="${escapeHtml(props.id)}" class="pg-field-label">${escapeHtml(label)}${required ? '<span class="pg-required" aria-hidden="true"> *</span>' : ''}</label>
  <div class="pg-input-wrap">
    ${leadingIconHtml}
    <input ${attrs.join(' ')}>
    ${trailingIconHtml}
    ${passwordToggleHtml}
  </div>
  <p id="${escapeHtml(feedbackId)}" class="${feedbackClass}" aria-live="polite">${escapeHtml(feedbackMessage)}</p>
</div>`;
}

/**
 * Mengaktifkan validasi tidak menghalangi (on blur & saat mengetik setelah pernah disentuh)
 * serta tombol toggle lihat/sembunyikan kata sandi pada dokumen.
 */
export function bindFormInputs(root: ParentNode = document): void {
  const inputs = root.querySelectorAll<HTMLInputElement>('input[data-pg-input]');
  inputs.forEach((input) => {
    const variant = input.dataset.pgInput as InputVariant | undefined;
    if (!variant || !(variant in INPUT_VARIANT_PRESETS)) {
      return;
    }

    const applyValidation = (showEmptyError: boolean): void => {
      const feedbackEl = document.getElementById(`${input.id}-feedback`);
      const helperText = input.dataset.pgHelper ?? '';

      if (!showEmptyError && input.value.trim() === '') {
        input.classList.remove('is-error', 'is-valid');
        input.removeAttribute('aria-invalid');
        if (feedbackEl) {
          feedbackEl.className = 'pg-field-feedback';
          feedbackEl.textContent = helperText;
        }
        return;
      }

      const result = validateInputValue(variant, input.value, input.required);
      input.classList.toggle('is-error', result.state === 'error');
      input.classList.toggle('is-valid', result.state === 'valid');

      if (result.state === 'error') {
        input.setAttribute('aria-invalid', 'true');
      } else {
        input.removeAttribute('aria-invalid');
      }

      if (feedbackEl) {
        if (result.state === 'error') {
          feedbackEl.className = 'pg-field-feedback is-error';
          feedbackEl.textContent = result.message;
        } else if (result.state === 'valid') {
          feedbackEl.className = 'pg-field-feedback is-valid';
          feedbackEl.textContent = result.message;
        } else {
          feedbackEl.className = 'pg-field-feedback';
          feedbackEl.textContent = helperText;
        }
      }
    };

    input.addEventListener('blur', () => {
      input.dataset.pgTouched = 'true';
      applyValidation(true);
    });

    input.addEventListener('input', () => {
      if (input.dataset.pgTouched === 'true' || input.value.trim() !== '') {
        applyValidation(false);
      }
    });
  });

  const toggles = root.querySelectorAll<HTMLButtonElement>('[data-pg-toggle-password]');
  toggles.forEach((toggle) => {
    toggle.addEventListener('click', () => {
      const targetId = toggle.dataset.pgTogglePassword;
      if (!targetId) return;
      const target = document.getElementById(targetId) as HTMLInputElement | null;
      if (!target) return;

      const showing = target.type === 'text';
      target.type = showing ? 'password' : 'text';
      toggle.setAttribute('aria-pressed', String(!showing));
      toggle.setAttribute('aria-label', showing ? 'Tampilkan kata sandi' : 'Sembunyikan kata sandi');
      toggle.innerHTML = showing ? UI_ICONS.eye : UI_ICONS.eyeOff;
    });
  });
}

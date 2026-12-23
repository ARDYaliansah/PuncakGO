import type { Config } from 'tailwindcss';

/**
 * Konfigurasi Design System Figma PuncakGo — Fondasi v0.1 + Komponen 08–12
 * Wisata Desa Puncak Ratu (Desa Tebul Barat, Kec. Pegantenan, Kab. Pamekasan)
 *
 * Catatan Aksesibilitas (WCAG AA >= 4.5:1):
 * - Hindari teks putih (#FFFFFF) di atas shade 300–500.
 * - Gunakan primary.700 (#047857) sebagai warna aksi utama (rasio 5.48:1 dengan neutral.0).
 * - Gunakan information.700 (#1D4ED8) sebagai indikator fokus 2px dengan offset 2px.
 */
const config: Config = {
  content: [
    './web/templates/**/*.html',
    './web/static/**/*.js',
    './src/**/*.{ts,tsx}',
    './internal/**/*.go',
  ],
  theme: {
    extend: {
      colors: {
        // 6 Keluarga Warna + Neutral.0 (Exact Figma Color Tokens)
        primary: {
          50: '#ECFDF5',
          100: '#D1FAE5',
          200: '#A7F3D0',
          300: '#6EE7B7',
          400: '#34D399',
          500: '#10B981',
          600: '#059669',
          700: '#047857', // Action Primary
          800: '#065F46',
          900: '#064E3B',
        },
        success: {
          50: '#F0FDF4',
          100: '#DCFCE7',
          200: '#BBF7D0',
          300: '#86EFAC',
          400: '#4ADE80',
          500: '#22C55E',
          600: '#16A34A',
          700: '#15803D',
          800: '#166534',
          900: '#14532D',
        },
        warning: {
          50: '#FFFBEB',
          100: '#FEF3C7',
          200: '#FDE68A',
          300: '#FCD34D',
          400: '#FBBF24',
          500: '#F59E0B',
          600: '#D97706',
          700: '#B45309',
          800: '#92400E',
          900: '#78350F',
        },
        danger: {
          50: '#FFF1F2',
          100: '#FFE4E6',
          200: '#FECDD3',
          300: '#FDA4AF',
          400: '#FB7185',
          500: '#F43F5E',
          600: '#E11D48',
          700: '#BE123C',
          800: '#9F1239',
          900: '#881337',
        },
        information: {
          50: '#EFF6FF',
          100: '#DBEAFE',
          200: '#BFDBFE',
          300: '#93C5FD',
          400: '#60A5FA',
          500: '#3B82F6',
          600: '#2563EB',
          700: '#1D4ED8', // Focus Indicator
          800: '#1E40AF',
          900: '#1E3A8A',
        },
        neutral: {
          0: '#FFFFFF',
          50: '#F8FAFC',
          100: '#F1F5F9',
          200: '#E2E8F0',
          300: '#CBD5E1',
          400: '#94A3B8',
          500: '#64748B', // Garis input
          600: '#475569', // Teks sekunder
          700: '#334155',
          800: '#1E293B',
          900: '#0F172A', // Teks utama
        },
        // Token Semantik (Pasangan Kontras WCAG AA >= 4.5:1)
        action: {
          primary: 'var(--action-primary-bg)',
          'primary-text': 'var(--action-primary-text)',
          'primary-hover': 'var(--color-primary-800)',
          'primary-active': 'var(--color-primary-900)',
        },
        feedback: {
          'success-bg': 'var(--feedback-success-bg)',
          'success-text': 'var(--feedback-success-text)',
          'warning-bg': 'var(--feedback-warning-bg)',
          'warning-text': 'var(--feedback-warning-text)',
          'danger-bg': 'var(--feedback-danger-bg)',
          'danger-text': 'var(--feedback-danger-text)',
          'information-bg': 'var(--feedback-information-bg)',
          'information-text': 'var(--feedback-information-text)',
          'neutral-bg': 'var(--feedback-neutral-bg)',
          'neutral-text': 'var(--feedback-neutral-text)',
        },
        surface: {
          page: 'var(--color-neutral-50)',
          card: 'var(--color-neutral-0)',
          muted: 'var(--color-neutral-100)',
        },
      },

      // Typography Scale (Google Fonts "Inter")
      fontFamily: {
        sans: ['Inter', 'system-ui', '-apple-system', 'BlinkMacSystemFont', 'Segoe UI', 'sans-serif'],
      },
      fontSize: {
        display: ['48px', { lineHeight: '56px', fontWeight: '600', letterSpacing: '0em' }],
        h1: ['36px', { lineHeight: '44px', fontWeight: '600', letterSpacing: '0em' }],
        h2: ['28px', { lineHeight: '36px', fontWeight: '600', letterSpacing: '0em' }],
        h3: ['20px', { lineHeight: '32px', fontWeight: '600', letterSpacing: '0em' }],
        'body-lg': ['18px', { lineHeight: '28px', fontWeight: '400', letterSpacing: '0em' }],
        body: ['16px', { lineHeight: '24px', fontWeight: '400', letterSpacing: '0em' }],
        caption: ['12px', { lineHeight: '16px', fontWeight: '400', letterSpacing: '0em' }],
        button: ['14px', { lineHeight: '20px', fontWeight: '600', letterSpacing: '0em' }],
      },

      // Spacing Scale (Basis 4px — Exact Figma Tokens)
      spacing: {
        'space-0': '0px',
        'space-1': '4px',
        'space-2': '8px',
        'space-3': '12px',
        'space-4': '16px',
        'space-5': '20px',
        'space-6': '24px',
        'space-8': '32px',
        'space-10': '40px',
        'space-12': '48px',
        'space-16': '64px',
        'space-20': '80px',
      },

      // Border Radius (Exact Figma Tokens)
      borderRadius: {
        none: '0px',      // radius.none — tabel/pemisah
        xs: '4px',        // radius.xs   — tag ringkas
        sm: '8px',        // radius.sm   — tombol & input
        md: '12px',       // radius.md   — panel ringkas
        lg: '16px',       // radius.lg   — kartu informasi
        xl: '24px',       // radius.xl   — modal/dialog
        full: '999px',    // radius.full — badge/avatar
      },

      // Elevation / Bayangan (Komponen 05 — neutral.900 #0F172A)
      boxShadow: {
        'elevation-light': '0 2px 8px 0 rgba(15, 23, 42, 0.06)',
        'elevation-medium': '0 8px 24px 0 rgba(15, 23, 42, 0.10)',
        'elevation-high': '0 24px 48px 0 rgba(15, 23, 42, 0.16)',
      },

      // Batas keterbacaan paragraf & ukuran komponen Figma 08–12
      maxWidth: {
        prose: '70ch',
        modal: '576px',
      },
      width: {
        sidebar: '260px',
      },
      height: {
        badge: '28px',
        navbar: '80px',
        'table-row': '52px',
      },
    },
  },
  plugins: [],
};

export default config;

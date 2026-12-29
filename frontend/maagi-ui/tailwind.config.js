/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        // Role colours (DS). `line` = default border (#E2E8F0), `surface` = card/page grounds.
        line: { DEFAULT: '#e2e8f0', strong: '#cbd5e1' },
        surface: { DEFAULT: '#ffffff', muted: '#f8fafc', selected: '#eff6ff' },
        ink: { DEFAULT: '#0f172a', muted: '#475569', subtle: '#64748b' },
        info: { 50: '#eff6ff', 100: '#dbeafe', 200: '#bfdbfe', 600: '#2563eb', 700: '#1d4ed8' },
        // Categorical soft tints (badge background / foreground), 8 hues.
        tint: {
          'blue-bg': '#e0ecff', 'blue-fg': '#1e40af',
          'violet-bg': '#ede9fe', 'violet-fg': '#5b21b6',
          'teal-bg': '#ccfbf1', 'teal-fg': '#0f766e',
          'amber-bg': '#fef3c7', 'amber-fg': '#92400e',
          'rose-bg': '#ffe4e6', 'rose-fg': '#9f1239',
          'emerald-bg': '#d1fae5', 'emerald-fg': '#065f46',
          'orange-bg': '#ffedd5', 'orange-fg': '#9a3412',
          'slate-bg': '#e2e8f0', 'slate-fg': '#334155',
        },
        primary: {
          50: '#eff6ff',
          100: '#dbeafe',
          200: '#bfdbfe',
          300: '#93c5fd',
          400: '#60a5fa',
          500: '#3b82f6',
          600: '#2563eb',
          700: '#1d4ed8',
          800: '#1e40af',
          900: '#1e3a8a',
        },
        secondary: {
          50: '#f8fafc',
          100: '#f1f5f9',
          200: '#e2e8f0',
          300: '#cbd5e1',
          400: '#94a3b8',
          500: '#64748b',
          600: '#475569',
          700: '#334155',
          800: '#1e293b',
          900: '#0f172a',
        },
        success: {
          50: '#f0fdf4',
          100: '#dcfce7',
          200: '#bbf7d0',
          300: '#86efac',
          400: '#4ade80',
          500: '#22c55e',
          600: '#16a34a',
          700: '#15803d',
          800: '#166534',
          900: '#14532d',
        },
        warning: {
          50: '#fffbeb',
          100: '#fef3c7',
          200: '#fde68a',
          300: '#fcd34d',
          400: '#fbbf24',
          500: '#f59e0b',
          600: '#d97706',
          700: '#b45309',
          800: '#92400e',
          900: '#78350f',
        },
        danger: {
          50: '#fef2f2',
          100: '#fee2e2',
          200: '#fecaca',
          300: '#fca5a5',
          400: '#f87171',
          500: '#ef4444',
          600: '#dc2626',
          700: '#b91c1c',
          800: '#991b1b',
          900: '#7f1d1d',
        },
      },
      fontFamily: {
        // 'Inter Variable' is the self-hosted face declared in src/assets/fonts.css.
        sans: [
          '"Inter Variable"', 'Inter', 'ui-sans-serif', 'system-ui', '-apple-system',
          'BlinkMacSystemFont', '"Segoe UI"', 'Roboto', '"Helvetica Neue"', 'Arial', 'sans-serif',
        ],
      },
      // ---- Design-system tokens (additive; see docs/design/maagi-design-system.md) ----
      // Rounded scale: sm 6 / md 8 / lg 10 / xl 12 (DS look: 10-12 px cards and controls).
      borderRadius: {
        sm: '6px',
        md: '8px',
        lg: '10px',
        xl: '12px',
      },
      height: { control: '44px', 'control-sm': '36px' },
      minHeight: { control: '44px', 'control-sm': '36px' },
      // Type scale roles: [size, { lineHeight, fontWeight, letterSpacing }]
      fontSize: {
        'page-title': ['1.5rem', { lineHeight: '2rem', fontWeight: '700', letterSpacing: '-0.015em' }],
        'section-title': ['1.125rem', { lineHeight: '1.75rem', fontWeight: '600', letterSpacing: '-0.01em' }],
        'card-title': ['0.9375rem', { lineHeight: '1.375rem', fontWeight: '600' }],
        body: ['0.875rem', { lineHeight: '1.375rem', fontWeight: '400' }],
        small: ['0.8125rem', { lineHeight: '1.25rem', fontWeight: '400' }],
        caption: ['0.75rem', { lineHeight: '1rem', fontWeight: '500' }],
      },
      boxShadow: {
        'default': '0 1px 3px 0 rgba(0, 0, 0, 0.1), 0 1px 2px 0 rgba(0, 0, 0, 0.06)',
        'md': '0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06)',
        'lg': '0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05)',
        'xl': '0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04)',
        card: '0 1px 2px rgba(15, 23, 42, 0.04), 0 1px 3px rgba(15, 23, 42, 0.04)',
        popover: '0 8px 24px rgba(15, 23, 42, 0.12)',
        drawer: '-8px 0 32px rgba(15, 23, 42, 0.14)',
      },
    },
  },
  plugins: [
    require('@tailwindcss/forms'),
    require('@tailwindcss/typography'),
  ],
}
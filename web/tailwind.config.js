/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  darkMode: 'class',
  theme: {
    extend: {
      fontFamily: {
        sans: ['var(--cl-font-sans)'],
        mono: ['var(--cl-font-mono)'],
      },
      borderRadius: {
        outer: 'var(--cl-radius-outer)',
        inner: 'var(--cl-radius-inner)',
        control: 'var(--cl-radius-control)',
        pill: 'var(--cl-radius-pill)',
      },
      transitionDuration: {
        fast: 'var(--cl-duration-fast)',
        base: 'var(--cl-duration-base)',
        slow: 'var(--cl-duration-slow)',
      },
      transitionTimingFunction: {
        'cl-out': 'var(--cl-ease-out)',
      },
      colors: {
        brand: {
          50: 'rgb(var(--brand-50) / <alpha-value>)',
          100: 'rgb(var(--brand-100) / <alpha-value>)',
          200: 'rgb(var(--brand-200) / <alpha-value>)',
          300: 'rgb(var(--brand-300) / <alpha-value>)',
          400: 'rgb(var(--brand-400) / <alpha-value>)',
          500: 'rgb(var(--brand-500) / <alpha-value>)',
          600: 'rgb(var(--brand-600) / <alpha-value>)',
          700: 'rgb(var(--brand-700) / <alpha-value>)',
          800: 'rgb(var(--brand-800) / <alpha-value>)',
          900: 'rgb(var(--brand-900) / <alpha-value>)',
        },
      },
      typography: {
        DEFAULT: {
          css: {
            maxWidth: 'var(--cl-measure-prose)',
            lineHeight: 'var(--cl-line-height-body)',
          },
        },
      },
    },
  },
  plugins: [
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    require('@tailwindcss/typography'),
  ],
}

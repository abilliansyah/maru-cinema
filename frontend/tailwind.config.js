/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    './pages/**/*.{js,ts,jsx,tsx,mdx}',
    './components/**/*.{js,ts,jsx,tsx,mdx}',
    './app/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      colors: {
        primary: '#E11D48',
        'on-primary': '#FFFFFF',
        secondary: '#FB7185',
        'on-secondary': '#0F172A',
        accent: '#2563EB',
        'on-accent': '#FFFFFF',
        background: '#FFF1F2',
        foreground: '#881337',
        card: '#FFFFFF',
        'card-foreground': '#881337',
        muted: '#F0ECF2',
        'muted-foreground': '#475569',
        border: '#FECDD3',
        destructive: '#DC2626',
        'on-destructive': '#FFFFFF',
        ring: '#E11D48',
      },
      fontFamily: {
        cinematic: ['var(--font-cinematic)', 'Cinzel', 'Trajan Pro', 'Georgia', 'serif'],
      },
      animation: {
        'fade-in-up': 'fadeInUp 0.6s ease-out forwards',
      },
      keyframes: {
        fadeInUp: {
          '0%': {
            opacity: '0',
            transform: 'translateY(30px)',
          },
          '100%': {
            opacity: '1',
            transform: 'translateY(0)',
          },
        },
      },
    },
  },
  plugins: [],
}

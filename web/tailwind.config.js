/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {
      colors: {
        volt: {
          bg:        '#05080F',
          surface:   '#090D1A',
          'surface-2': '#0E1525',
          'surface-3': '#141E30',
          border:    '#19253D',
          'border-2': '#1E2E4A',
          text:      '#D8E4F0',
          'text-2':  '#6B84A8',
          'text-3':  '#3D5070',
        },
        cyan: {
          DEFAULT: '#00CFFF',
          dim:     'rgba(0,207,255,0.12)',
          glow:    'rgba(0,207,255,0.35)',
          50:      '#f0fbff',
          100:     '#d0f4ff',
          200:     '#a0eaff',
          300:     '#5cdbff',
          400:     '#00CFFF',
          500:     '#00b8e0',
          600:     '#009ab8',
          700:     '#007a90',
          800:     '#005e6e',
          900:     '#003d48',
        },
        neon: {
          green: '#00E5A0',
          amber: '#FFAC2F',
          red:   '#FF3A5C',
          'green-dim': 'rgba(0,229,160,0.12)',
          'amber-dim': 'rgba(255,172,47,0.12)',
          'red-dim':   'rgba(255,58,92,0.12)',
        }
      },
      fontFamily: {
        sans: ['Syne', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'Consolas', 'monospace'],
      },
      animation: {
        'pulse-glow': 'pulseGlow 2.5s ease-in-out infinite',
        'fade-up':    'fadeUp 0.3s ease-out forwards',
        'slide-in':   'slideIn 0.2s ease-out forwards',
        'flicker':    'flicker 4s ease-in-out infinite',
      },
      keyframes: {
        pulseGlow: {
          '0%, 100%': { opacity: '1', boxShadow: '0 0 6px var(--glow-color)' },
          '50%':      { opacity: '0.6', boxShadow: '0 0 16px var(--glow-color)' },
        },
        fadeUp: {
          '0%':   { opacity: '0', transform: 'translateY(8px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' },
        },
        slideIn: {
          '0%':   { opacity: '0', transform: 'translateX(-6px)' },
          '100%': { opacity: '1', transform: 'translateX(0)' },
        },
        flicker: {
          '0%, 95%, 100%': { opacity: '1' },
          '97%':           { opacity: '0.7' },
          '98%':           { opacity: '1' },
          '99%':           { opacity: '0.85' },
        }
      },
      boxShadow: {
        'cyan-sm':  '0 0 8px rgba(0,207,255,0.3)',
        'cyan-md':  '0 0 18px rgba(0,207,255,0.25)',
        'green-sm': '0 0 8px rgba(0,229,160,0.4)',
        'amber-sm': '0 0 8px rgba(255,172,47,0.4)',
        'red-sm':   '0 0 8px rgba(255,58,92,0.4)',
        'card':     '0 1px 3px rgba(0,0,0,0.4), 0 1px 2px rgba(0,0,0,0.3)',
        'card-hover': '0 4px 12px rgba(0,0,0,0.5), 0 0 0 1px rgba(0,207,255,0.15)',
      },
      backgroundImage: {
        'noise': "url(\"data:image/svg+xml,%3Csvg viewBox='0 0 256 256' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.9' numOctaves='4' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)' opacity='0.04'/%3E%3C/svg%3E\")",
        'grid-lines': "linear-gradient(rgba(0,207,255,0.03) 1px, transparent 1px), linear-gradient(90deg, rgba(0,207,255,0.03) 1px, transparent 1px)",
      }
    }
  },
  plugins: []
};

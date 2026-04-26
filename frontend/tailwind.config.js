/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{svelte,html,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['Inter', 'ui-sans-serif', 'system-ui', 'sans-serif'],
      },
      colors: {
        primary: {
          50: '#fdf2f8',
          100: '#fce7f3',
          500: '#FF4785',
          600: '#EC4899',
          700: '#DB2777',
        },
        secondary: {
          500: '#1EA7FD',
        },
        success: '#10b981',
        gray: {
          50: '#f9fafb',
          100: '#f3f4f6',
          400: '#9E9E9E',
          600: '#585C6D',
          900: '#10162F',
        }
      },
      animation: {
        'fade-in': 'fadeIn 0.5s ease-in-out',
      }
    },
  },
  plugins: [],
};
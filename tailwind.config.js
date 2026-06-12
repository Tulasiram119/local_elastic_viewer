/** @type {import('tailwindcss').Config} */

// Centralized theme variables
const theme = {
  colors: {
    // Light theme colors
    light: {
      primary: {
        bg: '#ffffff',
        secondary: '#f8f9fa',
        hover: '#f0f1f2',
      },
      text: {
        primary: '#2c3e50',
        secondary: '#6c757d',
      },
      border: '#e1e4e8',
      shadow: 'rgba(0, 0, 0, 0.1)',
      accent: '#95a5a6',
    },
    // Dark theme colors
    dark: {
      primary: {
        bg: '#1a1d23',
        secondary: '#2d3139',
        hover: '#363940',
      },
      text: {
        primary: '#e4e6eb',
        secondary: '#b0b3b8',
      },
      border: '#3e4248',
      shadow: 'rgba(0, 0, 0, 0.3)',
      accent: '#6c757d',
    },
    // Badge colors
    badge: {
      green: {
        light: '#d4edda',
        dark: '#1e4620',
        text: {
          light: '#155724',
          dark: '#a8d5a8',
        },
      },
      yellow: {
        light: '#fff3cd',
        dark: '#4a3f1a',
        text: {
          light: '#856404',
          dark: '#d4c68a',
        },
      },
      red: {
        light: '#f8d7da',
        dark: '#4a1f1f',
        text: {
          light: '#721c24',
          dark: '#d4a8a8',
        },
      },
    },
  },
  typography: {
    fontFamily: {
      sans: ['-apple-system', 'BlinkMacSystemFont', '"Segoe UI"', 'Roboto', '"Helvetica Neue"', 'Arial', 'sans-serif'],
      mono: ['"Courier New"', 'monospace'],
    },
    fontSize: {
      'xs': ['0.75rem', { lineHeight: '1rem' }],
      'sm': ['0.875rem', { lineHeight: '1.25rem' }],
      'base': ['1rem', { lineHeight: '1.5rem' }],
      'lg': ['1.125rem', { lineHeight: '1.75rem' }],
      'xl': ['1.25rem', { lineHeight: '1.75rem' }],
      '2xl': ['1.5rem', { lineHeight: '2rem' }],
      '3xl': ['1.875rem', { lineHeight: '2.25rem' }],
      '4xl': ['2.25rem', { lineHeight: '2.5rem' }],
    },
    fontWeight: {
      normal: '400',
      medium: '500',
      semibold: '600',
      bold: '700',
    },
    lineHeight: {
      'none': '1',
      'tight': '1.25',
      'snug': '1.375',
      'normal': '1.5',
      'relaxed': '1.625',
      'loose': '2',
      '1.6': '1.6',
    },
  },
  spacing: {
    '18': '4.5rem',
    '88': '22rem',
    '128': '32rem',
  },
  borderRadius: {
    'none': '0',
    'sm': '0.125rem',
    'md': '0.375rem',
    'lg': '0.5rem',
    'xl': '0.75rem',
    '2xl': '1rem',
    '3xl': '1.5rem',
    'full': '9999px',
  },
  shadows: {
    'sm': '0 1px 2px 0 rgba(0, 0, 0, 0.05)',
    'md': '0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06)',
    'lg': '0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05)',
    'xl': '0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04)',
    '2xl': '0 25px 50px -12px rgba(0, 0, 0, 0.25)',
    'inner': 'inset 0 2px 4px 0 rgba(0, 0, 0, 0.06)',
    'none': 'none',
  },
  transitions: {
    duration: {
      '75': '75ms',
      '100': '100ms',
      '150': '150ms',
      '200': '200ms',
      '300': '300ms',
      '500': '500ms',
      '700': '700ms',
      '1000': '1000ms',
    },
    property: {
      'none': 'none',
      'all': 'all',
      'color': 'color',
      'bg': 'background-color',
      'border': 'border-color',
      'colors': 'color, background-color, border-color',
      'opacity': 'opacity',
      'shadow': 'box-shadow',
      'transform': 'transform',
    },
    timing: {
      'linear': 'linear',
      'in': 'cubic-bezier(0.4, 0, 1, 1)',
      'out': 'cubic-bezier(0, 0, 0.2, 1)',
      'in-out': 'cubic-bezier(0.4, 0, 0.2, 1)',
    },
  },
  zIndex: {
    '0': '0',
    '10': '10',
    '20': '20',
    '30': '30',
    '40': '40',
    '50': '50',
    'auto': 'auto',
  },
};

module.exports = {
  darkMode: ['selector', '[data-theme="dark"]'],
  content: [
    "./web/templates/**/*.{html,gohtml}",
    "./web/static/js/**/*.{js,ts}",
    "./internal/**/*.{go}",
    // Add other paths if needed
  ],
  theme: {
    extend: {
      colors: theme.colors,
      fontFamily: theme.typography.fontFamily,
      fontSize: theme.typography.fontSize,
      fontWeight: theme.typography.fontWeight,
      spacing: theme.spacing,
      borderRadius: theme.borderRadius,
      boxShadow: theme.shadows,
      transitionDuration: theme.transitions.duration,
      transitionProperty: theme.transitions.property,
      transitionTimingFunction: theme.transitions.timing,
      lineHeight: theme.typography.lineHeight,
      zIndex: theme.zIndex,
    },
  },
  plugins: [],
}
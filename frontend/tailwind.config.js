/** @type {import('tailwindcss').Config} */
const token = (name) => `rgb(var(${name}) / <alpha-value>)`

export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        // Legacy aliases — kept so existing panels keep working while the
        // palette is unified. All use channel tokens, so /alpha modifiers work.
        bg: token('--surface-app'),
        panel: token('--surface-panel'),
        border: token('--line'),
        accent: token('--accent'),
        'accent-hover': token('--accent-hover'),
        'text-primary': token('--text-primary'),
        'text-secondary': token('--text-secondary'),

        // Semantic tokens
        'surface-well': token('--surface-well'),
        'surface-app': token('--surface-app'),
        'surface-panel': token('--surface-panel'),
        'surface-raised': token('--surface-raised'),
        line: token('--line'),
        'line-strong': token('--line-strong'),
        'text-muted': token('--text-muted'),
        signal: token('--signal'),
        danger: token('--danger'),
        success: token('--success'),

        // Control-room aliases (retired palette absorbed)
        'cr-void': token('--surface-well'),
        'cr-panel': token('--surface-panel'),
        'cr-raise': token('--surface-raised'),
        'cr-line': token('--line'),
        'cr-line-soft': token('--line'),
        ink: token('--text-primary'),
        'ink-dim': token('--text-secondary'),
        'ink-faint': token('--text-muted'),
        'signal-dim': token('--signal'),
      },
      fontFamily: {
        'dm-sans': ['var(--font-ui)'],
        'jetbrains-mono': ['var(--font-mono)'],
      },
      borderRadius: {
        DEFAULT: '4px',
        sm: '3px',
        md: '8px',
        lg: '10px',
        xl: '12px',
      },
    },
  },
  plugins: [],
}

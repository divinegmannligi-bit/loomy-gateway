import { ref } from 'vue'
import { motionEnabled } from './motion'

export type ThemeMode = 'light' | 'dark'

const STORAGE_KEY = 'loomy_gateway_theme'

function detectInitial(): ThemeMode {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'light' || saved === 'dark') return saved
  if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    return 'dark'
  }
  return 'light'
}

export const theme = ref<ThemeMode>(detectInitial())

export function applyTheme(mode: ThemeMode) {
  theme.value = mode
  localStorage.setItem(STORAGE_KEY, mode)
  document.documentElement.classList.toggle('dark', mode === 'dark')
}

export function toggleTheme(event?: MouseEvent) {
  const next: ThemeMode = theme.value === 'dark' ? 'light' : 'dark'
  const doc = document as Document & {
    startViewTransition?: (cb: () => void) => { ready: Promise<void> }
  }

  if (!motionEnabled.value || !doc.startViewTransition) {
    applyTheme(next)
    return
  }

  const x = event ? event.clientX : window.innerWidth - 48
  const y = event ? event.clientY : 32
  const endRadius = Math.hypot(
    Math.max(x, window.innerWidth - x),
    Math.max(y, window.innerHeight - y),
  )

  const transition = doc.startViewTransition(() => {
    applyTheme(next)
  })

  transition.ready
    .then(() => {
      document.documentElement.animate(
        {
          clipPath: [
            `circle(0px at ${x}px ${y}px)`,
            `circle(${endRadius}px at ${x}px ${y}px)`,
          ],
        },
        {
          duration: 520,
          easing: 'cubic-bezier(0.22, 1, 0.36, 1)',
          pseudoElement: '::view-transition-new(root)',
        },
      )
    })
    .catch(() => {})
}

applyTheme(theme.value)

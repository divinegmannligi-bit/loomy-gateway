import { ref } from 'vue'

const STORAGE_KEY = 'loomy_gateway_motion'

function detectInitialMotion(): boolean {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'calm') return false
  if (saved === 'rich') return true
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    return false
  }
  return true
}

export const motionEnabled = ref<boolean>(detectInitialMotion())

export function applyMotion(enabled: boolean) {
  motionEnabled.value = enabled
  localStorage.setItem(STORAGE_KEY, enabled ? 'rich' : 'calm')
  document.documentElement.classList.toggle('motion-rich', enabled)
  document.documentElement.classList.toggle('motion-calm', !enabled)
}

export function toggleMotion() {
  applyMotion(!motionEnabled.value)
}

applyMotion(motionEnabled.value)

let installed = false

/**
 * Installs a lightweight, 60fps global interaction engine:
 * 1. Spotlight radial border & surface glow across nearby `.card` elements
 * 2. Smooth 3D perspective micro-tilt on `.tilt-3d` elements
 * 3. Crisp glass ripple feedback on `.btn-ripple` / `.btn-primary` buttons
 */
export function installGlobalMotionEngine() {
  if (installed || typeof window === 'undefined') return
  installed = true

  let rafId = 0
  let pointerX = -9999
  let pointerY = -9999
  let activeTilts = new Set<HTMLElement>()
  let activeSpotCards = new Set<HTMLElement>()

  const updatePointer = () => {
    rafId = 0
    if (!motionEnabled.value) return

    // 1. Update spotlight on cards within 260px of cursor (gives Linear-style border gleam across neighbors!)
    const cards = document.querySelectorAll<HTMLElement>('.card')
    const nextSpot = new Set<HTMLElement>()
    const proximity = 240

    cards.forEach((card) => {
      const rect = card.getBoundingClientRect()
      if (rect.width === 0 || rect.height === 0) return
      const insideOrNear =
        pointerX >= rect.left - proximity &&
        pointerX <= rect.right + proximity &&
        pointerY >= rect.top - proximity &&
        pointerY <= rect.bottom + proximity

      if (insideOrNear) {
        const x = pointerX - rect.left
        const y = pointerY - rect.top
        card.style.setProperty('--mx', `${x.toFixed(1)}px`)
        card.style.setProperty('--my', `${y.toFixed(1)}px`)
        card.style.setProperty('--spot-o', '1')
        nextSpot.add(card)
      }
    })

    activeSpotCards.forEach((card) => {
      if (!nextSpot.has(card)) {
        card.style.setProperty('--spot-o', '0')
      }
    })
    activeSpotCards = nextSpot

    // 2. Smooth 3D tilt on `.tilt-3d`
    const tilts = document.querySelectorAll<HTMLElement>('.tilt-3d')
    const nextTilts = new Set<HTMLElement>()
    tilts.forEach((el) => {
      const rect = el.getBoundingClientRect()
      const inside =
        pointerX >= rect.left &&
        pointerX <= rect.right &&
        pointerY >= rect.top &&
        pointerY <= rect.bottom
      if (inside && rect.width > 0 && rect.height > 0) {
        const px = (pointerX - rect.left) / rect.width - 0.5
        const py = (pointerY - rect.top) / rect.height - 0.5
        const maxDeg = Number(el.dataset.tiltMax || 5.5)
        const rx = (-py * maxDeg * 2).toFixed(2)
        const ry = (px * maxDeg * 2).toFixed(2)
        el.style.transform = `perspective(1000px) rotateX(${rx}deg) rotateY(${ry}deg) translateZ(0)`
        nextTilts.add(el)
      }
    })

    activeTilts.forEach((el) => {
      if (!nextTilts.has(el)) {
        el.style.transform = ''
      }
    })
    activeTilts = nextTilts
  }

  window.addEventListener(
    'pointermove',
    (e: PointerEvent) => {
      if (e.pointerType === 'touch') return
      pointerX = e.clientX
      pointerY = e.clientY
      if (!rafId) {
        rafId = window.requestAnimationFrame(updatePointer)
      }
    },
    { passive: true },
  )

  window.addEventListener(
    'pointerleave',
    () => {
      activeSpotCards.forEach((card) => card.style.setProperty('--spot-o', '0'))
      activeSpotCards.clear()
      activeTilts.forEach((el) => {
        el.style.transform = ''
      })
      activeTilts.clear()
    },
    { passive: true },
  )

  // 3. Global crisp ripple on interactive buttons
  document.addEventListener(
    'pointerdown',
    (e: PointerEvent) => {
      if (!motionEnabled.value || e.button !== 0) return
      const target = (e.target as HTMLElement | null)?.closest<HTMLElement>('.btn-primary, .btn-ripple')
      if (!target || target.hasAttribute('disabled')) return

      const rect = target.getBoundingClientRect()
      const size = Math.max(rect.width, rect.height) * 1.9
      const x = e.clientX - rect.left - size / 2
      const y = e.clientY - rect.top - size / 2

      const span = document.createElement('span')
      span.className = 'ripple-wave'
      span.style.width = `${size}px`
      span.style.height = `${size}px`
      span.style.left = `${x}px`
      span.style.top = `${y}px`
      target.appendChild(span)
      window.setTimeout(() => span.remove(), 620)
    },
    { passive: true },
  )
}

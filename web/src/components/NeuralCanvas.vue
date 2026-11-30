<template>
  <canvas
    ref="canvasRef"
    class="pointer-events-none fixed inset-0 z-[1] h-full w-full transition-opacity duration-500"
    :class="motionEnabled ? 'opacity-100' : 'opacity-20'"
  />
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { theme } from '@/lib/theme'
import { motionEnabled } from '@/lib/motion'

const props = withDefaults(
  defineProps<{
    density?: 'normal' | 'hero'
  }>(),
  { density: 'normal' },
)

const canvasRef = ref<HTMLCanvasElement | null>(null)

interface Node {
  x: number
  y: number
  vx: number
  vy: number
  r: number
  hue: number
  phase: number
}

interface Pulse {
  a: number
  b: number
  t: number
  speed: number
  hue: number
}

interface Shockwave {
  x: number
  y: number
  r: number
  maxR: number
  alpha: number
}

let raf = 0
let width = 0
let height = 0
let dpr = 1
let nodes: Node[] = []
let pulses: Pulse[] = []
let shockwaves: Shockwave[] = []
const pointer = { x: -9999, y: -9999, active: false }

function initNodes() {
  const area = width * height
  const baseCount = props.density === 'hero' ? 68 : 48
  const count = Math.max(30, Math.min(86, Math.round((area / 23000) * (baseCount / 48))))
  const hues = [217, 238, 194, 162] // electric blue, indigo, cyan, emerald
  nodes = Array.from({ length: count }, (_, i) => ({
    x: Math.random() * width,
    y: Math.random() * height,
    vx: (Math.random() - 0.5) * 0.62,
    vy: (Math.random() - 0.5) * 0.62,
    r: 2.0 + Math.random() * 2.1,
    hue: hues[i % hues.length],
    phase: Math.random() * Math.PI * 2,
  }))
  pulses = []
}

function resize() {
  const canvas = canvasRef.value
  if (!canvas) return
  dpr = Math.min(window.devicePixelRatio || 1, 2)
  width = window.innerWidth
  height = window.innerHeight
  canvas.width = Math.floor(width * dpr)
  canvas.height = Math.floor(height * dpr)
  const ctx = canvas.getContext('2d')
  if (ctx) ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  initNodes()
}

function drawFrame(now: number) {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const isDark = theme.value === 'dark'
  const linkDist = props.density === 'hero' ? 168 : 148
  const mouseDist = 205

  ctx.clearRect(0, 0, width, height)

  // Move nodes
  for (let i = 0; i < nodes.length; i++) {
    const n = nodes[i]
    n.x += n.vx
    n.y += n.vy

    if (n.x < -20) n.x = width + 20
    if (n.x > width + 20) n.x = -20
    if (n.y < -20) n.y = height + 20
    if (n.y > height + 20) n.y = -20

    // Gentle magnetic drift toward cursor
    if (pointer.active) {
      const dx = pointer.x - n.x
      const dy = pointer.y - n.y
      const dist = Math.hypot(dx, dy)
      if (dist > 36 && dist < mouseDist) {
        const pull = (1 - dist / mouseDist) * 0.018
        n.x += dx * pull
        n.y += dy * pull
      }
    }
  }

  // Draw links + occasionally spawn data packet pulses
  const candidatePairs: [number, number][] = []
  for (let i = 0; i < nodes.length; i++) {
    const a = nodes[i]
    for (let j = i + 1; j < nodes.length; j++) {
      const b = nodes[j]
      const dx = a.x - b.x
      const dy = a.y - b.y
      const d = Math.hypot(dx, dy)
      if (d < linkDist) {
        const alpha = (1 - d / linkDist) * (isDark ? 0.36 : 0.32)
        ctx.strokeStyle = isDark
          ? `hsla(${a.hue}, 90%, 68%, ${alpha.toFixed(3)})`
          : `hsla(${a.hue}, 82%, 48%, ${alpha.toFixed(3)})`
        ctx.lineWidth = isDark ? 1.1 : 1.05
        ctx.beginPath()
        ctx.moveTo(a.x, a.y)
        ctx.lineTo(b.x, b.y)
        ctx.stroke()

        if (d > 50 && candidatePairs.length < 28) {
          candidatePairs.push([i, j])
        }
      }
    }
  }

  // Spawn light packets flowing along edges (visualizes AI gateway traffic)
  if (pulses.length < (props.density === 'hero' ? 14 : 9) && candidatePairs.length > 0 && Math.random() < 0.09) {
    const [a, b] = candidatePairs[Math.floor(Math.random() * candidatePairs.length)]
    const reverse = Math.random() > 0.5
    pulses.push({
      a: reverse ? b : a,
      b: reverse ? a : b,
      t: 0,
      speed: 0.014 + Math.random() * 0.018,
      hue: nodes[a].hue,
    })
  }

  // Render data pulses with luminous comet tail
  for (let i = pulses.length - 1; i >= 0; i--) {
    const p = pulses[i]
    p.t += p.speed
    if (p.t >= 1) {
      pulses.splice(i, 1)
      continue
    }
    const na = nodes[p.a]
    const nb = nodes[p.b]
    if (!na || !nb || Math.hypot(na.x - nb.x, na.y - nb.y) > linkDist * 1.3) {
      pulses.splice(i, 1)
      continue
    }
    const px = na.x + (nb.x - na.x) * p.t
    const py = na.y + (nb.y - na.y) * p.t
    const tailT = Math.max(0, p.t - 0.16)
    const tx = na.x + (nb.x - na.x) * tailT
    const ty = na.y + (nb.y - na.y) * tailT

    const grad = ctx.createLinearGradient(tx, ty, px, py)
    grad.addColorStop(0, `hsla(${p.hue}, 95%, ${isDark ? 68 : 54}%, 0)`)
    grad.addColorStop(1, `hsla(${p.hue}, 95%, ${isDark ? 76 : 52}%, ${isDark ? 0.95 : 0.78})`)
    ctx.strokeStyle = grad
    ctx.lineWidth = 2.1
    ctx.beginPath()
    ctx.moveTo(tx, ty)
    ctx.lineTo(px, py)
    ctx.stroke()

    ctx.fillStyle = isDark ? `hsla(${p.hue}, 100%, 82%, 0.95)` : `hsla(${p.hue}, 90%, 52%, 0.88)`
    ctx.beginPath()
    ctx.arc(px, py, 2.3, 0, Math.PI * 2)
    ctx.fill()
  }

  // Pointer constellation lines + ambient halo
  if (pointer.active) {
    const halo = ctx.createRadialGradient(pointer.x, pointer.y, 0, pointer.x, pointer.y, 170)
    halo.addColorStop(0, isDark ? 'rgba(59, 130, 246, 0.14)' : 'rgba(37, 99, 235, 0.08)')
    halo.addColorStop(1, 'rgba(59, 130, 246, 0)')
    ctx.fillStyle = halo
    ctx.beginPath()
    ctx.arc(pointer.x, pointer.y, 170, 0, Math.PI * 2)
    ctx.fill()

    for (let i = 0; i < nodes.length; i++) {
      const n = nodes[i]
      const d = Math.hypot(pointer.x - n.x, pointer.y - n.y)
      if (d < mouseDist) {
        const alpha = (1 - d / mouseDist) * (isDark ? 0.48 : 0.34)
        ctx.strokeStyle = isDark
          ? `rgba(96, 165, 250, ${alpha.toFixed(3)})`
          : `rgba(37, 99, 235, ${alpha.toFixed(3)})`
        ctx.lineWidth = 1.15
        ctx.beginPath()
        ctx.moveTo(pointer.x, pointer.y)
        ctx.lineTo(n.x, n.y)
        ctx.stroke()
      }
    }
  }

  // Click shockwaves
  for (let i = shockwaves.length - 1; i >= 0; i--) {
    const w = shockwaves[i]
    w.r += 3.8
    w.alpha *= 0.95
    if (w.r >= w.maxR || w.alpha < 0.015) {
      shockwaves.splice(i, 1)
      continue
    }
    ctx.strokeStyle = isDark
      ? `rgba(96, 165, 250, ${w.alpha.toFixed(3)})`
      : `rgba(37, 99, 235, ${(w.alpha * 0.75).toFixed(3)})`
    ctx.lineWidth = 1.5
    ctx.beginPath()
    ctx.arc(w.x, w.y, w.r, 0, Math.PI * 2)
    ctx.stroke()
  }

  // Draw glowing nodes
  const t = now * 0.0024
  for (let i = 0; i < nodes.length; i++) {
    const n = nodes[i]
    const pulse = 0.72 + Math.sin(t + n.phase) * 0.28
    const radius = n.r * (0.88 + pulse * 0.32)

    // Soft outer glow halo
    ctx.fillStyle = isDark
      ? `hsla(${n.hue}, 95%, 70%, ${(0.16 + pulse * 0.14).toFixed(3)})`
      : `hsla(${n.hue}, 85%, 52%, ${(0.14 + pulse * 0.12).toFixed(3)})`
    ctx.beginPath()
    ctx.arc(n.x, n.y, radius * 2.5, 0, Math.PI * 2)
    ctx.fill()

    // Crisp core dot
    ctx.fillStyle = isDark
      ? `hsla(${n.hue}, 95%, 76%, ${(0.62 + pulse * 0.34).toFixed(3)})`
      : `hsla(${n.hue}, 85%, 50%, ${(0.52 + pulse * 0.34).toFixed(3)})`
    ctx.beginPath()
    ctx.arc(n.x, n.y, radius, 0, Math.PI * 2)
    ctx.fill()
  }
}

function loop(now: number) {
  if (!motionEnabled.value) {
    raf = 0
    return
  }
  if (!document.hidden) {
    drawFrame(now)
  }
  raf = window.requestAnimationFrame(loop)
}

function start() {
  if (!raf && motionEnabled.value) {
    raf = window.requestAnimationFrame(loop)
  }
}

function stop() {
  if (raf) {
    window.cancelAnimationFrame(raf)
    raf = 0
  }
}

function onMove(e: PointerEvent) {
  if (e.pointerType === 'touch') return
  pointer.x = e.clientX
  pointer.y = e.clientY
  pointer.active = true
}

function onLeave() {
  pointer.active = false
}

function onDown(e: PointerEvent) {
  if (!motionEnabled.value) return
  if (shockwaves.length < 4) {
    shockwaves.push({
      x: e.clientX,
      y: e.clientY,
      r: 8,
      maxR: 150,
      alpha: 0.42,
    })
  }
}

watch(motionEnabled, (val) => {
  if (val) {
    start()
  } else {
    stop()
    drawFrame(performance.now())
  }
})

watch(theme, () => {
  if (!motionEnabled.value) {
    drawFrame(performance.now())
  }
})

onMounted(() => {
  resize()
  drawFrame(performance.now())
  start()
  window.addEventListener('resize', resize, { passive: true })
  window.addEventListener('pointermove', onMove, { passive: true })
  window.addEventListener('pointerleave', onLeave, { passive: true })
  window.addEventListener('pointerdown', onDown, { passive: true })
})

onUnmounted(() => {
  stop()
  window.removeEventListener('resize', resize)
  window.removeEventListener('pointermove', onMove)
  window.removeEventListener('pointerleave', onLeave)
  window.removeEventListener('pointerdown', onDown)
})
</script>

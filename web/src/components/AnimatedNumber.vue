<template>
  <span class="tabular-nums">{{ formatted }}</span>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  value?: number | null
  duration?: number
}>(), {
  value: 0,
  duration: 620,
})

const display = ref<number>(props.value ?? 0)
let rafId = 0

function animateTo(target: number) {
  if (rafId) cancelAnimationFrame(rafId)
  const startVal = display.value
  const diff = target - startVal
  if (Math.abs(diff) < 1) {
    display.value = target
    return
  }
  const startTime = performance.now()
  const dur = Math.max(180, props.duration)

  const step = (now: number) => {
    const t = Math.min(1, (now - startTime) / dur)
    // easeOutExpo
    const eased = t === 1 ? 1 : 1 - Math.pow(2, -10 * t)
    display.value = Math.round(startVal + diff * eased)
    if (t < 1) {
      rafId = requestAnimationFrame(step)
    } else {
      display.value = target
      rafId = 0
    }
  }
  rafId = requestAnimationFrame(step)
}

watch(
  () => props.value,
  (next) => {
    animateTo(Number(next ?? 0))
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (rafId) cancelAnimationFrame(rafId)
})

const formatted = computed(() => display.value.toLocaleString('zh-CN'))
</script>

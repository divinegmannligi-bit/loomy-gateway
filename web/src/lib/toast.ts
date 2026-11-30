import { ref } from 'vue'

export interface ToastItem {
  id: number
  type: 'success' | 'error' | 'info'
  text: string
}

export const toasts = ref<ToastItem[]>([])
let seq = 1

export function pushToast(text: string, type: 'success' | 'error' | 'info' = 'info') {
  const id = seq++
  toasts.value.push({ id, type, text })
  setTimeout(() => {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }, 3600)
}

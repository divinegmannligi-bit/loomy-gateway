import { ref } from 'vue'

export const adminBase = (() => {
  const meta = document.querySelector('meta[name="loomy-admin-base"]')?.getAttribute('content')
  if (meta && meta.startsWith('/')) {
    return meta.replace(/\/+$/, '')
  }
  const path = window.location.pathname.replace(/\/+$/, '')
  return path || ''
})()

export const unauthorizedEvent = ref(0)

export class ApiError extends Error {
  status: number
  data: any
  constructor(message: string, status: number, data?: any) {
    super(message)
    this.status = status
    this.data = data
  }
}

export function apiUrl(path: string): string {
  const p = path.startsWith('/') ? path : '/' + path
  return `${adminBase}/api${p}`
}

export async function apiFetch<T = any>(
  path: string,
  options: RequestInit = {},
  skipAuthEvent = false,
): Promise<T> {
  const headers = new Headers(options.headers || {})
  if (options.body && !(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  const resp = await fetch(apiUrl(path), {
    ...options,
    headers,
    credentials: 'same-origin',
  })
  const text = await resp.text()
  let data: any = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = { error: text }
    }
  }
  if (!resp.ok) {
    if (resp.status === 401 && !skipAuthEvent) {
      unauthorizedEvent.value++
    }
    const msg = data?.error?.message || data?.error || `请求失败 (HTTP ${resp.status})`
    throw new ApiError(msg, resp.status, data)
  }
  return data as T
}

export function formatTime(unixSec?: number | null): string {
  if (!unixSec || unixSec <= 0) return '—'
  const d = new Date(unixSec * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function formatNumber(n?: number | null): string {
  if (n === null || n === undefined) return '—'
  return n.toLocaleString('zh-CN')
}

export async function copyToClipboard(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.style.position = 'fixed'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(ta)
    return ok
  }
}

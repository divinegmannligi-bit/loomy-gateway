<template>
  <!-- Interactive 60fps Neural Constellation Canvas (z-[1]) -->
  <NeuralCanvas :density="admin ? 'normal' : 'hero'" />

  <!-- Ambient Floating Aurora + Perspective Cyber Dot Grid (z-0) -->
  <div class="pointer-events-none fixed inset-0 z-0 overflow-hidden">
    <div class="cyber-grid absolute inset-0 opacity-85 dark:opacity-65" />
    <div
      class="aurora-blob absolute -top-36 left-1/5 w-[660px] h-[660px] rounded-full blur-3xl opacity-65 dark:opacity-45"
      style="background: radial-gradient(circle, rgba(59,130,246,0.52), rgba(99,102,241,0.24) 52%, transparent 74%);"
    />
    <div
      class="aurora-blob-2 absolute -bottom-40 right-1/6 w-[600px] h-[600px] rounded-full blur-3xl opacity-55 dark:opacity-40"
      style="background: radial-gradient(circle, rgba(6,182,212,0.44), rgba(16,185,129,0.22) 52%, transparent 74%);"
    />
  </div>

  <!-- Top Route Switch Laser Progress Beam -->
  <div class="pointer-events-none fixed top-0 left-0 right-0 h-[2.5px] z-[70] overflow-hidden">
    <div v-if="laserKey > 0" :key="laserKey" class="top-laser-bar h-full w-full" />
  </div>

  <!-- Global Animated Toasts -->
  <TransitionGroup
    name="toast-slide"
    tag="div"
    class="fixed top-4 right-4 z-[60] flex flex-col gap-2 max-w-sm pointer-events-none"
  >
    <div
      v-for="t in toasts"
      :key="t.id"
      class="pointer-events-auto relative overflow-hidden flex items-center gap-2 px-3.5 py-2.5 rounded-xl shadow-xl border text-xs font-medium backdrop-blur-xl"
      :class="{
        'bg-emerald-50/90 dark:bg-emerald-950/90 border-emerald-200 dark:border-emerald-700 text-emerald-800 dark:text-emerald-200': t.type === 'success',
        'bg-rose-50/90 dark:bg-rose-950/90 border-rose-200 dark:border-rose-700 text-rose-800 dark:text-rose-200': t.type === 'error',
        'bg-white/90 dark:bg-slate-900/90 border-slate-200 dark:border-slate-700 text-slate-800 dark:text-slate-100': t.type === 'info',
      }"
    >
      <CheckCircle2 v-if="t.type === 'success'" class="w-4 h-4 shrink-0" />
      <AlertCircle v-else-if="t.type === 'error'" class="w-4 h-4 shrink-0" />
      <Info v-else class="w-4 h-4 shrink-0" />
      <span>{{ t.text }}</span>
      <span
        class="toast-bar absolute bottom-0 left-0 right-0 h-0.5"
        :class="{
          'bg-emerald-500/80': t.type === 'success',
          'bg-rose-500/80': t.type === 'error',
          'bg-blue-500/80': t.type === 'info',
        }"
      />
    </div>
  </TransitionGroup>

  <!-- Initial boot check -->
  <div v-if="checkingAuth" class="relative z-10 min-h-screen flex items-center justify-center">
    <div class="flex flex-col items-center gap-3.5 animate-rise">
      <div class="relative w-14 h-14 flex items-center justify-center">
        <div class="orbit-spin absolute inset-0 rounded-full border border-dashed border-blue-500/50" />
        <div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-blue-600 to-indigo-600 text-white flex items-center justify-center logo-pulse">
          <Loader2 class="w-5 h-5 animate-spin" />
        </div>
      </div>
      <span class="text-xs text-slate-500 dark:text-slate-400 font-medium">正在建立安全会话...</span>
    </div>
  </div>

  <!-- Login screen -->
  <LoginView v-else-if="!admin" @logged-in="onLoggedIn" />

  <!-- Authenticated Console Shell -->
  <div v-else class="relative z-10 min-h-screen flex">
    <Transition name="modal-pop">
      <div v-if="mobileMenu" @click="mobileMenu = false" class="fixed inset-0 z-30 bg-black/45 backdrop-blur-xs lg:hidden" />
    </Transition>

    <aside
      :class="mobileMenu ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'"
      class="fixed lg:sticky top-0 left-0 z-40 h-screen w-60 shrink-0 flex flex-col border-r border-slate-200/70 dark:border-slate-800/80 bg-white/75 dark:bg-[#0b1120]/75 backdrop-blur-2xl transition-transform duration-300"
    >
      <div class="h-16 px-5 flex items-center gap-2.5 border-b border-slate-200/60 dark:border-slate-800/70">
        <div class="relative w-9 h-9 flex items-center justify-center shrink-0">
          <div class="orbit-spin absolute inset-0 rounded-full border border-dashed border-blue-500/35" />
          <div class="w-7 h-7 rounded-xl bg-gradient-to-br from-blue-600 via-indigo-600 to-cyan-500 text-white flex items-center justify-center logo-pulse">
            <ShieldCheck class="w-4 h-4" />
          </div>
        </div>
        <div class="min-w-0">
          <div class="text-sm font-bold tracking-tight truncate text-gradient-flow">Loomy Gateway</div>
          <div class="text-[10px] text-slate-400 font-mono flex items-center gap-1.5">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 pulse-dot-green" />
            <span>v2.2 · Go · AES</span>
          </div>
        </div>
      </div>

      <!-- Spring Sliding Magic Pill Navigation -->
      <nav ref="navContainerRef" class="relative flex-1 p-3 space-y-1 overflow-y-auto">
        <div
          v-if="pillStyle.ready"
          class="pointer-events-none absolute left-3 right-3 rounded-xl bg-gradient-to-r from-blue-600/12 via-indigo-500/10 to-cyan-500/5 dark:from-blue-500/22 dark:via-indigo-500/14 dark:to-cyan-500/8 border border-blue-500/20 dark:border-blue-400/25 shadow-[0_6px_18px_-8px_rgba(37,99,235,0.38)]"
          :style="{
            top: '0px',
            height: `${pillStyle.height}px`,
            transform: `translate3d(0, ${pillStyle.top}px, 0)`,
            transition: 'transform 0.42s cubic-bezier(0.34, 1.38, 0.64, 1), height 0.28s ease',
          }"
        >
          <span class="absolute left-0 top-2 bottom-2 w-1 rounded-r-full bg-gradient-to-b from-blue-500 via-indigo-500 to-cyan-400 shadow-[0_0_10px_rgba(59,130,246,0.85)]" />
        </div>

        <button
          v-for="(item, idx) in navItems"
          :key="item.id"
          :ref="(el) => setNavRef(el, idx)"
          type="button"
          @click="selectTab(item.id)"
          :class="activeTab === item.id
            ? 'text-blue-600 dark:text-blue-300 font-semibold'
            : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-200/35 dark:hover:bg-slate-800/45'"
          class="btn-ripple group relative z-10 w-full flex items-center gap-2.5 px-3 py-2.5 rounded-xl text-xs cursor-pointer"
        >
          <component
            :is="item.icon"
            class="w-4 h-4 shrink-0 transition-transform duration-300"
            :class="activeTab === item.id ? 'scale-110 text-blue-600 dark:text-blue-400' : 'group-hover:scale-110 group-hover:translate-x-0.5'"
          />
          <span>{{ item.label }}</span>
          <span
            v-if="item.badge"
            class="ml-auto px-1.5 py-0.5 rounded-md text-[9.5px] font-semibold bg-gradient-to-r from-blue-600/15 to-indigo-500/15 text-blue-600 dark:text-blue-300"
          >{{ item.badge }}</span>
        </button>
      </nav>

      <div class="p-3 border-t border-slate-200/60 dark:border-slate-800/70">
        <div class="px-3 py-2.5 rounded-xl bg-slate-100/75 dark:bg-slate-800/55 border border-slate-200/50 dark:border-slate-700/50 flex items-center justify-between text-xs">
          <div class="flex items-center gap-2 min-w-0">
            <div class="w-7 h-7 rounded-lg bg-gradient-to-br from-blue-600 to-indigo-600 text-white font-bold text-[11px] flex items-center justify-center shrink-0">
              {{ (admin.username || 'A').slice(0, 1).toUpperCase() }}
            </div>
            <div class="min-w-0">
              <div class="font-medium truncate">{{ admin.username }}</div>
              <div class="text-[10px] text-slate-400">超级管理员</div>
            </div>
          </div>
          <button type="button" @click="logout" title="退出登录" class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-500/15 transition cursor-pointer">
            <LogOut class="w-4 h-4" />
          </button>
        </div>
      </div>
    </aside>

    <div class="flex-1 min-w-0 flex flex-col">
      <header class="sticky top-0 z-20 h-16 px-4 sm:px-6 flex items-center justify-between border-b border-slate-200/65 dark:border-slate-800/75 bg-white/65 dark:bg-[#060a14]/65 backdrop-blur-2xl">
        <div class="flex items-center gap-3">
          <button type="button" @click="mobileMenu = !mobileMenu" class="lg:hidden p-2 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer">
            <Menu class="w-5 h-5" />
          </button>
          <div class="flex items-center gap-2.5">
            <Transition name="page-morph" mode="out-in">
              <h2 :key="activeTab" class="text-sm sm:text-base font-semibold">{{ currentNav?.label }}</h2>
            </Transition>
            <span class="hidden sm:inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-700 dark:text-emerald-300 text-[10.5px] font-medium">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 pulse-dot-green" />
              实时在线
            </span>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            @click="reloadActive"
            class="btn-ripple group inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-slate-200/80 dark:border-slate-700/80 bg-white/60 dark:bg-slate-900/50 text-xs font-medium hover:border-blue-500/40 transition cursor-pointer"
          >
            <RefreshCw class="w-3.5 h-3.5 transition-transform duration-300" :class="spinning ? 'animate-spin text-blue-500' : 'group-hover:rotate-90'" />
            <span class="hidden sm:inline">刷新</span>
          </button>

          <button
            type="button"
            @click="toggleMotion"
            class="btn-ripple group inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border text-xs font-medium transition cursor-pointer"
            :class="motionEnabled
              ? 'border-indigo-500/30 bg-indigo-500/10 text-indigo-600 dark:text-indigo-300 hover:bg-indigo-500/15'
              : 'border-slate-200/80 dark:border-slate-700/80 bg-white/60 dark:bg-slate-900/50 text-slate-500 dark:text-slate-400'"
            :title="motionEnabled ? '当前：炫彩全动效（点击切静谧）' : '当前：静谧省电（点击开炫彩）'"
          >
            <Zap class="w-3.5 h-3.5 transition-transform duration-200 group-hover:scale-125" />
            <span class="hidden md:inline">{{ motionEnabled ? '炫彩' : '静谧' }}</span>
          </button>

          <button
            type="button"
            @click="toggleTheme($event)"
            class="btn-ripple group inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-slate-200/80 dark:border-slate-700/80 bg-white/60 dark:bg-slate-900/50 text-xs font-medium hover:border-blue-500/40 transition cursor-pointer"
          >
            <Sun v-if="theme === 'dark'" class="w-3.5 h-3.5 text-amber-400 transition-transform duration-300 group-hover:rotate-90" />
            <Moon v-else class="w-3.5 h-3.5 text-blue-600 transition-transform duration-300 group-hover:-rotate-12" />
            <span class="hidden sm:inline">{{ theme === 'dark' ? '亮色' : '暗色' }}</span>
          </button>
        </div>
      </header>

      <main class="flex-1 p-4 sm:p-6 max-w-[1440px] w-full mx-auto">
        <Transition name="page-morph" mode="out-in">
          <DashboardView v-if="activeTab === 'dashboard'" key="dashboard" ref="viewRef" @navigate="selectTab" />
          <AccountsView v-else-if="activeTab === 'accounts'" key="accounts" ref="viewRef" />
          <MappingsView v-else-if="activeTab === 'mappings'" key="mappings" ref="viewRef" />
          <PromptsView v-else-if="activeTab === 'prompts'" key="prompts" ref="viewRef" />
          <KeysView v-else-if="activeTab === 'keys'" key="keys" ref="viewRef" />
          <LogsView v-else-if="activeTab === 'logs'" key="logs" ref="viewRef" />
          <PlaygroundView v-else-if="activeTab === 'playground'" key="playground" ref="viewRef" />
          <SettingsView v-else-if="activeTab === 'settings'" key="settings" ref="viewRef" @admin-updated="checkMe" />
        </Transition>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import {
  LayoutDashboard, Users, GitBranch, Sparkles, KeyRound, ScrollText, MessageSquareCode, Settings,
  ShieldCheck, LogOut, Menu, RefreshCw, Sun, Moon, Loader2, CheckCircle2, AlertCircle, Info, Zap,
} from 'lucide-vue-next'
import { apiFetch, unauthorizedEvent } from '@/lib/api'
import { theme, toggleTheme } from '@/lib/theme'
import { motionEnabled, toggleMotion } from '@/lib/motion'
import { pushToast, toasts } from '@/lib/toast'
import NeuralCanvas from './components/NeuralCanvas.vue'

import LoginView from './views/LoginView.vue'
import DashboardView from './views/DashboardView.vue'
import AccountsView from './views/AccountsView.vue'
import MappingsView from './views/MappingsView.vue'
import PromptsView from './views/PromptsView.vue'
import KeysView from './views/KeysView.vue'
import LogsView from './views/LogsView.vue'
import PlaygroundView from './views/PlaygroundView.vue'
import SettingsView from './views/SettingsView.vue'

type TabId = 'dashboard' | 'accounts' | 'mappings' | 'prompts' | 'keys' | 'logs' | 'playground' | 'settings'

const navItems: { id: TabId; label: string; icon: any; badge?: string }[] = [
  { id: 'dashboard', label: '总览仪表盘', icon: LayoutDashboard },
  { id: 'accounts', label: '号池与积分', icon: Users },
  { id: 'mappings', label: '模型映射', icon: GitBranch },
  { id: 'prompts', label: '模型提示词', icon: Sparkles, badge: 'NEW' },
  { id: 'keys', label: 'API Keys', icon: KeyRound },
  { id: 'logs', label: '调用日志', icon: ScrollText },
  { id: 'playground', label: '在线测试', icon: MessageSquareCode },
  { id: 'settings', label: '系统与告警', icon: Settings },
]

const checkingAuth = ref(true)
const admin = ref<any>(null)
const activeTab = ref<TabId>('dashboard')
const mobileMenu = ref(false)
const spinning = ref(false)
const viewRef = ref<any>(null)
const laserKey = ref(0)

const navContainerRef = ref<HTMLElement | null>(null)
const navButtonRefs: (HTMLElement | null)[] = []
const pillStyle = reactive({ top: 12, height: 38, ready: false })

function setNavRef(el: any, idx: number) {
  navButtonRefs[idx] = el as HTMLElement | null
}

function syncNavPill() {
  nextTick(() => {
    const idx = navItems.findIndex((n) => n.id === activeTab.value)
    const btn = navButtonRefs[idx]
    if (!btn) return
    pillStyle.top = btn.offsetTop
    pillStyle.height = btn.offsetHeight
    pillStyle.ready = true
  })
}

function triggerLaser() {
  laserKey.value += 1
}

const currentNav = computed(() => navItems.find((n) => n.id === activeTab.value))

watch(unauthorizedEvent, () => {
  if (admin.value) {
    admin.value = null
    pushToast('登录会话已失效，请重新登录', 'info')
  }
})

watch([activeTab, admin], () => {
  if (admin.value) syncNavPill()
})

async function checkMe() {
  try {
    const res = await apiFetch('/auth/me', {}, true)
    admin.value = res.admin
  } catch {
    admin.value = null
  } finally {
    checkingAuth.value = false
    if (admin.value) syncNavPill()
  }
}

function onLoggedIn(a: any) {
  admin.value = a
  activeTab.value = 'dashboard'
  triggerLaser()
  syncNavPill()
  pushToast(`欢迎回来，${a.username}`, 'success')
}

async function logout() {
  try { await apiFetch('/auth/logout', { method: 'POST' }, true) } catch {}
  admin.value = null
  pushToast('已安全退出登录', 'info')
}

function selectTab(id: TabId) {
  if (activeTab.value !== id) {
    activeTab.value = id
    triggerLaser()
  }
  mobileMenu.value = false
}

function reloadActive() {
  spinning.value = true
  triggerLaser()
  Promise.resolve(viewRef.value?.load?.()).finally(() => {
    setTimeout(() => { spinning.value = false }, 420)
  })
}

onMounted(checkMe)
</script>

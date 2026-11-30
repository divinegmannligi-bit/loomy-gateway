<template>
  <div class="relative z-10 min-h-screen flex flex-col items-center justify-center p-4 overflow-hidden">
    <!-- Top-right floating controls -->
    <div class="fixed top-5 right-5 z-20 flex items-center gap-2">
      <button
        type="button"
        @click="toggleMotion"
        class="btn-ripple inline-flex items-center gap-1.5 px-3 py-2 rounded-xl card text-xs font-medium text-slate-600 dark:text-slate-300 hover:border-blue-500/40 cursor-pointer"
        :title="motionEnabled ? '切换为静谧模式' : '切换为炫彩动效'"
      >
        <Sparkles class="w-3.5 h-3.5" :class="motionEnabled ? 'text-indigo-500 dark:text-indigo-400' : 'text-slate-400'" />
        <span class="hidden sm:inline">{{ motionEnabled ? '炫彩动效' : '静谧模式' }}</span>
      </button>

      <button
        type="button"
        @click="toggleTheme($event)"
        class="btn-ripple inline-flex items-center gap-1.5 px-3 py-2 rounded-xl card text-xs font-medium text-slate-600 dark:text-slate-300 hover:border-blue-500/40 cursor-pointer"
      >
        <Sun v-if="theme === 'dark'" class="w-4 h-4 text-amber-400" />
        <Moon v-else class="w-4 h-4 text-blue-600" />
        <span>{{ theme === 'dark' ? '亮色模式' : '暗色模式' }}</span>
      </button>
    </div>

    <!-- 3D Perspective Flagship Login Pod -->
    <div
      class="w-full max-w-[420px] relative z-10 animate-rise"
      :class="[shake ? 'animate-shake' : '', unlocked ? 'scale-95 opacity-0 transition-all duration-300' : '']"
    >
      <div class="tilt-3d" data-tilt-max="4.5">
        <div class="animated-border-box">
          <div class="card !rounded-[18.5px] !border-0 p-7 sm:p-8">
            <!-- Orbital Brand Emblem -->
            <div class="flex flex-col items-center text-center mb-7">
              <div class="relative w-16 h-16 flex items-center justify-center mb-4">
                <!-- Outer orbital ring -->
                <div class="orbit-spin absolute inset-0 rounded-full border border-dashed border-blue-500/40 dark:border-blue-400/45">
                  <span class="absolute -top-1 left-1/2 -translate-x-1/2 w-2 h-2 rounded-full bg-cyan-400 shadow-[0_0_10px_#22d3ee]" />
                </div>
                <!-- Inner counter-rotating ring -->
                <div class="orbit-spin-reverse absolute inset-1.5 rounded-full border border-indigo-500/30 dark:border-indigo-400/35">
                  <span class="absolute -bottom-0.5 right-2 w-1.5 h-1.5 rounded-full bg-indigo-400 shadow-[0_0_8px_#818cf8]" />
                </div>
                <div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-blue-600 via-indigo-600 to-cyan-500 text-white flex items-center justify-center logo-pulse">
                  <ShieldCheck class="w-6 h-6" />
                </div>
              </div>

              <h1 class="text-2xl font-bold tracking-tight text-gradient-flow">Loomy Gateway</h1>
              <p class="text-xs text-slate-500 dark:text-slate-400 mt-1.5 flex items-center gap-1.5">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 pulse-dot-green" />
                <span>私有安全算力网关 · 管理员身份验证</span>
              </p>
            </div>

            <form @submit.prevent="submit" class="space-y-4">
              <div>
                <label class="block text-xs font-medium text-slate-600 dark:text-slate-300 mb-1.5">
                  管理员账号
                </label>
                <div class="relative group">
                  <User class="w-4 h-4 text-slate-400 group-focus-within:text-blue-500 transition-colors absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    v-model="username"
                    type="text"
                    autocomplete="username"
                    required
                    placeholder="请输入用户名"
                    class="input-base w-full h-11 pl-10 pr-3.5 text-sm"
                  />
                </div>
              </div>

              <div>
                <label class="block text-xs font-medium text-slate-600 dark:text-slate-300 mb-1.5">
                  管理员密码
                </label>
                <div class="relative group">
                  <Lock class="w-4 h-4 text-slate-400 group-focus-within:text-blue-500 transition-colors absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    v-model="password"
                    :type="showPwd ? 'text' : 'password'"
                    autocomplete="current-password"
                    required
                    placeholder="请输入密码"
                    class="input-base w-full h-11 pl-10 pr-10 text-sm"
                  />
                  <button
                    type="button"
                    @click="showPwd = !showPwd"
                    class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer"
                    tabindex="-1"
                  >
                    <EyeOff v-if="showPwd" class="w-4 h-4" />
                    <Eye v-else class="w-4 h-4" />
                  </button>
                </div>
              </div>

              <Transition name="page-morph">
                <div
                  v-if="errorMsg"
                  class="flex items-start gap-2 rounded-xl bg-rose-50/90 dark:bg-rose-500/10 border border-rose-200 dark:border-rose-500/30 px-3.5 py-2.5 text-xs text-rose-600 dark:text-rose-400"
                >
                  <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" />
                  <span>{{ errorMsg }}</span>
                </div>
              </Transition>

              <button
                type="submit"
                :disabled="loading"
                class="btn-primary w-full h-11 rounded-xl text-sm font-semibold flex items-center justify-center gap-2 disabled:opacity-60 cursor-pointer"
              >
                <Loader2 v-if="loading" class="w-4 h-4 animate-spin" />
                <Sparkles v-else class="w-4 h-4" />
                <span>{{ loading ? '正在验证凭据...' : '安全进入控制台' }}</span>
              </button>
            </form>

            <div class="mt-6 pt-5 border-t border-slate-200/60 dark:border-slate-800 flex items-center justify-between text-[11px] text-slate-400">
              <span class="inline-flex items-center gap-1.5">
                <KeyRound class="w-3.5 h-3.5 text-blue-500" />
                AES-256-GCM 静态加密
              </span>
              <span class="inline-flex items-center gap-1">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-500" />
                防爆破限流已开启
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Bottom subtle telemetry pill -->
      <div class="mt-5 flex items-center justify-center gap-4 text-[11px] text-slate-400 dark:text-slate-500 font-mono">
        <span>OpenAI · Responses · Anthropic</span>
        <span>•</span>
        <span>Go Zero-Dep Engine</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ShieldCheck, User, Lock, Eye, EyeOff, AlertCircle, Loader2, Sun, Moon, KeyRound, Sparkles } from 'lucide-vue-next'
import { apiFetch } from '@/lib/api'
import { theme, toggleTheme } from '@/lib/theme'
import { motionEnabled, toggleMotion } from '@/lib/motion'

const emit = defineEmits<{ (e: 'logged-in', admin: any): void }>()

const username = ref('')
const password = ref('')
const showPwd = ref(false)
const loading = ref(false)
const errorMsg = ref('')
const shake = ref(false)
const unlocked = ref(false)

async function submit() {
  errorMsg.value = ''
  loading.value = true
  try {
    const res = await apiFetch('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username: username.value.trim(), password: password.value }),
    }, true)
    unlocked.value = true
    window.setTimeout(() => emit('logged-in', res.admin), 220)
  } catch (err: any) {
    errorMsg.value = err?.message || '登录失败'
    shake.value = false
    requestAnimationFrame(() => {
      shake.value = true
      window.setTimeout(() => { shake.value = false }, 460)
    })
  } finally {
    loading.value = false
  }
}
</script>

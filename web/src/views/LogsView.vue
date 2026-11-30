<template>
  <div class="space-y-4">
    <!-- Filtered Summary Strip -->
    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 text-xs">
      <div class="card card-hover p-3 animate-rise">
        <div class="text-[11px] text-slate-400">筛选总请求</div>
        <div class="mt-1 text-base font-bold tabular-nums"><AnimatedNumber :value="summary.total_requests || 0" /></div>
      </div>
      <div class="card card-hover p-3 animate-rise delay-1">
        <div class="text-[11px] text-slate-400">成功率</div>
        <div class="mt-1 text-base font-bold text-emerald-600 dark:text-emerald-400 tabular-nums">{{ filteredSuccessRate }}</div>
      </div>
      <div class="card card-hover p-3 animate-rise delay-2">
        <div class="text-[11px] text-slate-400">消耗总积分</div>
        <div class="mt-1 text-base font-bold text-blue-600 dark:text-blue-400 tabular-nums"><AnimatedNumber :value="summary.total_points || 0" /></div>
      </div>
      <div class="card card-hover p-3 animate-rise delay-2">
        <div class="text-[11px] text-slate-400">总 Tokens（入/出）</div>
        <div class="mt-1 text-xs font-semibold tabular-nums">
          <AnimatedNumber :value="summary.prompt_tokens || 0" /> / <AnimatedNumber :value="summary.completion_tokens || 0" />
        </div>
      </div>
      <div class="card card-hover p-3 animate-rise delay-3">
        <div class="text-[11px] text-slate-400">平均首字 TTFT</div>
        <div class="mt-1 text-base font-bold tabular-nums"><AnimatedNumber :value="summary.avg_ttft_ms || 0" /> ms</div>
      </div>
      <div class="card card-hover p-3 animate-rise delay-4">
        <div class="text-[11px] text-slate-400">平均总耗时</div>
        <div class="mt-1 text-base font-bold tabular-nums"><AnimatedNumber :value="summary.avg_latency_ms || 0" /> ms</div>
      </div>
    </div>

    <!-- Filter & Action Bar -->
    <div class="card p-4 flex flex-wrap items-center gap-2.5 text-xs">
      <div class="relative flex-1 min-w-[200px]">
        <Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
        <input
          v-model="filters.q"
          @keyup.enter="search"
          placeholder="搜索 Request ID、模型、账号、Key、IP 或报错..."
          class="input-base w-full h-9 pl-8 pr-3"
        />
      </div>

      <select v-model="filters.dialect" @change="search" class="input-base h-9 px-2.5">
        <option value="">全部协议</option>
        <option value="openai">OpenAI Chat</option>
        <option value="responses">OpenAI Responses</option>
        <option value="anthropic">Anthropic</option>
        <option value="playground">Playground</option>
      </select>

      <select v-model="filters.status" @change="search" class="input-base h-9 px-2.5">
        <option value="">全部状态</option>
        <option value="ok">成功 (2xx)</option>
        <option value="error">失败 (4xx/5xx)</option>
      </select>

      <label class="inline-flex items-center gap-1.5 px-2.5 h-9 rounded-xl border border-slate-200 dark:border-slate-700 cursor-pointer select-none">
        <input type="checkbox" v-model="autoRefresh" class="rounded accent-blue-600" />
        <span>5s 实时刷新</span>
      </label>

      <button type="button" @click="search" class="btn-primary inline-flex items-center gap-1.5 h-9 px-4 rounded-xl font-medium cursor-pointer">
        <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
        查询
      </button>

      <a :href="exportUrl" class="btn-ripple inline-flex items-center gap-1.5 h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 font-medium">
        <Download class="w-3.5 h-3.5" />
        导出 CSV
      </a>

      <button type="button" @click="clearAll" class="btn-ripple inline-flex items-center gap-1 h-9 px-3 rounded-xl border border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/10 font-medium cursor-pointer">
        <Trash2 class="w-3.5 h-3.5" />
        清空
      </button>
    </div>

    <!-- Table -->
    <div class="card overflow-hidden animate-rise delay-2">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead>
            <tr class="border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 text-slate-500 dark:text-slate-400">
              <th class="py-3 px-4 font-medium">时间 / Request ID</th>
              <th class="py-3 px-3 font-medium">协议 / 模型（映射）</th>
              <th class="py-3 px-3 font-medium">状态</th>
              <th class="py-3 px-3 font-medium">TTFT / 总耗时</th>
              <th class="py-3 px-3 font-medium">Tokens</th>
              <th class="py-3 px-3 font-medium">积分</th>
              <th class="py-3 px-3 font-medium">API Key / 账号</th>
              <th class="py-3 px-4 font-medium">IP / 错误详情</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
            <tr v-if="!loading && items.length === 0">
              <td colspan="8" class="py-12 text-center text-slate-400">暂无符合条件的调用日志</td>
            </tr>
            <tr v-for="row in items" :key="row.id" class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30 transition">
              <td class="py-3 px-4 tabular-nums whitespace-nowrap">
                <div class="text-[11px] text-slate-600 dark:text-slate-300">{{ formatTime(row.created_at) }}</div>
                <div v-if="row.request_id" class="text-[10px] font-mono text-slate-400">{{ row.request_id }}</div>
              </td>
              <td class="py-3 px-3">
                <div class="flex items-center gap-1 flex-wrap">
                  <span
                    class="px-1.5 py-0.5 rounded text-[10px] font-medium uppercase"
                    :class="{
                      'bg-blue-50 dark:bg-blue-500/15 text-blue-600 dark:text-blue-300': row.dialect === 'openai',
                      'bg-cyan-50 dark:bg-cyan-500/15 text-cyan-700 dark:text-cyan-300': row.dialect === 'responses',
                      'bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300': row.dialect === 'anthropic',
                      'bg-violet-50 dark:bg-violet-500/15 text-violet-700 dark:text-violet-300': row.dialect === 'playground',
                    }"
                  >{{ row.dialect }}</span>
                  <span v-if="row.stream" class="px-1 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px] text-slate-500">SSE</span>
                  <span v-if="row.retry_count > 0" class="px-1 py-0.5 rounded bg-amber-50 dark:bg-amber-500/15 text-amber-600 text-[10px]">重试×{{ row.retry_count }}</span>
                </div>
                <div class="font-mono font-medium mt-0.5">
                  <template v-if="row.requested_model && row.requested_model !== row.model">
                    <span class="text-slate-400">{{ row.requested_model }}</span> → <span>{{ row.model }}</span>
                  </template>
                  <template v-else>{{ row.model || '—' }}</template>
                </div>
              </td>
              <td class="py-3 px-3">
                <span
                  class="px-2 py-0.5 rounded-full font-mono text-[11px] font-medium"
                  :class="row.status_code >= 200 && row.status_code < 300
                    ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                    : 'bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400'"
                >{{ row.status_code }}</span>
              </td>
              <td class="py-3 px-3 tabular-nums whitespace-nowrap">
                <div class="font-medium">{{ row.ttft_ms ? `${row.ttft_ms} ms` : '—' }}</div>
                <div class="text-[10px] text-slate-400">总 {{ row.latency_ms }} ms</div>
              </td>
              <td class="py-3 px-3 tabular-nums whitespace-nowrap">
                <span>{{ row.prompt_tokens }} / {{ row.completion_tokens }}</span>
                <span v-if="row.reasoning_tokens" class="block text-[10px] text-violet-500">思考 {{ row.reasoning_tokens }}</span>
              </td>
              <td class="py-3 px-3 tabular-nums font-medium">{{ row.points_consumed }}</td>
              <td class="py-3 px-3">
                <div class="font-medium">{{ row.api_key_name || '控制台测试' }}</div>
                <div class="text-[11px] text-slate-400">{{ row.account_name || '—' }}</div>
              </td>
              <td class="py-3 px-4">
                <div class="font-mono text-[11px] text-slate-400">{{ row.client_ip || '—' }}</div>
                <div v-if="row.error_msg" class="text-[11px] text-rose-500 max-w-[220px] truncate mt-0.5" :title="row.error_msg">
                  {{ row.error_msg }}
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="px-4 py-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between text-xs text-slate-500">
        <span class="tabular-nums">共 {{ total }} 条 · 第 {{ page }} / {{ totalPages }} 页</span>
        <div class="flex items-center gap-1.5">
          <button type="button" :disabled="page <= 1" @click="goPage(page - 1)" class="px-3 py-1 rounded-lg border border-slate-200 dark:border-slate-700 disabled:opacity-40 cursor-pointer">上一页</button>
          <button type="button" :disabled="page >= totalPages" @click="goPage(page + 1)" class="px-3 py-1 rounded-lg border border-slate-200 dark:border-slate-700 disabled:opacity-40 cursor-pointer">下一页</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { Search, RefreshCw, Download, Trash2 } from 'lucide-vue-next'
import { apiFetch, apiUrl, formatTime } from '@/lib/api'
import { pushToast } from '@/lib/toast'
import AnimatedNumber from '@/components/AnimatedNumber.vue'

const items = ref<any[]>([])
const summary = ref<any>({
  total_requests: 0, error_requests: 0, total_points: 0, prompt_tokens: 0, completion_tokens: 0, avg_latency_ms: 0, avg_ttft_ms: 0,
})
const total = ref(0)
const page = ref(1)
const pageSize = 25
const loading = ref(false)
const autoRefresh = ref(false)
let timer: number | null = null

const filters = reactive({ q: '', dialect: '', status: '' })

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const filteredSuccessRate = computed(() => {
  const t = summary.value.total_requests || 0
  const e = summary.value.error_requests || 0
  if (!t) return '100%'
  return `${(((t - e) / t) * 100).toFixed(1)}%`
})

const exportUrl = computed(() => {
  const params = new URLSearchParams()
  if (filters.q.trim()) params.set('q', filters.q.trim())
  if (filters.dialect) params.set('dialect', filters.dialect)
  if (filters.status) params.set('status', filters.status)
  return apiUrl(`/logs/export?${params.toString()}`)
})

watch(autoRefresh, (val) => {
  if (timer) { clearInterval(timer); timer = null }
  if (val) timer = window.setInterval(load, 5000)
})

async function load() {
  loading.value = true
  try {
    const params = new URLSearchParams({ page: String(page.value), page_size: String(pageSize) })
    if (filters.q.trim()) params.set('q', filters.q.trim())
    if (filters.dialect) params.set('dialect', filters.dialect)
    if (filters.status) params.set('status', filters.status)
    const res = await apiFetch(`/logs?${params.toString()}`)
    items.value = res.items || []
    if (res.summary) summary.value = res.summary
    total.value = res.total || 0
  } catch (err: any) {
    pushToast(err?.message || '加载日志失败', 'error')
  } finally {
    loading.value = false
  }
}

function search() { page.value = 1; load() }
function goPage(p: number) { page.value = p; load() }

async function clearAll() {
  if (!window.confirm('确定清空全部历史请求日志吗？此操作不可撤销。')) return
  try {
    const res = await apiFetch('/logs', { method: 'DELETE' })
    pushToast(`已清空 ${res.deleted || 0} 条日志`, 'success')
    await load()
  } catch (err: any) { pushToast(err?.message || '清空失败', 'error') }
}

defineExpose({ load })
onMounted(load)
onUnmounted(() => { if (timer) clearInterval(timer) })
</script>

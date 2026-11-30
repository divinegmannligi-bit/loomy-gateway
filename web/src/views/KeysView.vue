<template>
  <div class="space-y-4">
    <!-- Top bar -->
    <div class="card card-hover p-4 flex flex-wrap items-center justify-between gap-3 animate-rise">
      <div class="text-xs text-slate-500 dark:text-slate-400">
        支持独立 <b>RPM 限流</b>、<b>IP/CIDR 白名单</b>、<b>绑定号池分组</b>、模型白名单与积分上限，与管理后台完全隔离
      </div>
      <button
        type="button"
        @click="openCreate"
        class="btn-primary inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-medium cursor-pointer"
      >
        <Plus class="w-3.5 h-3.5" />
        签发新 API Key
      </button>
    </div>

    <!-- One-time plain key banner -->
    <Transition name="page-morph">
      <div
        v-if="createdPlainKey"
        class="rounded-2xl border border-emerald-300 dark:border-emerald-500/40 bg-emerald-50/90 dark:bg-emerald-500/10 p-4 space-y-2.5 match-flash"
      >
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2 text-xs font-semibold text-emerald-800 dark:text-emerald-300">
            <CheckCircle2 class="w-4 h-4" />
            <span>新密钥已生成 — 请立即复制保存，关闭后将不再显示完整明文</span>
          </div>
          <button type="button" @click="createdPlainKey = ''" class="text-xs text-emerald-700 dark:text-emerald-300 hover:underline cursor-pointer">
            我已保存
          </button>
        </div>
        <div class="flex items-center gap-2">
          <code class="flex-1 rounded-xl bg-white dark:bg-slate-900 border border-emerald-200 dark:border-emerald-500/30 px-3.5 py-2.5 font-mono text-xs select-all break-all">
            {{ createdPlainKey }}
          </code>
          <button type="button" @click="copyPlain" class="btn-ripple shrink-0 inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-medium cursor-pointer">
            <Copy class="w-3.5 h-3.5" />
            复制密钥
          </button>
        </div>
      </div>
    </Transition>

    <!-- Empty -->
    <div v-if="!loading && keys.length === 0" class="card p-12 text-center animate-rise delay-1">
      <div class="w-14 h-14 mx-auto rounded-2xl bg-gradient-to-br from-blue-500/15 to-indigo-500/15 border border-blue-500/20 flex items-center justify-center text-blue-500 mb-3.5 animate-float">
        <KeyRound class="w-7 h-7" />
      </div>
      <h3 class="text-sm font-semibold">尚未签发任何 API Key</h3>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">可按人或应用分发独立密钥，精细控制速率、IP 白名单、分组与额度。</p>
      <button type="button" @click="openCreate" class="btn-primary mt-5 px-5 py-2.5 rounded-xl text-xs font-medium cursor-pointer">
        立即签发第一个 Key
      </button>
    </div>

    <!-- Table -->
    <div v-else class="card overflow-hidden animate-rise delay-1">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead>
            <tr class="border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 text-slate-500 dark:text-slate-400">
              <th class="py-3 px-4 font-medium">名称 / 前缀</th>
              <th class="py-3 px-3 font-medium">状态</th>
              <th class="py-3 px-3 font-medium">风控约束（RPM / IP / 分组）</th>
              <th class="py-3 px-3 font-medium">积分用量 / 限额</th>
              <th class="py-3 px-3 font-medium">调用 / Tokens</th>
              <th class="py-3 px-3 font-medium">到期 / 最近使用</th>
              <th class="py-3 px-4 font-medium text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
            <tr v-for="k in keys" :key="k.id" class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30 transition">
              <td class="py-3.5 px-4">
                <div class="font-semibold text-slate-800 dark:text-slate-100">{{ k.name }}</div>
                <div class="font-mono text-[11px] text-slate-400 mt-0.5">{{ k.key_prefix }}</div>
                <div v-if="k.note" class="text-[11px] text-slate-500 mt-0.5">{{ k.note }}</div>
              </td>
              <td class="py-3.5 px-3 whitespace-nowrap">
                <span v-if="!k.enabled" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-slate-400"></span>禁用
                </span>
                <span v-else-if="isExpired(k)" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-rose-50 dark:bg-rose-500/15 text-rose-600 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-rose-500"></span>已过期
                </span>
                <span v-else-if="k.points_limit && k.points_used >= k.points_limit" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-amber-50 dark:bg-amber-500/15 text-amber-700 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>耗尽
                </span>
                <span v-else class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>正常
                </span>
              </td>
              <td class="py-3.5 px-3 space-y-1">
                <div class="flex flex-wrap gap-1">
                  <span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px]">
                    {{ k.rpm_limit ? `${k.rpm_limit} RPM` : '不限速' }}
                  </span>
                  <span v-if="k.account_group" class="px-1.5 py-0.5 rounded bg-violet-50 dark:bg-violet-500/15 text-violet-600 dark:text-violet-300 text-[10px]">
                    组: {{ k.account_group }}
                  </span>
                  <span v-if="k.ip_whitelist" class="px-1.5 py-0.5 rounded bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 text-[10px]" :title="k.ip_whitelist">
                    IP 白名单
                  </span>
                  <span v-if="!k.allowed_models?.length" class="px-1.5 py-0.5 rounded bg-blue-50 dark:bg-blue-500/15 text-blue-600 dark:text-blue-300 text-[10px]">
                    全部模型
                  </span>
                  <span v-else class="px-1.5 py-0.5 rounded bg-blue-50 dark:bg-blue-500/15 text-blue-600 dark:text-blue-300 text-[10px]" :title="k.allowed_models.join(', ')">
                    限 {{ k.allowed_models.length }} 模型
                  </span>
                </div>
              </td>
              <td class="py-3.5 px-3 tabular-nums">
                <div>
                  <b>{{ formatNumber(k.points_used) }}</b>
                  <span class="text-slate-400"> / {{ k.points_limit ? formatNumber(k.points_limit) : '无限' }}</span>
                </div>
                <div v-if="k.points_limit" class="w-24 h-1.5 mt-1 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
                  <div class="h-full rounded-full" :class="k.points_used >= k.points_limit ? 'bg-rose-500' : 'bg-blue-500'" :style="{ width: Math.min(100, Math.round((k.points_used / k.points_limit) * 100)) + '%' }" />
                </div>
              </td>
              <td class="py-3.5 px-3 tabular-nums">
                <div>{{ formatNumber(k.request_count) }} 次</div>
                <div class="text-[10px] text-slate-400">
                  入 {{ formatNumber(k.prompt_tokens_used) }} / 出 {{ formatNumber(k.completion_tokens_used) }}
                </div>
              </td>
              <td class="py-3.5 px-3 text-[11px] text-slate-500 dark:text-slate-400 tabular-nums">
                <div>到期: {{ k.expires_at ? formatTime(k.expires_at).slice(0, 10) : '永不过期' }}</div>
                <div class="mt-0.5">最近: {{ formatTime(k.last_used_at) }}</div>
              </td>
              <td class="py-3.5 px-4 text-right whitespace-nowrap">
                <div class="inline-flex items-center gap-0.5">
                  <button type="button" @click="openEdit(k)" title="编辑" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-blue-600 cursor-pointer"><Pencil class="w-3.5 h-3.5" /></button>
                  <button type="button" @click="rotateKey(k)" title="轮换重签密钥" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-amber-600 cursor-pointer"><RefreshCcw class="w-3.5 h-3.5" /></button>
                  <button type="button" @click="resetUsage(k)" title="清零用量统计" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-violet-600 cursor-pointer"><Eraser class="w-3.5 h-3.5" /></button>
                  <button type="button" @click="toggleKey(k)" :title="k.enabled ? '禁用' : '启用'" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer" :class="k.enabled ? 'text-emerald-600' : 'text-slate-400'"><Power class="w-3.5 h-3.5" /></button>
                  <button type="button" @click="deleteKey(k)" title="删除" class="p-1.5 rounded-lg hover:bg-rose-50 dark:hover:bg-rose-500/15 text-slate-400 hover:text-rose-600 cursor-pointer"><Trash2 class="w-3.5 h-3.5" /></button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Create / Edit Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showModal = false">
      <div class="card w-full max-w-lg p-6 shadow-2xl space-y-4 max-h-[90vh] overflow-y-auto">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold">{{ editingId ? '编辑 API Key' : '签发新 API Key' }}</h3>
          <button type="button" @click="showModal = false" class="p-1 text-slate-400 cursor-pointer"><X class="w-5 h-5" /></button>
        </div>

        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-500 mb-1">密钥名称 *</label>
            <input v-model="form.name" placeholder="例如 Claude Code 个人 / 业务应用 A" class="input-base w-full h-9 px-3" />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
            <div>
              <label class="block text-slate-500 mb-1">积分上限（0=不限）</label>
              <input v-model.number="form.pointsLimit" type="number" min="0" placeholder="不限" class="input-base w-full h-9 px-3" />
            </div>
            <div>
              <label class="block text-slate-500 mb-1">每分钟限速 RPM</label>
              <input v-model.number="form.rpmLimit" type="number" min="0" placeholder="0=不限" class="input-base w-full h-9 px-3" />
            </div>
            <div>
              <label class="block text-slate-500 mb-1">绑定号池分组</label>
              <select v-model="form.accountGroup" class="input-base w-full h-9 px-2.5">
                <option value="">全部可用分组</option>
                <option v-for="g in groups" :key="g" :value="g">{{ g }}</option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <div>
              <label class="block text-slate-500 mb-1">到期日期（留空永不过期）</label>
              <input v-model="form.expiresDate" type="date" class="input-base w-full h-9 px-3" />
            </div>
            <div>
              <label class="block text-slate-500 mb-1">备注</label>
              <input v-model="form.note" placeholder="用途或分发对象" class="input-base w-full h-9 px-3" />
            </div>
          </div>

          <div>
            <label class="block text-slate-500 mb-1">IP / CIDR 白名单（留空不限，多个逗号分隔）</label>
            <input v-model="form.ipWhitelist" placeholder="例如 1.2.3.4, 10.0.0.0/24" class="input-base w-full h-9 px-3 font-mono" />
          </div>

          <div>
            <label class="block text-slate-500 mb-1.5">模型白名单（不勾选 = 允许全部模型）</label>
            <div class="flex flex-wrap gap-1.5 p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 max-h-32 overflow-y-auto">
              <button
                v-for="m in availableModels"
                :key="m.id"
                type="button"
                @click="toggleModelSelect(m.id)"
                :class="form.allowedModels.includes(m.id)
                  ? 'bg-blue-600 text-white border-blue-600'
                  : 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700'"
                class="px-2 py-1 rounded-lg border font-mono text-[11px] transition cursor-pointer"
              >{{ m.id }}</button>
            </div>
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium cursor-pointer">取消</button>
          <button type="button" @click="submitModal" :disabled="saving" class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-700 text-white text-xs font-medium disabled:opacity-50 cursor-pointer">
            <Loader2 v-if="saving" class="w-3.5 h-3.5 animate-spin" />
            {{ editingId ? '保存修改' : '确认签发' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Plus, KeyRound, CheckCircle2, Copy, Pencil, Power, Trash2, X, Loader2, RefreshCcw, Eraser } from 'lucide-vue-next'
import { apiFetch, copyToClipboard, formatNumber, formatTime } from '@/lib/api'
import { pushToast } from '@/lib/toast'

const keys = ref<any[]>([])
const groups = ref<string[]>(['default'])
const availableModels = ref<any[]>([])
const loading = ref(false)
const createdPlainKey = ref('')

const showModal = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)
const form = reactive({
  name: '',
  pointsLimit: null as number | null,
  rpmLimit: 0,
  accountGroup: '',
  ipWhitelist: '',
  expiresDate: '',
  allowedModels: [] as string[],
  note: '',
})

function isExpired(k: any): boolean {
  return Boolean(k.expires_at && k.expires_at > 0 && k.expires_at * 1000 <= Date.now())
}

async function load() {
  loading.value = true
  try {
    const [res, dash] = await Promise.all([apiFetch('/keys'), apiFetch('/dashboard')])
    keys.value = res.keys || []
    groups.value = res.groups || ['default']
    availableModels.value = dash.models || []
  } catch (err: any) {
    pushToast(err?.message || '加载密钥列表失败', 'error')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  Object.assign(form, { name: '', pointsLimit: null, rpmLimit: 0, accountGroup: '', ipWhitelist: '', expiresDate: '', allowedModels: [], note: '' })
  showModal.value = true
}

function openEdit(k: any) {
  editingId.value = k.id
  form.name = k.name
  form.pointsLimit = k.points_limit ?? null
  form.rpmLimit = k.rpm_limit || 0
  form.accountGroup = k.account_group || ''
  form.ipWhitelist = k.ip_whitelist || ''
  form.expiresDate = k.expires_at ? new Date(k.expires_at * 1000).toISOString().slice(0, 10) : ''
  form.allowedModels = [...(k.allowed_models || [])]
  form.note = k.note || ''
  showModal.value = true
}

function toggleModelSelect(id: string) {
  const idx = form.allowedModels.indexOf(id)
  if (idx >= 0) form.allowedModels.splice(idx, 1)
  else form.allowedModels.push(id)
}

async function submitModal() {
  if (!form.name.trim()) { pushToast('请填写密钥名称', 'error'); return }
  const expiresAt = form.expiresDate ? Math.floor(new Date(form.expiresDate + 'T23:59:59').getTime() / 1000) : null
  const pointsLimit = form.pointsLimit && form.pointsLimit > 0 ? Math.floor(form.pointsLimit) : null
  const body = {
    name: form.name.trim(),
    allowed_models: form.allowedModels,
    points_limit: pointsLimit,
    rpm_limit: Math.max(0, Number(form.rpmLimit) || 0),
    ip_whitelist: form.ipWhitelist.trim(),
    account_group: form.accountGroup.trim(),
    expires_at: expiresAt,
    note: form.note.trim(),
  }
  saving.value = true
  try {
    if (editingId.value) {
      await apiFetch(`/keys/${editingId.value}`, { method: 'PATCH', body: JSON.stringify(body) })
      pushToast('密钥配置已更新', 'success')
    } else {
      const res = await apiFetch('/keys', { method: 'POST', body: JSON.stringify(body) })
      createdPlainKey.value = res.plain_key || ''
      pushToast('新 API Key 已签发', 'success')
    }
    showModal.value = false
    await load()
  } catch (err: any) {
    pushToast(err?.message || '操作失败', 'error')
  } finally {
    saving.value = false
  }
}

async function copyPlain() {
  if (await copyToClipboard(createdPlainKey.value)) pushToast('已复制到剪贴板', 'success')
}
async function rotateKey(k: any) {
  if (!window.confirm(`确定轮换重签 "${k.name}"？旧密钥将立即失效，原用量统计和配置保持不变。`)) return
  try {
    const res = await apiFetch(`/keys/${k.id}/rotate`, { method: 'POST' })
    createdPlainKey.value = res.plain_key || ''
    pushToast('密钥已轮换，请复制新明文', 'success')
    await load()
  } catch (err: any) { pushToast(err?.message || '轮换失败', 'error') }
}
async function resetUsage(k: any) {
  if (!window.confirm(`确定清零 "${k.name}" 的积分和调用次数统计吗？`)) return
  try {
    await apiFetch(`/keys/${k.id}`, { method: 'PATCH', body: JSON.stringify({ reset_usage: true }) })
    pushToast('用量统计已清零', 'success')
    await load()
  } catch (err: any) { pushToast(err?.message || '清零失败', 'error') }
}
async function toggleKey(k: any) {
  try {
    await apiFetch(`/keys/${k.id}`, { method: 'PATCH', body: JSON.stringify({ enabled: !k.enabled }) })
    await load()
  } catch (err: any) { pushToast(err?.message || '操作失败', 'error') }
}
async function deleteKey(k: any) {
  if (!window.confirm(`确定永久删除 API Key "${k.name}" 吗？`)) return
  try {
    await apiFetch(`/keys/${k.id}`, { method: 'DELETE' })
    pushToast(`已删除 ${k.name}`, 'success')
    await load()
  } catch (err: any) { pushToast(err?.message || '删除失败', 'error') }
}

defineExpose({ load })
onMounted(load)
</script>

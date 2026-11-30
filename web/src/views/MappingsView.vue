<template>
  <div class="space-y-4">
    <!-- Top bar + Preset buttons -->
    <div class="card card-hover p-4 flex flex-wrap items-center justify-between gap-3 animate-rise">
      <div>
        <div class="text-sm font-semibold">模型别名映射（Model Alias Mapping）</div>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          把客户端发来的 <code class="font-mono">claude-sonnet-4-5</code> / <code class="font-mono">gpt-4o</code> 等模型名自动路由到 Loomy 真实模型
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          @click="applyPreset('claude')"
          class="btn-ripple px-3 py-2 rounded-xl border border-amber-200 dark:border-amber-500/30 bg-amber-50 dark:bg-amber-500/10 text-amber-700 dark:text-amber-300 text-xs font-medium hover:bg-amber-100 dark:hover:bg-amber-500/20 cursor-pointer"
        >
          一键导入 Claude Code 预设
        </button>
        <button
          type="button"
          @click="applyPreset('openai')"
          class="btn-ripple px-3 py-2 rounded-xl border border-blue-200 dark:border-blue-500/30 bg-blue-50 dark:bg-blue-500/10 text-blue-700 dark:text-blue-300 text-xs font-medium hover:bg-blue-100 dark:hover:bg-blue-500/20 cursor-pointer"
        >
          一键导入 OpenAI 预设
        </button>
        <button
          type="button"
          @click="openCreate"
          class="btn-primary inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-medium cursor-pointer"
        >
          <Plus class="w-3.5 h-3.5" />
          新建映射
        </button>
      </div>
    </div>

    <!-- Empty -->
    <div v-if="!loading && mappings.length === 0" class="card p-12 text-center animate-rise delay-1">
      <div class="w-14 h-14 mx-auto rounded-2xl bg-gradient-to-br from-blue-500/15 to-indigo-500/15 border border-blue-500/20 flex items-center justify-center text-blue-500 mb-3.5 animate-float">
        <GitBranch class="w-7 h-7" />
      </div>
      <h3 class="text-sm font-semibold">尚未配置模型映射</h3>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-1 max-w-md mx-auto">
        当客户端（如 Claude Code、Cursor、沉浸式翻译）请求官方模型名时，配置映射即可精准指向你想要的高性价比或旗舰 Loomy 模型。
      </p>
    </div>

    <!-- Table -->
    <div v-else class="card overflow-hidden animate-rise delay-1">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead>
            <tr class="border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 text-slate-500 dark:text-slate-400">
              <th class="py-3 px-4 font-medium">客户端请求模型（源）</th>
              <th class="py-3 px-3 font-medium"></th>
              <th class="py-3 px-3 font-medium">映射目标模型（Loomy 上游）</th>
              <th class="py-3 px-3 font-medium">状态</th>
              <th class="py-3 px-3 font-medium">备注</th>
              <th class="py-3 px-4 font-medium text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
            <tr v-for="m in mappings" :key="m.id" class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30 transition">
              <td class="py-3.5 px-4 font-mono font-semibold">{{ m.source_model }}</td>
              <td class="py-3.5 px-3 text-slate-400"><ArrowRight class="w-3.5 h-3.5" /></td>
              <td class="py-3.5 px-3 font-mono text-blue-600 dark:text-blue-400 font-medium">{{ m.target_model }}</td>
              <td class="py-3.5 px-3">
                <span
                  :class="m.enabled
                    ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                    : 'bg-slate-100 dark:bg-slate-800 text-slate-500'"
                  class="px-2 py-0.5 rounded-full text-[11px]"
                >{{ m.enabled ? '已启用' : '已禁用' }}</span>
              </td>
              <td class="py-3.5 px-3 text-slate-500 dark:text-slate-400">{{ m.note || '—' }}</td>
              <td class="py-3.5 px-4 text-right">
                <div class="inline-flex items-center gap-1">
                  <button type="button" @click="openEdit(m)" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-blue-600 cursor-pointer" title="编辑">
                    <Pencil class="w-3.5 h-3.5" />
                  </button>
                  <button type="button" @click="toggle(m)" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer" :class="m.enabled ? 'text-emerald-600' : 'text-slate-400'" title="启停">
                    <Power class="w-3.5 h-3.5" />
                  </button>
                  <button type="button" @click="remove(m)" class="p-1.5 rounded-lg hover:bg-rose-50 dark:hover:bg-rose-500/15 text-slate-400 hover:text-rose-600 cursor-pointer" title="删除">
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showModal = false">
      <div class="card w-full max-w-md p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold">{{ editId ? '编辑模型映射' : '新建模型映射' }}</h3>
          <button type="button" @click="showModal = false" class="p-1 text-slate-400 hover:text-slate-600 cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-500 mb-1">客户端请求模型名（源）*</label>
            <input v-model="form.source_model" placeholder="例如 claude-sonnet-4-5 或 gpt-4o" class="input-base w-full h-10 px-3 font-mono" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1">Loomy 真实目标模型 *</label>
            <select v-model="form.target_model" class="input-base w-full h-10 px-3 font-mono">
              <option v-for="m in upstreamModels" :key="m.id" :value="m.id">{{ m.id }} {{ m.name ? `(${m.name})` : '' }}</option>
            </select>
          </div>
          <div>
            <label class="block text-slate-500 mb-1">备注（选填）</label>
            <input v-model="form.note" placeholder="用途说明" class="input-base w-full h-10 px-3" />
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium cursor-pointer">取消</button>
          <button type="button" @click="save" :disabled="saving" class="px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-700 text-white text-xs font-medium disabled:opacity-50 cursor-pointer">
            保存映射
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Plus, GitBranch, ArrowRight, Pencil, Power, Trash2, X } from 'lucide-vue-next'
import { apiFetch } from '@/lib/api'
import { pushToast } from '@/lib/toast'

const mappings = ref<any[]>([])
const allModels = ref<any[]>([])
const loading = ref(false)
const showModal = ref(false)
const editId = ref<number | null>(null)
const saving = ref(false)

const form = reactive({
  source_model: '',
  target_model: 'deepseek-v4-flash-0731',
  note: '',
})

const upstreamModels = computed(() => allModels.value.filter((m) => !m.mapped_to))

async function load() {
  loading.value = true
  try {
    const res = await apiFetch('/mappings')
    mappings.value = res.mappings || []
    allModels.value = res.models || []
  } catch (err: any) {
    pushToast(err?.message || '加载模型映射失败', 'error')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editId.value = null
  form.source_model = ''
  form.target_model = upstreamModels.value[0]?.id || 'deepseek-v4-flash-0731'
  form.note = ''
  showModal.value = true
}

function openEdit(m: any) {
  editId.value = m.id
  form.source_model = m.source_model
  form.target_model = m.target_model
  form.note = m.note || ''
  showModal.value = true
}

async function save() {
  if (!form.source_model.trim() || !form.target_model.trim()) {
    pushToast('源模型和目标模型不能为空', 'error')
    return
  }
  saving.value = true
  try {
    if (editId.value) {
      await apiFetch(`/mappings/${editId.value}`, {
        method: 'PATCH',
        body: JSON.stringify(form),
      })
    } else {
      await apiFetch('/mappings', {
        method: 'POST',
        body: JSON.stringify(form),
      })
    }
    pushToast('映射规则已生效', 'success')
    showModal.value = false
    await load()
  } catch (err: any) {
    pushToast(err?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function applyPreset(preset: 'claude' | 'openai') {
  try {
    const res = await apiFetch('/mappings/presets', {
      method: 'POST',
      body: JSON.stringify({ preset }),
    })
    pushToast(`已导入 ${res.applied || 0} 条预设映射规则`, 'success')
    await load()
  } catch (err: any) {
    pushToast(err?.message || '导入预设失败', 'error')
  }
}

async function toggle(m: any) {
  try {
    await apiFetch(`/mappings/${m.id}`, {
      method: 'PATCH',
      body: JSON.stringify({ enabled: !m.enabled }),
    })
    await load()
  } catch (err: any) {
    pushToast(err?.message || '切换失败', 'error')
  }
}

async function remove(m: any) {
  if (!window.confirm(`确定删除映射 "${m.source_model} -> ${m.target_model}"？`)) return
  try {
    await apiFetch(`/mappings/${m.id}`, { method: 'DELETE' })
    pushToast('映射已删除', 'success')
    await load()
  } catch (err: any) {
    pushToast(err?.message || '删除失败', 'error')
  }
}

defineExpose({ load })
onMounted(load)
</script>

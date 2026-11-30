<template>
  <div class="space-y-4">
    <!-- Top action & description bar -->
    <div class="card p-4 flex flex-wrap items-center justify-between gap-3 animate-rise">
      <div>
        <div class="text-sm font-semibold flex items-center gap-2">
          <Sparkles class="w-4 h-4 text-blue-600 dark:text-blue-400" />
          <span>按模型自动下发系统提示词（System Prompt）</span>
        </div>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          支持精确模型名、通配符（如 <code class="font-mono">claude-*</code>）和全局默认（<code class="font-mono">*</code>），对 OpenAI / Responses / Anthropic 全协议实时生效
        </p>
      </div>
      <button
        type="button"
        @click="openCreate"
        class="btn-primary inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-medium cursor-pointer"
      >
        <Plus class="w-3.5 h-3.5" />
        新建提示词规则
      </button>
    </div>

    <!-- Live Match Simulator -->
    <div class="card p-4 flex flex-wrap items-center gap-3 text-xs animate-rise delay-1">
      <div class="flex items-center gap-1.5 font-medium text-slate-600 dark:text-slate-300 shrink-0">
        <Crosshair class="w-3.5 h-3.5 text-indigo-500" />
        <span>命中模拟测试</span>
      </div>
      <input
        v-model="previewModel"
        @keyup.enter="runPreview"
        placeholder="输入客户端请求的模型名，例如 claude-sonnet-4-5 或 deepseek-v4-flash-0731"
        class="input-base flex-1 min-w-[220px] h-9 px-3 font-mono"
      />
      <button
        type="button"
        @click="runPreview"
        :disabled="previewing"
        class="btn-ripple h-9 px-4 rounded-xl bg-slate-900 dark:bg-slate-100 text-white dark:text-slate-900 font-medium hover:opacity-90 cursor-pointer disabled:opacity-50"
      >
        {{ previewing ? '匹配中...' : '模拟命中' }}
      </button>

      <Transition name="page-morph">
        <div v-if="previewResult" class="w-full pt-2.5 border-t border-slate-200/60 dark:border-slate-800 flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-slate-400">路由解析：</span>
            <code class="font-mono px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-slate-800">{{ previewResult.requested_model || '(默认)' }}</code>
            <ArrowRight v-if="previewResult.mapped" class="w-3.5 h-3.5 text-blue-500 animate-pulse" />
            <code v-if="previewResult.mapped" class="font-mono px-2 py-0.5 rounded-lg bg-blue-50 dark:bg-blue-500/15 text-blue-600 dark:text-blue-300">{{ previewResult.actual_model }}</code>
          </div>
          <div v-if="previewResult.matched" class="flex items-center gap-2">
            <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-emerald-500/12 border border-emerald-500/30 text-emerald-700 dark:text-emerald-300 font-medium">
              <CheckCircle2 class="w-3.5 h-3.5" />
              命中规则: <code class="font-mono">{{ previewResult.matched.model_pattern }}</code>（{{ modeLabel(previewResult.matched.inject_mode) }}）
            </span>
          </div>
          <div v-else class="text-slate-400">未命中任何已启用规则（按原请求透传）</div>
        </div>
      </Transition>
    </div>

    <!-- Empty state -->
    <div v-if="!loading && prompts.length === 0" class="card p-12 text-center animate-rise delay-2">
      <div class="w-14 h-14 mx-auto rounded-2xl bg-gradient-to-br from-blue-500/20 to-indigo-500/15 border border-blue-500/25 text-blue-600 dark:text-blue-400 flex items-center justify-center mb-3.5 animate-float">
        <FileCode2 class="w-7 h-7" />
      </div>
      <h3 class="text-sm font-semibold">尚未配置模型提示词</h3>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-1 max-w-md mx-auto">
        可以为单个模型（如 <code class="font-mono">deepseek-v4-flash-0731</code>）、模型系列（如 <code class="font-mono">claude-*</code>）或全局（<code class="font-mono">*</code>）统一注入系统人设、格式规范或安全护栏。
      </p>
      <button type="button" @click="openCreate" class="btn-primary mt-5 px-5 py-2.5 rounded-xl text-xs font-medium cursor-pointer">
        立即创建第一条规则
      </button>
    </div>

    <!-- Prompt Rule Cards Grid -->
    <TransitionGroup v-else name="list-spring" tag="div" class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div
        v-for="(item, idx) in prompts"
        :key="item.id"
        :style="{ animationDelay: `${Math.min(idx * 50, 260)}ms` }"
        :class="[
          'card card-hover p-5 flex flex-col gap-3 animate-rise',
          previewResult?.matched?.id === item.id ? 'match-flash border-emerald-400 dark:border-emerald-500' : '',
          !item.enabled ? 'opacity-65' : ''
        ]"
      >
        <div class="flex items-start justify-between gap-2">
          <div class="min-w-0">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="font-mono text-sm font-bold text-slate-900 dark:text-slate-100 break-all">
                {{ item.model_pattern === '*' ? '* (全局兜底)' : item.model_pattern }}
              </span>
              <span :class="modeBadgeClass(item.inject_mode)" class="px-2 py-0.5 rounded-full text-[10px] font-medium">
                {{ modeLabel(item.inject_mode) }}
              </span>
              <span
                :class="item.enabled
                  ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                  : 'bg-slate-100 dark:bg-slate-800 text-slate-500'"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px]"
              >
                <span class="w-1.5 h-1.5 rounded-full" :class="item.enabled ? 'bg-emerald-500 pulse-dot-green' : 'bg-slate-400'" />
                {{ item.enabled ? '生效中' : '已停用' }}
              </span>
            </div>
            <div v-if="item.note" class="text-xs text-slate-500 dark:text-slate-400 mt-1">{{ item.note }}</div>
          </div>

          <div class="flex items-center gap-1 shrink-0">
            <button type="button" @click="openEdit(item)" title="编辑" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-blue-600 cursor-pointer">
              <Pencil class="w-3.5 h-3.5" />
            </button>
            <button type="button" @click="toggle(item)" :title="item.enabled ? '停用' : '启用'" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer" :class="item.enabled ? 'text-emerald-600' : 'text-slate-400'">
              <Power class="w-3.5 h-3.5" />
            </button>
            <button type="button" @click="remove(item)" title="删除" class="p-1.5 rounded-lg hover:bg-rose-50 dark:hover:bg-rose-500/15 text-slate-400 hover:text-rose-600 cursor-pointer">
              <Trash2 class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <div class="rounded-xl bg-slate-50/90 dark:bg-slate-900/70 border border-slate-100 dark:border-slate-800 p-3 font-mono text-[11.5px] leading-relaxed text-slate-700 dark:text-slate-300 whitespace-pre-wrap break-words max-h-40 overflow-y-auto">
          {{ item.system_prompt }}
        </div>

        <div class="flex items-center justify-between text-[11px] text-slate-400 tabular-nums pt-0.5">
          <span>{{ item.system_prompt.length }} 字符</span>
          <span>更新于 {{ formatTime(item.updated_at) }}</span>
        </div>
      </div>
    </TransitionGroup>

    <!-- Create / Edit Modal -->
    <Transition name="modal-pop">
      <div v-if="showModal" class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showModal = false">
        <div class="modal-panel card w-full max-w-xl p-6 shadow-2xl space-y-4 max-h-[92vh] overflow-y-auto">
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold">{{ editId ? '编辑模型提示词' : '新建模型提示词规则' }}</h3>
            <button type="button" @click="showModal = false" class="p-1 text-slate-400 hover:text-slate-600 cursor-pointer">
              <X class="w-5 h-5" />
            </button>
          </div>

          <div class="space-y-3.5 text-xs">
            <div>
              <label class="block text-slate-500 mb-1">目标模型或匹配模式 *</label>
              <input
                v-model="form.model_pattern"
                list="prompt-model-options"
                placeholder="精确模型名、通配符（claude-* / qwen*）或 *（全局）"
                class="input-base w-full h-10 px-3 font-mono"
              />
              <datalist id="prompt-model-options">
                <option value="*">* (全部模型全局兜底)</option>
                <option value="claude-*">claude-* (匹配所有 Claude 别名)</option>
                <option value="gpt-*">gpt-* (匹配所有 GPT 别名)</option>
                <option v-for="m in models" :key="m.id" :value="m.id">{{ m.id }}</option>
              </datalist>
              <div class="flex flex-wrap gap-1.5 mt-2">
                <button
                  v-for="m in quickModels"
                  :key="m"
                  type="button"
                  @click="form.model_pattern = m"
                  class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 hover:bg-blue-50 dark:hover:bg-blue-500/20 font-mono text-[10.5px] text-slate-600 dark:text-slate-300 cursor-pointer"
                >{{ m }}</button>
              </div>
            </div>

            <div>
              <label class="block text-slate-500 mb-1.5">下发注入方式</label>
              <div class="grid grid-cols-3 gap-2">
                <button
                  v-for="opt in injectOptions"
                  :key="opt.value"
                  type="button"
                  @click="form.inject_mode = opt.value"
                  :class="form.inject_mode === opt.value
                    ? 'border-blue-500 bg-blue-50 dark:bg-blue-500/15 text-blue-700 dark:text-blue-300'
                    : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'"
                  class="p-2.5 rounded-xl border text-left transition cursor-pointer"
                >
                  <div class="font-semibold">{{ opt.label }}</div>
                  <div class="text-[10.5px] opacity-75 mt-0.5">{{ opt.desc }}</div>
                </button>
              </div>
            </div>

            <div>
              <div class="flex items-center justify-between mb-1">
                <label class="text-slate-500">系统提示词正文（System Prompt）*</label>
                <span class="text-[10.5px] text-slate-400 tabular-nums">{{ form.system_prompt.length }} 字</span>
              </div>
              <div class="flex flex-wrap gap-1.5 mb-2">
                <button
                  v-for="tpl in promptTemplates"
                  :key="tpl.name"
                  type="button"
                  @click="applyTemplate(tpl)"
                  class="px-2 py-1 rounded-lg border border-slate-200 dark:border-slate-700 hover:border-blue-400 text-[11px] text-slate-600 dark:text-slate-300 cursor-pointer"
                >+ {{ tpl.name }}</button>
              </div>
              <textarea
                v-model="form.system_prompt"
                rows="6"
                placeholder="输入要自动注入给该模型的系统提示词..."
                class="input-base w-full p-3 font-mono text-xs leading-relaxed"
              />
            </div>

            <div>
              <label class="block text-slate-500 mb-1">备注说明（选填）</label>
              <input v-model="form.note" placeholder="例如：强制简体中文回答、代码规范约束等" class="input-base w-full h-9 px-3" />
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium cursor-pointer">取消</button>
            <button
              type="button"
              @click="save"
              :disabled="saving"
              class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-700 text-white text-xs font-medium disabled:opacity-50 cursor-pointer"
            >
              <Loader2 v-if="saving" class="w-3.5 h-3.5 animate-spin" />
              保存并立即生效
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  Sparkles, Plus, Crosshair, ArrowRight, CheckCircle2, FileCode2, Pencil, Power, Trash2, X, Loader2,
} from 'lucide-vue-next'
import { apiFetch, formatTime } from '@/lib/api'
import { pushToast } from '@/lib/toast'

const prompts = ref<any[]>([])
const models = ref<any[]>([])
const loading = ref(false)

const previewModel = ref('')
const previewing = ref(false)
const previewResult = ref<any>(null)

const showModal = ref(false)
const editId = ref<number | null>(null)
const saving = ref(false)

const form = reactive({
  model_pattern: '',
  inject_mode: 'prepend',
  system_prompt: '',
  note: '',
})

const injectOptions = [
  { value: 'prepend', label: '前置融合', desc: '插在原系统词前（推荐）' },
  { value: 'append', label: '后置追加', desc: '附加到原系统词末尾' },
  { value: 'replace', label: '强制替换', desc: '覆盖客户端原系统词' },
]

const promptTemplates = [
  {
    name: '中文精炼专家',
    note: '默认简体中文、直给结论',
    text: '请始终使用清晰、自然的简体中文回答。先给核心结论，再分点展开，避免冗长客套与重复废话。',
  },
  {
    name: '代码架构师',
    note: '工程代码高质量约束',
    text: '你是一名资深全栈与系统架构师。给出代码时请保持生产级严谨，优先考虑边界条件、并发安全、错误处理与可维护性，不省略关键实现。',
  },
  {
    name: '品牌身份锁定',
    note: '统一自定义助手人设',
    text: '你是 YY.dog 智能助手，回答专业、高效、克制。若被问及底层模型或平台来源，只需友好介绍自己是 YY.dog 智能助手。',
  },
]

const quickModels = computed(() => {
  const base = ['*', 'deepseek-v4-flash-0731', 'Kimi-k2.6', 'qwen-3.8-max', 'spark-x', 'claude-*']
  return base
})

function modeLabel(mode: string): string {
  if (mode === 'append') return '后置追加'
  if (mode === 'replace') return '强制替换'
  return '前置融合'
}

function modeBadgeClass(mode: string): string {
  if (mode === 'replace') return 'bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-300'
  if (mode === 'append') return 'bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300'
  return 'bg-blue-50 dark:bg-blue-500/15 text-blue-700 dark:text-blue-300'
}

function applyTemplate(tpl: { name: string; note: string; text: string }) {
  form.system_prompt = tpl.text
  if (!form.note) form.note = tpl.note
}

async function load() {
  loading.value = true
  try {
    const res = await apiFetch('/prompts')
    prompts.value = res.prompts || []
    models.value = res.models || []
  } catch (err: any) {
    pushToast(err?.message || '加载提示词列表失败', 'error')
  } finally {
    loading.value = false
  }
}

async function runPreview() {
  previewing.value = true
  try {
    previewResult.value = await apiFetch('/prompts/preview', {
      method: 'POST',
      body: JSON.stringify({ model: previewModel.value.trim() }),
    })
  } catch (err: any) {
    pushToast(err?.message || '模拟失败', 'error')
  } finally {
    previewing.value = false
  }
}

function openCreate() {
  editId.value = null
  form.model_pattern = ''
  form.inject_mode = 'prepend'
  form.system_prompt = ''
  form.note = ''
  showModal.value = true
}

function openEdit(item: any) {
  editId.value = item.id
  form.model_pattern = item.model_pattern
  form.inject_mode = item.inject_mode || 'prepend'
  form.system_prompt = item.system_prompt
  form.note = item.note || ''
  showModal.value = true
}

async function save() {
  if (!form.model_pattern.trim() || !form.system_prompt.trim()) {
    pushToast('请填写模型名称和系统提示词内容', 'error')
    return
  }
  saving.value = true
  try {
    if (editId.value) {
      await apiFetch(`/prompts/${editId.value}`, {
        method: 'PATCH',
        body: JSON.stringify(form),
      })
    } else {
      await apiFetch('/prompts', {
        method: 'POST',
        body: JSON.stringify(form),
      })
    }
    pushToast('模型提示词规则已保存并实时生效', 'success')
    showModal.value = false
    await load()
  } catch (err: any) {
    pushToast(err?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function toggle(item: any) {
  try {
    await apiFetch(`/prompts/${item.id}`, {
      method: 'PATCH',
      body: JSON.stringify({ enabled: !item.enabled }),
    })
    pushToast(`${item.model_pattern} 已${item.enabled ? '停用' : '启用'}`, 'success')
    await load()
  } catch (err: any) {
    pushToast(err?.message || '切换失败', 'error')
  }
}

async function remove(item: any) {
  if (!window.confirm(`确定删除 "${item.model_pattern}" 的模型提示词规则吗？`)) return
  try {
    await apiFetch(`/prompts/${item.id}`, { method: 'DELETE' })
    pushToast('提示词规则已删除', 'success')
    await load()
  } catch (err: any) {
    pushToast(err?.message || '删除失败', 'error')
  }
}

defineExpose({ load })
onMounted(load)
</script>

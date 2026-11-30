<template>
  <div class="grid grid-cols-1 lg:grid-cols-4 gap-4">
    <!-- Left controls -->
    <div class="card card-hover p-5 space-y-4 h-fit animate-rise">
      <div>
        <h3 class="text-sm font-semibold">在线连通性测试</h3>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">直接通过管理员会话测试号池与上游模型</p>
      </div>

      <div class="space-y-3 text-xs">
        <div>
          <label class="block text-slate-500 mb-1">选择模型</label>
          <select v-model="model" class="input-base w-full h-10 px-3 font-mono text-xs">
            <option v-for="m in models" :key="m.id" :value="m.id">{{ m.id }}</option>
          </select>
        </div>

        <!-- Live matched model prompt badge -->
        <div
          class="rounded-xl border px-3 py-2 text-[11px] leading-relaxed"
          :class="matchedRule
            ? 'border-emerald-300/70 dark:border-emerald-500/35 bg-emerald-50/70 dark:bg-emerald-500/10 text-emerald-800 dark:text-emerald-300'
            : 'border-slate-200/70 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-900/40 text-slate-500 dark:text-slate-400'"
        >
          <div class="flex items-center gap-1.5 font-semibold">
            <span class="w-1.5 h-1.5 rounded-full" :class="matchedRule ? 'bg-emerald-500 pulse-dot-green' : 'bg-slate-400'" />
            <span v-if="matchedRule">已自动挂载提示词：{{ matchedRule.model_pattern }}</span>
            <span v-else>当前模型未配置后台提示词</span>
          </div>
          <div v-if="matchedRule" class="mt-1 opacity-85 line-clamp-2 font-mono text-[10.5px]">
            [{{ modeLabel(matchedRule.inject_mode) }}] {{ matchedRule.system_prompt }}
          </div>
        </div>

        <div>
          <label class="block text-slate-500 mb-1">附加 System Prompt（选填）</label>
          <textarea v-model="systemPrompt" rows="3" placeholder="你是一个简洁准确的助手" class="input-base w-full p-2.5 text-xs" />
        </div>

        <label class="flex items-center justify-between py-1 cursor-pointer">
          <span class="text-slate-600 dark:text-slate-300">启用 SSE 流式输出</span>
          <input type="checkbox" v-model="stream" class="rounded accent-blue-600" />
        </label>

        <button
          type="button"
          @click="clearChat"
          class="btn-ripple w-full py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
        >
          清空对话
        </button>
      </div>
    </div>

    <!-- Chat area -->
    <div class="card lg:col-span-3 flex flex-col h-[calc(100vh-11rem)] min-h-[480px] overflow-hidden animate-rise delay-1">
      <div ref="scrollEl" class="flex-1 overflow-y-auto p-5 space-y-4">
        <div v-if="messages.length === 0" class="h-full flex flex-col items-center justify-center text-center text-slate-400 px-4">
          <div class="relative w-16 h-16 flex items-center justify-center mb-4 animate-float">
            <div class="orbit-spin absolute inset-0 rounded-full border border-dashed border-blue-500/40" />
            <div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-blue-600/20 to-indigo-600/20 border border-blue-500/30 text-blue-600 dark:text-blue-400 flex items-center justify-center">
              <Sparkles class="w-5 h-5" />
            </div>
          </div>
          <div class="text-sm font-semibold text-slate-700 dark:text-slate-200">发送一条消息测试号池与提示词效果</div>
          <div class="text-xs mt-1 max-w-md">支持实时展示深度思考过程 (reasoning_content)、真实首字延迟与积分统计</div>
          <div class="mt-5 flex flex-wrap justify-center gap-2">
            <button
              v-for="q in quickPrompts"
              :key="q"
              type="button"
              @click="quickSend(q)"
              class="btn-ripple px-3 py-1.5 rounded-full border border-slate-200/80 dark:border-slate-700 bg-white/60 dark:bg-slate-800/60 hover:border-blue-500/50 hover:text-blue-600 dark:hover:text-blue-300 text-xs transition cursor-pointer"
            >{{ q }}</button>
          </div>
        </div>

        <TransitionGroup name="list-spring" tag="div" class="space-y-4">
          <div
            v-for="msg in messages"
            :key="msg.id"
            :class="msg.role === 'user' ? 'justify-end' : 'justify-start'"
            class="flex"
          >
            <div
              :class="[
                msg.role === 'user'
                  ? 'bg-gradient-to-br from-blue-600 to-indigo-600 text-white rounded-2xl rounded-br-sm max-w-[80%] shadow-md shadow-blue-600/20'
                  : 'bg-white/85 dark:bg-slate-800/85 border border-slate-200/70 dark:border-slate-700/70 text-slate-800 dark:text-slate-100 rounded-2xl rounded-bl-sm max-w-[88%]',
                msg.streaming ? 'streaming-aura' : ''
              ]"
              class="px-4 py-3 text-sm leading-relaxed space-y-2 transition-shadow"
            >
              <details
                v-if="msg.reasoning"
                :open="msg.streaming && !msg.content"
                class="rounded-xl bg-black/5 dark:bg-white/5 px-3 py-2 text-xs"
              >
                <summary class="cursor-pointer font-medium text-slate-500 dark:text-slate-400 select-none">
                  思考过程 ({{ msg.reasoning.length }} 字)
                </summary>
                <div class="mt-2 whitespace-pre-wrap text-slate-500 dark:text-slate-400 font-mono text-[11.5px]">{{ msg.reasoning }}</div>
              </details>

              <div class="whitespace-pre-wrap break-words">
                <span v-if="msg.content">{{ msg.content }}</span>
                <span v-else-if="msg.streaming" class="text-slate-400">{{ msg.reasoning ? '正在思考并组织回答' : '正在连接上游并生成响应' }}</span>
                <span v-if="msg.streaming" class="caret-blink inline-block w-1.5 h-4 ml-1 align-middle rounded-xs bg-blue-500" />
              </div>

              <div v-if="msg.meta" class="pt-1 text-[11px] opacity-70 font-mono tabular-nums">
                {{ msg.meta }}
              </div>
            </div>
          </div>
        </TransitionGroup>
      </div>

      <form @submit.prevent="send" class="p-3.5 border-t border-slate-200/60 dark:border-slate-800 flex items-end gap-2.5">
        <textarea
          v-model="input"
          @keydown.enter.exact.prevent="send"
          rows="2"
          placeholder="输入测试消息，Enter 发送，Shift+Enter 换行..."
          class="input-base flex-1 p-3 text-sm resize-none"
        />
        <button
          type="submit"
          :disabled="sending || !input.trim()"
          class="btn-primary h-11 px-4 rounded-xl text-xs font-medium inline-flex items-center gap-1.5 disabled:opacity-50 cursor-pointer shrink-0"
        >
          <Loader2 v-if="sending" class="w-4 h-4 animate-spin" />
          <Send v-else class="w-4 h-4" />
          发送
        </button>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onMounted, reactive, ref, watch } from 'vue'
import { Sparkles, Send, Loader2 } from 'lucide-vue-next'
import { apiFetch, apiUrl } from '@/lib/api'
import { pushToast } from '@/lib/toast'

interface ChatMsg {
  id: number
  role: 'user' | 'assistant'
  content: string
  reasoning?: string
  meta?: string
  streaming?: boolean
}

let msgSeq = 1
const models = ref<any[]>([])
const model = ref('spark-x')
const systemPrompt = ref('')
const stream = ref(true)
const input = ref('')
const sending = ref(false)
const messages = ref<ChatMsg[]>([])
const scrollEl = ref<HTMLElement | null>(null)
const matchedRule = ref<any>(null)

const quickPrompts = [
  '你好，请用一句话自我介绍',
  '请验证你是否收到了系统提示词',
  '写一个 Go 并发安全计数器示例',
]

function modeLabel(mode: string) {
  if (mode === 'append') return '后置追加'
  if (mode === 'replace') return '强制覆盖'
  return '前置拼接'
}

async function checkMatchedPrompt() {
  if (!model.value) {
    matchedRule.value = null
    return
  }
  try {
    const res = await apiFetch('/prompts/preview', {
      method: 'POST',
      body: JSON.stringify({ model: model.value }),
    })
    matchedRule.value = res?.matched || null
  } catch {
    matchedRule.value = null
  }
}

watch(model, checkMatchedPrompt)

function quickSend(q: string) {
  input.value = q
  send()
}

async function load() {
  try {
    const dash = await apiFetch('/dashboard')
    models.value = dash.models || []
    if (models.value.length > 0 && !models.value.some((m) => m.id === model.value)) {
      model.value = dash.settings?.default_model || models.value[0].id
    }
    await checkMatchedPrompt()
  } catch {}
}

function clearChat() {
  messages.value = []
}

function scrollBottom() {
  nextTick(() => {
    if (scrollEl.value) scrollEl.value.scrollTop = scrollEl.value.scrollHeight
  })
}

async function send() {
  const text = input.value.trim()
  if (!text || sending.value) return
  input.value = ''

  messages.value.push(reactive<ChatMsg>({ id: msgSeq++, role: 'user', content: text }))
  const assistantMsg = reactive<ChatMsg>({
    id: msgSeq++,
    role: 'assistant',
    content: '',
    reasoning: '',
    streaming: true,
  })
  messages.value.push(assistantMsg)
  scrollBottom()

  const reqMessages: any[] = []
  if (systemPrompt.value.trim()) {
    reqMessages.push({ role: 'system', content: systemPrompt.value.trim() })
  }
  for (const m of messages.value.slice(0, -1)) {
    reqMessages.push({ role: m.role, content: m.content })
  }

  sending.value = true
  const started = performance.now()
  let ttftMs = 0

  const handleDataLine = (line: string, state: { respModel: string; lastUsage: any }) => {
    const trimmed = line.trim()
    if (!trimmed.startsWith('data:')) return
    const chunk = trimmed.slice(5).trim()
    if (!chunk || chunk === '[DONE]') return
    try {
      const obj = JSON.parse(chunk)
      if (obj.model) state.respModel = obj.model
      if (obj.usage) state.lastUsage = obj.usage
      const delta = obj?.choices?.[0]?.delta || obj?.choices?.[0]?.message || {}
      if (delta.reasoning_content) {
        if (!ttftMs) ttftMs = Math.round(performance.now() - started)
        assistantMsg.reasoning = (assistantMsg.reasoning || '') + delta.reasoning_content
      }
      if (delta.content) {
        if (!ttftMs) ttftMs = Math.round(performance.now() - started)
        assistantMsg.content += delta.content
      }
      scrollBottom()
    } catch {}
  }

  try {
    const resp = await fetch(apiUrl('/playground/chat'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin',
      body: JSON.stringify({
        model: model.value,
        stream: stream.value,
        messages: reqMessages,
      }),
    })

    if (!resp.ok) {
      const errText = await resp.text()
      let msg = errText
      try {
        const j = JSON.parse(errText)
        msg = j?.error?.message || j?.error || errText
      } catch {}
      throw new Error(msg)
    }

    if (!stream.value) {
      const obj = await resp.json()
      const choice = obj?.choices?.[0]?.message || {}
      assistantMsg.content = choice.content || ''
      assistantMsg.reasoning = choice.reasoning_content || ''
      const u = obj?.usage || {}
      const elapsed = ((performance.now() - started) / 1000).toFixed(2)
      assistantMsg.meta =
        `${obj.model || model.value} · ${elapsed}s · tok ${u.prompt_tokens || 0}/${u.completion_tokens || 0}` +
        (u.points_consumed ? ` · ${u.points_consumed} pts` : '')
    } else {
      const reader = resp.body!.getReader()
      const decoder = new TextDecoder()
      let buffer = ''
      const state = { respModel: model.value, lastUsage: null as any }

      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        let idx: number
        while ((idx = buffer.indexOf('\n')) >= 0) {
          const line = buffer.slice(0, idx)
          buffer = buffer.slice(idx + 1)
          handleDataLine(line, state)
        }
      }
      buffer += decoder.decode()
      if (buffer.trim()) {
        for (const line of buffer.split('\n')) {
          handleDataLine(line, state)
        }
      }
      const elapsed = ((performance.now() - started) / 1000).toFixed(2)
      assistantMsg.meta =
        `${state.respModel} · ${elapsed}s` +
        (ttftMs ? ` · 首字 ${ttftMs}ms` : '') +
        (state.lastUsage ? ` · tok ${state.lastUsage.prompt_tokens || 0}/${state.lastUsage.completion_tokens || 0}` : '') +
        (state.lastUsage?.points_consumed ? ` · ${state.lastUsage.points_consumed} pts` : '')
    }
  } catch (err: any) {
    assistantMsg.content = `请求失败: ${err?.message || '未知错误'}`
    pushToast(err?.message || '测试失败', 'error')
  } finally {
    assistantMsg.streaming = false
    sending.value = false
    scrollBottom()
  }
}

defineExpose({ load })
onMounted(load)
</script>

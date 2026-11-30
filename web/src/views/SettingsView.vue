<template>
  <div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
    <div class="lg:col-span-2 space-y-5">
      <!-- Gateway Settings -->
      <div class="card card-hover p-6 space-y-5 animate-rise">
        <div>
          <h3 class="text-sm font-semibold">网关路由、熔断与上游配置</h3>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">持久化至 SQLite，保存后即时热生效，无需重启服务</p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
          <div>
            <label class="block text-slate-500 mb-1.5">号池路由策略</label>
            <select v-model="settings.strategy" class="input-base w-full h-10 px-3">
              <option value="balance">balance · 高积分账号优先（推荐）</option>
              <option value="round_robin">round_robin · 顺序轮询</option>
              <option value="lru">lru · 最久未使用优先</option>
            </select>
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">默认兜底模型</label>
            <input v-model="settings.default_model" class="input-base w-full h-10 px-3 font-mono" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">失败最大重试次数（换号重试）</label>
            <input v-model.number="settings.max_retries" type="number" min="0" max="10" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">单次失败冷却时间（秒）</label>
            <input v-model.number="settings.cooldown_seconds" type="number" min="10" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">连续失败自动熔断阈值（0=关闭）</label>
            <input v-model.number="settings.circuit_breaker_threshold" type="number" min="0" max="50" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">提前自动续期阈值（天）</label>
            <input v-model.number="settings.session_renew_before_days" type="number" min="1" max="13" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">定时刷额度间隔（分钟）</label>
            <input v-model.number="settings.quota_refresh_minutes" type="number" min="5" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">上游请求超时（秒）</label>
            <input v-model.number="settings.timeout_seconds" type="number" min="30" max="3600" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">设备指纹隔离模式</label>
            <select v-model="settings.identity_mode" class="input-base w-full h-10 px-3">
              <option value="per_account">per_account · 每账号独立 devid（推荐）</option>
              <option value="client">client · 模拟官方固定 devid=web</option>
            </select>
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">日志保留天数</label>
            <input v-model.number="settings.log_retention_days" type="number" min="1" max="365" class="input-base w-full h-10 px-3" />
          </div>
          <div class="sm:col-span-2">
            <label class="block text-slate-500 mb-1.5">全局 HTTP 出站代理（留空直连，可被单账号代理覆盖）</label>
            <input v-model="settings.proxy" placeholder="例如 http://127.0.0.1:7890" class="input-base w-full h-10 px-3 font-mono" />
          </div>
          <div class="sm:col-span-2">
            <label class="block text-slate-500 mb-1.5">模型上游地址</label>
            <input v-model="settings.upstream" class="input-base w-full h-10 px-3 font-mono" />
          </div>
        </div>

        <div class="flex flex-wrap gap-5 text-xs">
          <label class="inline-flex items-center gap-2 cursor-pointer">
            <input type="checkbox" v-model="settings.strip_model_prefix" class="rounded accent-blue-600" />
            <span>剥离模型前缀（如 <code class="font-mono">imodel/spark-x</code>）</span>
          </label>
          <label class="inline-flex items-center gap-2 cursor-pointer">
            <input type="checkbox" v-model="settings.expose_alias_models" class="rounded accent-blue-600" />
            <span>在 <code class="font-mono">/v1/models</code> 中暴露已启用的映射别名</span>
          </label>
        </div>

        <div class="pt-1 flex justify-end">
          <button type="button" @click="saveSettings" :disabled="savingSettings" class="btn-primary inline-flex items-center gap-1.5 px-5 py-2.5 rounded-xl text-xs font-medium disabled:opacity-50 cursor-pointer">
            <Loader2 v-if="savingSettings" class="w-3.5 h-3.5 animate-spin" />
            保存网关配置
          </button>
        </div>
      </div>

      <!-- Alerting Card -->
      <div class="card card-hover p-6 space-y-5 animate-rise delay-1">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-sm font-semibold flex items-center gap-2">
              <BellRing class="w-4 h-4 text-amber-500" />
              监控告警推送（Webhook / Telegram）
            </h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">号池低积分、可用账号不足、Session 失效或触发熔断时自动推送通知</p>
          </div>
          <label class="inline-flex items-center gap-2 text-xs font-medium cursor-pointer">
            <input type="checkbox" v-model="settings.alert_enabled" class="rounded accent-blue-600" />
            <span>启用告警</span>
          </label>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
          <div class="sm:col-span-2">
            <label class="block text-slate-500 mb-1.5">Webhook URL（自动兼容飞书 / 钉钉 / 企业微信 / Discord / 通用 JSON）</label>
            <input v-model="settings.alert_webhook_url" placeholder="https://open.feishu.cn/open-apis/bot/v2/hook/..." class="input-base w-full h-10 px-3 font-mono" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">Telegram Bot Token（选填）</label>
            <input v-model="settings.alert_telegram_bot_token" type="password" placeholder="123456:ABC-DEF..." class="input-base w-full h-10 px-3 font-mono" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">Telegram Chat ID（选填）</label>
            <input v-model="settings.alert_telegram_chat_id" placeholder="例如 123456789 或 -100..." class="input-base w-full h-10 px-3 font-mono" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1.5">号池低积分告警阈值（0=关闭）</label>
            <input v-model.number="settings.alert_low_points" type="number" min="0" class="input-base w-full h-10 px-3" />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="block text-slate-500 mb-1.5">最低可用账号</label>
              <input v-model.number="settings.alert_min_usable" type="number" min="0" class="input-base w-full h-10 px-3" />
            </div>
            <div>
              <label class="block text-slate-500 mb-1.5">去重冷却(分)</label>
              <input v-model.number="settings.alert_cooldown_minutes" type="number" min="1" class="input-base w-full h-10 px-3" />
            </div>
          </div>
        </div>

        <div class="flex justify-end gap-2">
          <button type="button" @click="testAlert" :disabled="testingAlert" class="btn-ripple px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer disabled:opacity-50">
            {{ testingAlert ? '发送中...' : '发送测试告警' }}
          </button>
          <button type="button" @click="saveSettings" :disabled="savingSettings" class="btn-primary px-5 py-2 rounded-xl text-xs font-medium cursor-pointer disabled:opacity-50">
            保存告警配置
          </button>
        </div>
      </div>
    </div>

    <!-- Right Column: Security & Admin -->
    <div class="space-y-4">
      <div class="card card-hover p-5 space-y-3 animate-rise delay-1">
        <div class="flex items-center gap-2 text-sm font-semibold">
          <ShieldAlert class="w-4 h-4 text-blue-600 dark:text-blue-400" />
          <span>隐蔽后台入口</span>
        </div>
        <p class="text-xs text-slate-500 dark:text-slate-400">
          根路径 <code class="font-mono">/</code>、<code>/panel</code>、<code>/admin</code> 均返回 404 隐藏，请收藏真实地址：
        </p>
        <div class="flex items-center gap-1.5">
          <code class="flex-1 rounded-xl bg-slate-100 dark:bg-slate-800 px-3 py-2 text-[11px] font-mono truncate">{{ fullAdminUrl }}</code>
          <button type="button" @click="copyAdminUrl" class="btn-ripple px-2.5 py-2 rounded-xl border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer">
            <Copy class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      <div class="card card-hover p-5 space-y-4 animate-rise delay-2">
        <div>
          <h3 class="text-sm font-semibold">修改管理员账号与密码</h3>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">修改密码后自动注销其他所有设备的登录态</p>
        </div>

        <form @submit.prevent="savePassword" class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-500 mb-1">当前密码 *</label>
            <input v-model="pwdForm.currentPassword" type="password" required class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1">新用户名（不改留空）</label>
            <input v-model="pwdForm.newUsername" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1">新密码（至少 8 位）</label>
            <input v-model="pwdForm.newPassword" type="password" minlength="8" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1">确认新密码</label>
            <input v-model="pwdForm.confirmPassword" type="password" class="input-base w-full h-10 px-3" />
          </div>
          <button type="submit" :disabled="savingPwd" class="w-full py-2.5 rounded-xl bg-slate-900 dark:bg-slate-100 text-white dark:text-slate-900 font-medium hover:opacity-90 cursor-pointer disabled:opacity-50">
            {{ savingPwd ? '提交中...' : '更新管理员凭据' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ShieldAlert, Copy, Loader2, BellRing } from 'lucide-vue-next'
import { adminBase, apiFetch, copyToClipboard } from '@/lib/api'
import { pushToast } from '@/lib/toast'

const emit = defineEmits<{ (e: 'admin-updated'): void }>()

const settings = reactive({
  strategy: 'balance',
  max_retries: 2,
  cooldown_seconds: 300,
  circuit_breaker_threshold: 5,
  session_renew_before_days: 3,
  quota_refresh_minutes: 30,
  default_model: 'deepseek-v4-flash-0731',
  strip_model_prefix: true,
  expose_alias_models: true,
  upstream: 'https://loomyad.xunfei.cn/api/v1',
  account_base: 'https://account.xfinfr.com',
  account_appid: 'GM3LOOMY',
  loomy_version: '0.9.38',
  identity_mode: 'per_account',
  proxy: '',
  timeout_seconds: 1200,
  log_retention_days: 30,
  alert_enabled: false,
  alert_webhook_url: '',
  alert_telegram_bot_token: '',
  alert_telegram_chat_id: '',
  alert_low_points: 5000,
  alert_min_usable: 1,
  alert_cooldown_minutes: 30,
})
const adminPath = ref(adminBase)
const savingSettings = ref(false)
const testingAlert = ref(false)

const pwdForm = reactive({ currentPassword: '', newUsername: '', newPassword: '', confirmPassword: '' })
const savingPwd = ref(false)

const fullAdminUrl = computed(() => `${window.location.origin}${adminPath.value}/`)

async function load() {
  try {
    const res = await apiFetch('/settings')
    Object.assign(settings, res.settings || {})
    if (res.admin_path) adminPath.value = res.admin_path
  } catch (err: any) { pushToast(err?.message || '加载设置失败', 'error') }
}

async function saveSettings() {
  savingSettings.value = true
  try {
    const res = await apiFetch('/settings', { method: 'PUT', body: JSON.stringify(settings) })
    Object.assign(settings, res.settings || {})
    pushToast('配置已保存并热生效', 'success')
  } catch (err: any) { pushToast(err?.message || '保存失败', 'error') } finally { savingSettings.value = false }
}

async function testAlert() {
  testingAlert.value = true
  try {
    await apiFetch('/alerts/test', { method: 'POST', body: JSON.stringify(settings) })
    pushToast('测试告警已发送成功', 'success')
  } catch (err: any) { pushToast(err?.message || '发送失败', 'error') } finally { testingAlert.value = false }
}

async function savePassword() {
  if (pwdForm.newPassword && pwdForm.newPassword !== pwdForm.confirmPassword) {
    pushToast('两次输入的新密码不一致', 'error')
    return
  }
  savingPwd.value = true
  try {
    await apiFetch('/auth/password', {
      method: 'POST',
      body: JSON.stringify({
        current_password: pwdForm.currentPassword,
        new_username: pwdForm.newUsername.trim(),
        new_password: pwdForm.newPassword,
      }),
    })
    Object.assign(pwdForm, { currentPassword: '', newUsername: '', newPassword: '', confirmPassword: '' })
    pushToast('管理员凭据已更新，其他设备会话已注销', 'success')
    emit('admin-updated')
  } catch (err: any) { pushToast(err?.message || '修改失败', 'error') } finally { savingPwd.value = false }
}

async function copyAdminUrl() {
  if (await copyToClipboard(fullAdminUrl.value)) pushToast('管理后台地址已复制', 'success')
}

defineExpose({ load })
onMounted(load)
</script>

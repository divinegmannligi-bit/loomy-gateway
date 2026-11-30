<template>
  <div class="space-y-4">
    <!-- Pool Quota & Health Panorama Summary -->
    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
      <div class="card card-hover p-3.5 animate-rise">
        <div class="text-[11px] text-slate-400">号池总可用积分</div>
        <div class="mt-1 text-lg font-bold text-blue-600 dark:text-blue-400 tabular-nums"><AnimatedNumber :value="summary.total_points" /></div>
      </div>
      <div class="card card-hover p-3.5 animate-rise delay-1">
        <div class="text-[11px] text-slate-400">常驻余额汇总</div>
        <div class="mt-1 text-lg font-bold tabular-nums"><AnimatedNumber :value="summary.total_balance" /></div>
      </div>
      <div class="card card-hover p-3.5 animate-rise delay-2">
        <div class="text-[11px] text-slate-400">每日赠送汇总</div>
        <div class="mt-1 text-lg font-bold text-emerald-600 dark:text-emerald-400 tabular-nums"><AnimatedNumber :value="summary.total_daily_balance" /></div>
      </div>
      <div class="card card-hover p-3.5 animate-rise delay-3">
        <div class="text-[11px] text-slate-400">累计消耗 / 请求</div>
        <div class="mt-1 text-sm font-semibold tabular-nums">
          <AnimatedNumber :value="summary.total_points_used" /> pts
          <span class="block text-[11px] font-normal text-slate-400">{{ formatNumber(summary.total_requests) }} 次</span>
        </div>
      </div>
      <div class="card card-hover p-3.5 col-span-2 sm:col-span-1 animate-rise delay-4">
        <div class="text-[11px] text-slate-400">健康分布</div>
        <div class="mt-1 text-xs font-medium tabular-nums space-x-2">
          <span class="text-emerald-600 dark:text-emerald-400">就绪 {{ summary.usable_accounts }}</span>
          <span class="text-amber-600 dark:text-amber-400">冷却 {{ summary.cooldown_accounts }}</span>
          <span class="text-rose-600 dark:text-rose-400">熔断 {{ summary.circuit_broken_accounts }}</span>
        </div>
      </div>
    </div>

    <!-- Filter & Action Bar -->
    <div class="card p-4 flex flex-wrap items-center justify-between gap-3 text-xs">
      <div class="flex flex-wrap items-center gap-2 flex-1 min-w-[260px]">
        <div class="relative flex-1 min-w-[160px] max-w-xs">
          <Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
          <input v-model="searchQ" placeholder="搜名称 / 手机号 / UID..." class="input-base w-full h-9 pl-8 pr-3" />
        </div>
        <select v-model="groupFilter" class="input-base h-9 px-2.5">
          <option value="">全部分组</option>
          <option v-for="g in summary.groups || ['default']" :key="g" :value="g">分组: {{ g }}</option>
        </select>
        <select v-model="statusFilter" class="input-base h-9 px-2.5">
          <option value="">全部状态</option>
          <option value="usable">就绪</option>
          <option value="cooldown">冷却中</option>
          <option value="circuit">已熔断</option>
          <option value="invalid">Session 失效</option>
          <option value="zero">0 积分</option>
          <option value="disabled">已禁用</option>
        </select>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          @click="refreshAll"
          :disabled="refreshingAll"
          class="btn-ripple inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 font-medium hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer disabled:opacity-50"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="refreshingAll ? 'animate-spin text-blue-500' : ''" />
          刷新全部积分
        </button>
        <button
          type="button"
          @click="openImportModal"
          class="btn-ripple inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-blue-200 dark:border-blue-500/30 bg-blue-50 dark:bg-blue-500/10 text-blue-700 dark:text-blue-300 font-medium hover:bg-blue-100 dark:hover:bg-blue-500/20 cursor-pointer"
        >
          <Upload class="w-3.5 h-3.5" />
          批量导入 JSON
        </button>
        <button
          type="button"
          @click="openAddModal"
          class="btn-primary inline-flex items-center gap-1.5 px-4 py-2 rounded-xl font-medium cursor-pointer"
        >
          <Plus class="w-3.5 h-3.5" />
          添加账号
        </button>
      </div>
    </div>

    <!-- Batch Selection Bar -->
    <Transition name="page-morph">
      <div v-if="selectedIds.length > 0" class="card px-4 py-2.5 bg-blue-50/70 dark:bg-blue-500/10 border-blue-200 dark:border-blue-500/30 flex flex-wrap items-center justify-between gap-2 text-xs">
        <span class="font-medium text-blue-700 dark:text-blue-300">已选择 {{ selectedIds.length }} 个账号</span>
        <div class="flex flex-wrap items-center gap-1.5">
          <button type="button" @click="runBatch('refresh_quota')" class="btn-ripple px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-blue-400 cursor-pointer">刷积分</button>
          <button type="button" @click="runBatch('recover')" class="btn-ripple px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-emerald-400 cursor-pointer">解冷却/复熔断</button>
          <button type="button" @click="runBatch('enable')" class="btn-ripple px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 cursor-pointer">启用</button>
          <button type="button" @click="runBatch('disable')" class="btn-ripple px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 cursor-pointer">禁用</button>
          <button type="button" @click="runBatchGroup" class="btn-ripple px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 cursor-pointer">改分组</button>
          <button type="button" @click="runBatch('delete')" class="btn-ripple px-2.5 py-1 rounded-lg bg-rose-600 text-white hover:bg-rose-700 cursor-pointer">批量删除</button>
        </div>
      </div>
    </Transition>

    <!-- Empty state -->
    <div v-if="!loading && accounts.length === 0" class="card p-12 text-center animate-rise delay-2">
      <div class="w-14 h-14 mx-auto rounded-2xl bg-gradient-to-br from-blue-500/15 to-indigo-500/15 border border-blue-500/20 flex items-center justify-center text-blue-500 mb-3.5 animate-float">
        <Users class="w-7 h-7" />
      </div>
      <h3 class="text-sm font-semibold">号池还没有账号</h3>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-1 max-w-sm mx-auto">
        支持直接多选拖拽 <code class="font-mono">account-*.json</code> 文件批量加密入库，也支持账号密码或短信验证码登录。
      </p>
      <div class="mt-5 flex items-center justify-center gap-2.5">
        <button type="button" @click="openImportModal" class="px-4 py-2 rounded-xl bg-blue-600 text-white text-xs font-medium hover:bg-blue-700 cursor-pointer">批量导入 JSON</button>
        <button type="button" @click="openAddModal" class="px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium cursor-pointer">手动添加</button>
      </div>
    </div>

    <!-- Accounts Table -->
    <div v-else class="card overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead>
            <tr class="border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 text-slate-500 dark:text-slate-400">
              <th class="py-3 pl-4 pr-2 w-8">
                <input type="checkbox" :checked="allVisibleSelected" @change="toggleSelectAll" class="rounded accent-blue-600 cursor-pointer" />
              </th>
              <th class="py-3 px-3 font-medium">账号 / 分组</th>
              <th class="py-3 px-3 font-medium">状态</th>
              <th class="py-3 px-3 font-medium">可用积分</th>
              <th class="py-3 px-3 font-medium">Session 有效期</th>
              <th class="py-3 px-3 font-medium">调用 / 消耗</th>
              <th class="py-3 px-3 font-medium">指纹 / 独立代理</th>
              <th class="py-3 px-4 font-medium text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
            <tr v-for="acc in filteredAccounts" :key="acc.id" class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30 transition">
              <td class="py-3.5 pl-4 pr-2">
                <input type="checkbox" :value="acc.id" v-model="selectedIds" class="rounded accent-blue-600 cursor-pointer" />
              </td>
              <td class="py-3.5 px-3">
                <div class="flex items-center gap-1.5 flex-wrap">
                  <span class="font-semibold text-slate-800 dark:text-slate-100">{{ acc.name }}</span>
                  <span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-500 text-[10px]">{{ acc.group_name }}</span>
                  <span v-if="acc.priority > 0" class="px-1.5 py-0.5 rounded bg-blue-50 dark:bg-blue-500/15 text-blue-600 dark:text-blue-300 text-[10px]">P{{ acc.priority }}</span>
                  <span v-if="acc.has_password" class="px-1.5 py-0.5 rounded bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[10px]">自动续期</span>
                </div>
                <div class="text-[11px] text-slate-400 mt-0.5 font-mono">
                  {{ acc.phone || acc.userid || '—' }}
                  <span v-if="acc.nickname" class="ml-1 font-sans">({{ acc.nickname }})</span>
                </div>
                <div v-if="acc.last_error" class="text-[11px] text-rose-500 mt-1 max-w-[240px] truncate" :title="acc.last_error">
                  {{ acc.last_error }}
                </div>
              </td>

              <td class="py-3.5 px-3 whitespace-nowrap">
                <span v-if="!acc.enabled" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-slate-400"></span>禁用
                </span>
                <span v-else-if="acc.circuit_broken" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-rose-100 dark:bg-rose-500/20 text-rose-700 dark:text-rose-300 text-[11px] font-medium">
                  <span class="w-1.5 h-1.5 rounded-full bg-rose-600"></span>已熔断({{ acc.consecutive_failures }})
                </span>
                <span v-else-if="acc.in_cooldown" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>冷却 {{ acc.cooldown_seconds_left }}s
                </span>
                <span v-else-if="!acc.session_valid" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-rose-500"></span>失效
                </span>
                <span v-else-if="acc.available === 0" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>0 积分
                </span>
                <span v-else class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[11px]">
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 pulse-dot-green"></span>就绪
                </span>
              </td>

              <td class="py-3.5 px-3 tabular-nums">
                <div class="font-semibold text-sm">{{ acc.available !== null && acc.available !== undefined ? formatNumber(acc.available) : '未知' }}</div>
                <div v-if="acc.balance !== null || acc.daily_balance !== null" class="text-[11px] text-slate-400">
                  常 {{ acc.balance ?? 0 }} + 赠 {{ acc.daily_balance ?? 0 }}
                </div>
              </td>

              <td class="py-3.5 px-3 tabular-nums">
                <div v-if="acc.session_days_left !== null && acc.session_days_left !== undefined">
                  <span :class="acc.session_days_left < 3 ? 'text-amber-600 dark:text-amber-400 font-semibold' : ''">
                    剩 {{ acc.session_days_left.toFixed(1) }} 天
                  </span>
                </div>
                <div v-else class="text-slate-400">—</div>
                <div class="text-[10px] font-mono text-slate-400 mt-0.5">{{ acc.session_masked }}</div>
              </td>

              <td class="py-3.5 px-3 tabular-nums">
                <div>{{ formatNumber(acc.request_count) }} 次</div>
                <div class="text-[11px] text-slate-400">{{ formatNumber(acc.points_used) }} pts · 错 {{ acc.failure_count }}</div>
              </td>

              <td class="py-3.5 px-3 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                <div>{{ acc.identity?.devid || '—' }}</div>
                <div v-if="acc.proxy_url" class="text-[10px] text-blue-500 truncate max-w-[140px]" :title="acc.proxy_url">{{ acc.proxy_url }}</div>
              </td>

              <td class="py-3.5 px-4 text-right whitespace-nowrap">
                <div class="inline-flex items-center gap-0.5">
                  <button type="button" @click="openRecords(acc)" title="查看官方积分流水" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-indigo-600 cursor-pointer">
                    <ReceiptText class="w-3.5 h-3.5" />
                  </button>
                  <button type="button" @click="doAction(acc, 'quota')" title="刷新积分" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-blue-600 cursor-pointer">
                    <Coins class="w-3.5 h-3.5" />
                  </button>
                  <button type="button" @click="openEditModal(acc)" title="编辑分组/代理/凭据" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-blue-600 cursor-pointer">
                    <Pencil class="w-3.5 h-3.5" />
                  </button>
                  <button v-if="acc.has_password" type="button" @click="doAction(acc, 'renew')" title="强制续期" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-emerald-600 cursor-pointer">
                    <RotateCw class="w-3.5 h-3.5" />
                  </button>
                  <button type="button" @click="doAction(acc, 'rebind')" title="更换设备指纹" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-violet-600 cursor-pointer">
                    <Fingerprint class="w-3.5 h-3.5" />
                  </button>
                  <button v-if="acc.in_cooldown || acc.circuit_broken" type="button" @click="recoverOne(acc)" title="解除冷却/恢复熔断" class="p-1.5 rounded-lg hover:bg-amber-50 dark:hover:bg-amber-500/15 text-amber-500 cursor-pointer">
                    <Zap class="w-3.5 h-3.5" />
                  </button>
                  <button type="button" @click="toggleEnable(acc)" :title="acc.enabled ? '禁用' : '启用'" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer" :class="acc.enabled ? 'text-emerald-600' : 'text-slate-400'">
                    <Power class="w-3.5 h-3.5" />
                  </button>
                  <button type="button" @click="removeAccount(acc)" title="删除" class="p-1.5 rounded-lg hover:bg-rose-50 dark:hover:bg-rose-500/15 text-slate-400 hover:text-rose-600 cursor-pointer">
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Official Points Ledger Modal -->
    <div v-if="recordsAcc" class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4" @click.self="recordsAcc = null">
      <div class="card w-full max-w-2xl p-6 shadow-2xl space-y-4 max-h-[85vh] flex flex-col">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-base font-semibold">官方积分账单流水 · {{ recordsAcc.name }}</h3>
            <p class="text-xs text-slate-400 mt-0.5" v-if="ledger">
              可用 {{ formatNumber(ledger.available_balance) }} = 常驻 {{ formatNumber(ledger.balance) }} + 每日赠送 {{ formatNumber(ledger.daily_balance) }}
            </p>
          </div>
          <button type="button" @click="recordsAcc = null" class="p-1 text-slate-400 hover:text-slate-600 cursor-pointer"><X class="w-5 h-5" /></button>
        </div>

        <div v-if="loadingLedger" class="py-12 flex justify-center"><Loader2 class="w-5 h-5 animate-spin text-blue-600" /></div>
        <div v-else class="overflow-y-auto flex-1 border border-slate-100 dark:border-slate-800 rounded-xl">
          <table class="w-full text-left text-xs border-collapse">
            <thead>
              <tr class="border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/60 text-slate-500">
                <th class="py-2.5 px-3 font-medium">时间 / 周期</th>
                <th class="py-2.5 px-3 font-medium">模型 / 类型</th>
                <th class="py-2.5 px-3 font-medium text-right">积分变动</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-800/70">
              <tr v-if="!ledger?.records?.length">
                <td colspan="3" class="py-8 text-center text-slate-400">暂无账单流水</td>
              </tr>
              <tr v-for="(r, idx) in ledger?.records || []" :key="idx">
                <td class="py-2.5 px-3 text-[11px] text-slate-500 tabular-nums">{{ r.createTime || r.dailyCycleDate || r.createdAt || '—' }}</td>
                <td class="py-2.5 px-3 font-mono">{{ r.modelName || r.recordType || r.remark || r.description || JSON.stringify(r).slice(0, 60) }}</td>
                <td class="py-2.5 px-3 text-right font-mono font-semibold tabular-nums">{{ r.pointsActual ?? r.points ?? r.amount ?? '—' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Edit Account Modal -->
    <div v-if="editAcc" class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4" @click.self="editAcc = null">
      <div class="card w-full max-w-md p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold">编辑账号 · {{ editAcc.name }}</h3>
          <button type="button" @click="editAcc = null" class="p-1 text-slate-400 cursor-pointer"><X class="w-5 h-5" /></button>
        </div>
        <div class="space-y-3 text-xs">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-500 mb-1">分组名称</label>
              <input v-model="editForm.group_name" placeholder="default / vip" class="input-base w-full h-10 px-3" />
            </div>
            <div>
              <label class="block text-slate-500 mb-1">调度优先级（越大越先）</label>
              <input v-model.number="editForm.priority" type="number" class="input-base w-full h-10 px-3" />
            </div>
          </div>
          <div>
            <label class="block text-slate-500 mb-1">该账号独立出口代理（留空走全局）</label>
            <input v-model="editForm.proxy_url" placeholder="http://user:pass@ip:port" class="input-base w-full h-10 px-3 font-mono" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1">更新登录密码（不改留空）</label>
            <input v-model="editForm.password" type="password" placeholder="补全后可自动续期" class="input-base w-full h-10 px-3" />
          </div>
          <div>
            <label class="block text-slate-500 mb-1">替换 Session（不改留空）</label>
            <input v-model="editForm.session" placeholder="粘贴新 32 位 session" class="input-base w-full h-10 px-3 font-mono" />
          </div>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" @click="editAcc = null" class="px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium cursor-pointer">取消</button>
          <button type="button" @click="submitEdit" class="px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-700 text-white text-xs font-medium cursor-pointer">保存修改</button>
        </div>
      </div>
    </div>

    <!-- Batch Import JSON Modal -->
    <div v-if="showImport" class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showImport = false">
      <div class="card w-full max-w-xl p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-base font-semibold">批量导入 Loomy JSON 账号</h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">多选拖拽 <code class="font-mono">account-*.json</code> 文件或粘贴 JSON，入库全程 AES-256-GCM 加密</p>
          </div>
          <button type="button" @click="showImport = false" class="p-1 text-slate-400 hover:text-slate-600 cursor-pointer"><X class="w-5 h-5" /></button>
        </div>

        <label
          @dragover.prevent="dragging = true"
          @dragleave.prevent="dragging = false"
          @drop.prevent="onDropFiles"
          :class="dragging ? 'border-blue-500 bg-blue-50/70 dark:bg-blue-500/10' : 'border-slate-300 dark:border-slate-700'"
          class="flex flex-col items-center justify-center rounded-xl border-2 border-dashed p-5 text-center cursor-pointer transition"
        >
          <Upload class="w-6 h-6 text-blue-500 mb-1.5" />
          <div class="text-xs font-medium">点击选择或拖拽多个 .json 文件到此处</div>
          <div class="text-[11px] text-slate-400 mt-1">已载入 <b class="text-blue-600 dark:text-blue-400">{{ importFiles.length }}</b> 个文件</div>
          <input type="file" accept=".json,.txt" multiple class="hidden" @change="onSelectFiles" />
        </label>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
          <div>
            <label class="block text-slate-500 mb-1">导入目标分组</label>
            <input v-model="importGroup" placeholder="default" class="input-base w-full h-9 px-3" />
          </div>
          <div class="flex flex-col justify-end gap-1.5 pb-1">
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="importOverwrite" class="rounded accent-blue-600" />
              <span>覆盖同手机号/同 UID 账号</span>
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="importCheckQuota" class="rounded accent-blue-600" />
              <span>导入后立即刷新积分</span>
            </label>
          </div>
        </div>

        <div>
          <label class="block text-xs text-slate-500 mb-1">或粘贴 JSON（单对象 / 数组 / 每行一个 JSON）</label>
          <textarea v-model="importText" rows="3" placeholder='{"phone":"162...","userid":"...","session":"..."}' class="input-base w-full p-2.5 text-xs font-mono" />
        </div>

        <div class="flex justify-end gap-2">
          <button type="button" @click="showImport = false" class="px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium cursor-pointer">取消</button>
          <button type="button" @click="submitImport" :disabled="importing" class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-700 text-white text-xs font-medium disabled:opacity-50 cursor-pointer">
            <Loader2 v-if="importing" class="w-3.5 h-3.5 animate-spin" />
            {{ importing ? '加密导入中...' : '开始导入' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Add Single Account Modal -->
    <div v-if="showAdd" class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showAdd = false">
      <div class="card w-full max-w-md p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold">添加 Loomy 账号</h3>
          <button type="button" @click="showAdd = false" class="p-1 text-slate-400 cursor-pointer"><X class="w-5 h-5" /></button>
        </div>

        <div class="grid grid-cols-3 gap-1 p-1 rounded-xl bg-slate-100 dark:bg-slate-800 text-xs">
          <button type="button" @click="addMode = 'password'" :class="addMode === 'password' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-400 shadow-xs' : 'text-slate-500'" class="py-1.5 rounded-lg font-medium cursor-pointer">密码登录</button>
          <button type="button" @click="addMode = 'sms'" :class="addMode === 'sms' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-400 shadow-xs' : 'text-slate-500'" class="py-1.5 rounded-lg font-medium cursor-pointer">短信登录</button>
          <button type="button" @click="addMode = 'session'" :class="addMode === 'session' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-400 shadow-xs' : 'text-slate-500'" class="py-1.5 rounded-lg font-medium cursor-pointer">手填 Session</button>
        </div>

        <div class="space-y-3 text-xs">
          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="block text-slate-500 mb-1">备注名（选填）</label>
              <input v-model="addForm.name" placeholder="默认按手机号" class="input-base w-full h-9 px-3" />
            </div>
            <div>
              <label class="block text-slate-500 mb-1">分组</label>
              <input v-model="addForm.group_name" placeholder="default" class="input-base w-full h-9 px-3" />
            </div>
          </div>

          <template v-if="addMode === 'password'">
            <div>
              <label class="block text-slate-500 mb-1">手机号</label>
              <input v-model="addForm.phone" placeholder="13800000000" class="input-base w-full h-9 px-3" />
            </div>
            <div>
              <label class="block text-slate-500 mb-1">密码（支持自动续期）</label>
              <input v-model="addForm.password" type="password" class="input-base w-full h-9 px-3" />
            </div>
          </template>
          <template v-else-if="addMode === 'sms'">
            <div>
              <label class="block text-slate-500 mb-1">手机号</label>
              <div class="flex gap-2">
                <input v-model="addForm.phone" placeholder="13800000000" class="input-base flex-1 h-9 px-3" />
                <button type="button" @click="sendSMS" :disabled="sendingSMS" class="px-3 rounded-xl bg-slate-100 dark:bg-slate-800 font-medium cursor-pointer">{{ sendingSMS ? '发送中' : '发验证码' }}</button>
              </div>
            </div>
            <div>
              <label class="block text-slate-500 mb-1">短信验证码</label>
              <input v-model="addForm.smsCode" class="input-base w-full h-9 px-3" />
            </div>
          </template>
          <template v-else>
            <div>
              <label class="block text-slate-500 mb-1">Session（32 位凭证）</label>
              <input v-model="addForm.session" class="input-base w-full h-9 px-3 font-mono" />
            </div>
            <div class="grid grid-cols-2 gap-2">
              <input v-model="addForm.phone" placeholder="手机号（选填）" class="input-base w-full h-9 px-3" />
              <input v-model="addForm.userid" placeholder="UserID（选填）" class="input-base w-full h-9 px-3" />
            </div>
          </template>

          <div>
            <label class="block text-slate-500 mb-1">独立出口代理（选填）</label>
            <input v-model="addForm.proxy_url" placeholder="留空走全局直连/代理" class="input-base w-full h-9 px-3 font-mono" />
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <button type="button" @click="showAdd = false" class="px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium cursor-pointer">取消</button>
          <button type="button" @click="submitAdd" :disabled="adding" class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-700 text-white text-xs font-medium disabled:opacity-50 cursor-pointer">
            <Loader2 v-if="adding" class="w-3.5 h-3.5 animate-spin" />
            确认添加
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  Search, RefreshCw, Upload, Plus, Users, Coins, RotateCw, Fingerprint, Zap, Power, Trash2, X, Loader2, Pencil, ReceiptText,
} from 'lucide-vue-next'
import AnimatedNumber from '@/components/AnimatedNumber.vue'
import { apiFetch, formatNumber } from '@/lib/api'
import { pushToast } from '@/lib/toast'

const accounts = ref<any[]>([])
const summary = ref<any>({
  total_accounts: 0, usable_accounts: 0, cooldown_accounts: 0, circuit_broken_accounts: 0,
  total_points: 0, total_balance: 0, total_daily_balance: 0, total_points_used: 0, total_requests: 0, groups: ['default'],
})
const loading = ref(false)
const refreshingAll = ref(false)
const searchQ = ref('')
const groupFilter = ref('')
const statusFilter = ref('')
const selectedIds = ref<number[]>([])

// Records modal
const recordsAcc = ref<any>(null)
const ledger = ref<any>(null)
const loadingLedger = ref(false)

// Edit modal
const editAcc = ref<any>(null)
const editForm = reactive({ group_name: 'default', priority: 0, proxy_url: '', password: '', session: '' })

// Import modal
const showImport = ref(false)
const dragging = ref(false)
const importFiles = ref<string[]>([])
const importText = ref('')
const importGroup = ref('default')
const importOverwrite = ref(true)
const importCheckQuota = ref(true)
const importing = ref(false)

// Add modal
const showAdd = ref(false)
const addMode = ref<'password' | 'sms' | 'session'>('password')
const adding = ref(false)
const sendingSMS = ref(false)
const smsMsgId = ref('')
const smsIdentity = ref<any>(null)
const addForm = reactive({ name: '', group_name: 'default', phone: '', password: '', session: '', userid: '', proxy_url: '', smsCode: '' })

const filteredAccounts = computed(() => {
  const q = searchQ.value.trim().toLowerCase()
  return accounts.value.filter((a) => {
    if (groupFilter.value && a.group_name !== groupFilter.value) return false
    if (statusFilter.value === 'usable' && (!a.enabled || a.circuit_broken || a.in_cooldown || !a.session_valid || a.available === 0)) return false
    if (statusFilter.value === 'cooldown' && !a.in_cooldown) return false
    if (statusFilter.value === 'circuit' && !a.circuit_broken) return false
    if (statusFilter.value === 'invalid' && a.session_valid) return false
    if (statusFilter.value === 'zero' && a.available !== 0) return false
    if (statusFilter.value === 'disabled' && a.enabled) return false
    if (q) {
      const hay = `${a.name} ${a.phone} ${a.userid} ${a.nickname} ${a.group_name}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

const allVisibleSelected = computed(() =>
  filteredAccounts.value.length > 0 && filteredAccounts.value.every((a) => selectedIds.value.includes(a.id)),
)

function toggleSelectAll() {
  if (allVisibleSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = filteredAccounts.value.map((a) => a.id)
  }
}

async function load() {
  loading.value = true
  try {
    const res = await apiFetch('/accounts')
    accounts.value = res.accounts || []
    if (res.summary) summary.value = res.summary
    selectedIds.value = selectedIds.value.filter((id) => accounts.value.some((a) => a.id === id))
  } catch (err: any) {
    pushToast(err?.message || '加载号池失败', 'error')
  } finally {
    loading.value = false
  }
}

async function refreshAll() {
  refreshingAll.value = true
  try {
    const res = await apiFetch('/accounts/refresh-all', { method: 'POST' })
    accounts.value = res.accounts || []
    if (res.summary) summary.value = res.summary
    pushToast(`已刷新 ${res.refreshed} 个账号积分` + (res.failed ? `（${res.failed} 个失败）` : ''), 'success')
  } catch (err: any) {
    pushToast(err?.message || '刷新失败', 'error')
  } finally {
    refreshingAll.value = false
  }
}

async function runBatch(action: string) {
  if (action === 'delete' && !window.confirm(`确定永久删除选中的 ${selectedIds.value.length} 个账号？`)) return
  try {
    const res = await apiFetch('/accounts/batch', {
      method: 'POST',
      body: JSON.stringify({ ids: selectedIds.value, action }),
    })
    pushToast(`批量操作完成，共处理 ${res.affected} 个账号`, 'success')
    selectedIds.value = []
    await load()
  } catch (err: any) {
    pushToast(err?.message || '批量操作失败', 'error')
  }
}

async function runBatchGroup() {
  const g = window.prompt('请输入目标分组名称（例如 vip / default）：', 'default')
  if (!g || !g.trim()) return
  try {
    const res = await apiFetch('/accounts/batch', {
      method: 'POST',
      body: JSON.stringify({ ids: selectedIds.value, action: 'set_group', group_name: g.trim() }),
    })
    pushToast(`已将 ${res.affected} 个账号移至分组 ${g.trim()}`, 'success')
    selectedIds.value = []
    await load()
  } catch (err: any) {
    pushToast(err?.message || '改分组失败', 'error')
  }
}

async function openRecords(acc: any) {
  recordsAcc.value = acc
  ledger.value = null
  loadingLedger.value = true
  try {
    const res = await apiFetch(`/accounts/${acc.id}/records?limit=30`)
    ledger.value = res.ledger
    await load()
  } catch (err: any) {
    pushToast(err?.message || '查询官方账单失败', 'error')
  } finally {
    loadingLedger.value = false
  }
}

function openEditModal(acc: any) {
  editAcc.value = acc
  editForm.group_name = acc.group_name || 'default'
  editForm.priority = acc.priority || 0
  editForm.proxy_url = acc.proxy_url || ''
  editForm.password = ''
  editForm.session = ''
}

async function submitEdit() {
  if (!editAcc.value) return
  const payload: any = {
    group_name: editForm.group_name.trim() || 'default',
    priority: Number(editForm.priority) || 0,
    proxy_url: editForm.proxy_url.trim(),
  }
  if (editForm.password) payload.password = editForm.password
  if (editForm.session.trim()) payload.session = editForm.session.trim()
  try {
    await apiFetch(`/accounts/${editAcc.value.id}`, { method: 'PATCH', body: JSON.stringify(payload) })
    pushToast('账号配置已更新', 'success')
    editAcc.value = null
    await load()
  } catch (err: any) {
    pushToast(err?.message || '更新失败', 'error')
  }
}

function openImportModal() {
  importFiles.value = []
  importText.value = ''
  showImport.value = true
}
async function readFiles(fileList: FileList | null) {
  if (!fileList) return
  const next = [...importFiles.value]
  for (const f of Array.from(fileList)) {
    const t = await f.text()
    if (t.trim()) next.push(t.trim())
  }
  importFiles.value = next
}
async function onSelectFiles(e: Event) {
  const inp = e.target as HTMLInputElement
  await readFiles(inp.files)
  inp.value = ''
}
async function onDropFiles(e: DragEvent) {
  dragging.value = false
  await readFiles(e.dataTransfer?.files || null)
}
async function submitImport() {
  const items: any[] = []
  const parseChunk = (raw: string) => {
    const trimmed = raw.trim()
    if (!trimmed) return
    try { items.push(JSON.parse(trimmed)); return } catch {}
    for (const line of trimmed.split(/\r?\n/)) {
      if (line.trim()) items.push(JSON.parse(line.trim()))
    }
  }
  try {
    for (const f of importFiles.value) parseChunk(f)
    if (importText.value.trim()) parseChunk(importText.value)
  } catch (err: any) {
    pushToast('JSON 解析失败: ' + (err?.message || ''), 'error')
    return
  }
  if (!items.length) { pushToast('请先选择文件或粘贴 JSON', 'error'); return }
  importing.value = true
  try {
    const res = await apiFetch('/accounts/import', {
      method: 'POST',
      body: JSON.stringify({
        items, group_name: importGroup.value.trim() || 'default',
        overwrite: importOverwrite.value, check_quota: importCheckQuota.value,
      }),
    })
    const r = res.result || {}
    pushToast(`导入完成：新增 ${r.added || 0}、更新 ${r.updated || 0}、跳过 ${r.skipped || 0}`, 'success')
    showImport.value = false
    await load()
  } catch (err: any) {
    pushToast(err?.message || '导入失败', 'error')
  } finally {
    importing.value = false
  }
}

function openAddModal() {
  Object.assign(addForm, { name: '', group_name: 'default', phone: '', password: '', session: '', userid: '', proxy_url: '', smsCode: '' })
  smsMsgId.value = ''
  smsIdentity.value = null
  showAdd.value = true
}
async function sendSMS() {
  if (!addForm.phone.trim()) { pushToast('请填写手机号', 'error'); return }
  sendingSMS.value = true
  try {
    const res = await apiFetch('/accounts/sms/send', { method: 'POST', body: JSON.stringify({ phone: addForm.phone.trim() }) })
    smsMsgId.value = res.msgid || ''
    smsIdentity.value = res.identity || null
    pushToast('验证码已发送', 'success')
  } catch (err: any) { pushToast(err?.message || '发送失败', 'error') } finally { sendingSMS.value = false }
}
async function submitAdd() {
  adding.value = true
  try {
    if (addMode.value === 'sms') {
      await apiFetch('/accounts/sms/verify', {
        method: 'POST',
        body: JSON.stringify({ name: addForm.name.trim(), group_name: addForm.group_name.trim(), phone: addForm.phone.trim(), code: addForm.smsCode.trim(), msgid: smsMsgId.value, identity: smsIdentity.value }),
      })
    } else if (addMode.value === 'password') {
      await apiFetch('/accounts', {
        method: 'POST',
        body: JSON.stringify({ name: addForm.name.trim(), group_name: addForm.group_name.trim(), phone: addForm.phone.trim(), password: addForm.password, proxy_url: addForm.proxy_url.trim(), login_now: true, check_quota: true }),
      })
    } else {
      await apiFetch('/accounts', {
        method: 'POST',
        body: JSON.stringify({ name: addForm.name.trim(), group_name: addForm.group_name.trim(), phone: addForm.phone.trim(), userid: addForm.userid.trim(), session: addForm.session.trim(), proxy_url: addForm.proxy_url.trim(), check_quota: true }),
      })
    }
    pushToast('账号已加密入库', 'success')
    showAdd.value = false
    await load()
  } catch (err: any) { pushToast(err?.message || '添加失败', 'error') } finally { adding.value = false }
}

async function doAction(acc: any, action: 'quota' | 'renew' | 'rebind') {
  try {
    await apiFetch(`/accounts/${acc.id}/${action}`, { method: 'POST' })
    pushToast(`${acc.name}: ${{ quota: '积分已刷新', renew: 'Session 已续期', rebind: '设备指纹已更新' }[action]}`, 'success')
    await load()
  } catch (err: any) { pushToast(err?.message || '操作失败', 'error') }
}
async function recoverOne(acc: any) {
  try {
    await apiFetch(`/accounts/${acc.id}`, { method: 'PATCH', body: JSON.stringify({ clear_cooldown: true, reset_circuit: true }) })
    pushToast(`${acc.name} 已解除冷却并恢复调度`, 'success')
    await load()
  } catch (err: any) { pushToast(err?.message || '操作失败', 'error') }
}
async function toggleEnable(acc: any) {
  try {
    await apiFetch(`/accounts/${acc.id}`, { method: 'PATCH', body: JSON.stringify({ enabled: !acc.enabled }) })
    await load()
  } catch (err: any) { pushToast(err?.message || '操作失败', 'error') }
}
async function removeAccount(acc: any) {
  if (!window.confirm(`确定删除账号 "${acc.name}" 吗？`)) return
  try {
    await apiFetch(`/accounts/${acc.id}`, { method: 'DELETE' })
    pushToast(`已删除 ${acc.name}`, 'success')
    await load()
  } catch (err: any) { pushToast(err?.message || '删除失败', 'error') }
}

defineExpose({ load })
onMounted(load)
</script>

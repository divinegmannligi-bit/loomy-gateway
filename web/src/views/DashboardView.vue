<template>
  <div class="space-y-5">
    <!-- Live Command Center Hero Banner -->
    <div class="card overflow-hidden p-5 sm:p-6 animate-rise">
      <div class="grid grid-cols-1 xl:grid-cols-12 gap-5 items-center">
        <div class="xl:col-span-7 space-y-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-blue-500/12 border border-blue-500/25 text-blue-600 dark:text-blue-300 text-[11px] font-semibold">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 pulse-dot-green" />
              多协议智能路由引擎已就绪
            </span>
            <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-100/80 dark:bg-slate-800/80 text-slate-500 dark:text-slate-400 text-[10.5px] font-mono">
              策略: {{ strategyLabel(data?.pool?.strategy) }}
            </span>
          </div>

          <div>
            <h1 class="text-lg sm:text-xl font-bold tracking-tight flex flex-wrap items-center gap-2">
              <span class="text-gradient-flow">Loomy 实时算力调度中枢</span>
              <!-- Scrolling Live ECG Heartbeat Wave -->
              <span class="inline-flex items-center overflow-hidden w-20 h-5 rounded-md bg-emerald-500/8 border border-emerald-500/20 px-1">
                <svg class="w-36 h-4 shrink-0 ecg-track" viewBox="0 0 160 20" fill="none">
                  <path
                    d="M0 10 H24 L29 10 L33 3 L38 17 L43 7 L47 10 H80 H104 L109 10 L113 3 L118 17 L123 7 L127 10 H160"
                    stroke="#10b981"
                    stroke-width="1.7"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  />
                </svg>
              </span>
            </h1>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
              单二进制 Go 并发网关 · 统一代理 OpenAI Chat / Responses / Anthropic，自动注入模型提示词与号池容灾切换
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2 pt-0.5">
            <button
              type="button"
              @click="$emit('navigate', 'prompts')"
              class="btn-primary inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-medium cursor-pointer"
            >
              <Sparkles class="w-3.5 h-3.5" />
              配置模型提示词 ({{ data?.prompts_count ?? 0 }})
            </button>
            <button
              type="button"
              @click="$emit('navigate', 'playground')"
              class="btn-ripple inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl border border-slate-200/90 dark:border-slate-700 bg-white/70 dark:bg-slate-800/60 hover:border-blue-500/45 text-xs font-medium cursor-pointer"
            >
              <MessageSquareCode class="w-3.5 h-3.5 text-blue-500" />
              在线对话测试
            </button>
            <button
              type="button"
              @click="$emit('navigate', 'accounts')"
              class="btn-ripple inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl border border-slate-200/90 dark:border-slate-700 bg-white/70 dark:bg-slate-800/60 hover:border-emerald-500/45 text-xs font-medium cursor-pointer"
            >
              <Server class="w-3.5 h-3.5 text-emerald-500" />
              管理号池 ({{ data?.pool?.usable_accounts ?? 0 }}/{{ data?.pool?.total_accounts ?? 0 }})
            </button>
          </div>
        </div>

        <!-- Animated Real-Time Gateway Pipeline Topology -->
        <div class="xl:col-span-5">
          <div class="rounded-2xl border border-slate-200/70 dark:border-slate-700/60 bg-slate-50/75 dark:bg-slate-900/55 p-3.5">
            <div class="flex items-center justify-between text-[10.5px] text-slate-400 mb-2 font-mono">
              <span>LIVE PIPELINE TOPOLOGY</span>
              <span class="text-emerald-600 dark:text-emerald-400">● STREAMING</span>
            </div>
            <svg viewBox="0 0 380 86" class="w-full h-[78px] overflow-visible">
              <defs>
                <linearGradient id="pipeGrad1" x1="0%" y1="0%" x2="100%" y2="0%">
                  <stop offset="0%" stop-color="#3b82f6" />
                  <stop offset="100%" stop-color="#6366f1" />
                </linearGradient>
                <linearGradient id="pipeGrad2" x1="0%" y1="0%" x2="100%" y2="0%">
                  <stop offset="0%" stop-color="#6366f1" />
                  <stop offset="100%" stop-color="#10b981" />
                </linearGradient>
                <filter id="glowNode" x="-40%" y="-40%" width="180%" height="180%">
                  <feGaussianBlur stdDeviation="2.6" result="blur" />
                  <feMerge>
                    <feMergeNode in="blur" />
                    <feMergeNode in="SourceGraphic" />
                  </feMerge>
                </filter>
              </defs>

              <!-- Connecting dashed animated paths -->
              <path id="p1" d="M 86 43 C 115 43, 122 43, 148 43" stroke="url(#pipeGrad1)" stroke-width="2" fill="none" class="svg-flow-dash" opacity="0.85" />
              <path id="p2" d="M 232 43 C 258 43, 266 43, 294 43" stroke="url(#pipeGrad2)" stroke-width="2" fill="none" class="svg-flow-dash" opacity="0.85" />

              <!-- Traveling light packets -->
              <circle r="3.2" fill="#38bdf8" filter="url(#glowNode)">
                <animateMotion dur="1.7s" repeatCount="indefinite" path="M 86 43 L 148 43" />
              </circle>
              <circle r="2.4" fill="#818cf8" filter="url(#glowNode)">
                <animateMotion dur="1.7s" begin="0.85s" repeatCount="indefinite" path="M 86 43 L 148 43" />
              </circle>
              <circle r="3.2" fill="#34d399" filter="url(#glowNode)">
                <animateMotion dur="1.7s" begin="0.35s" repeatCount="indefinite" path="M 232 43 L 294 43" />
              </circle>
              <circle r="2.4" fill="#22d3ee" filter="url(#glowNode)">
                <animateMotion dur="1.7s" begin="1.2s" repeatCount="indefinite" path="M 232 43 L 294 43" />
              </circle>

              <!-- Node 1: Clients -->
              <g transform="translate(8, 16)">
                <rect width="78" height="54" rx="12" class="fill-white/95 dark:fill-slate-800/95 stroke-blue-500/45" stroke-width="1.2" />
                <text x="39" y="25" text-anchor="middle" class="fill-blue-600 dark:fill-blue-400 text-[10px] font-bold">API 入口</text>
                <text x="39" y="41" text-anchor="middle" class="fill-slate-400 text-[8.5px] font-mono">OAI / Claude</text>
              </g>

              <!-- Node 2: Prompt & Alias Router -->
              <g transform="translate(148, 13)">
                <rect width="84" height="60" rx="14" class="fill-indigo-50/95 dark:fill-indigo-950/85 stroke-indigo-500/60" stroke-width="1.4" />
                <text x="42" y="27" text-anchor="middle" class="fill-indigo-600 dark:fill-indigo-300 text-[10px] font-bold">路由 & 提示词</text>
                <text x="42" y="44" text-anchor="middle" class="fill-slate-500 dark:fill-slate-400 text-[8.5px] font-mono">
                  映射{{ data?.mappings_count ?? 0 }} · 词{{ data?.prompts_count ?? 0 }}
                </text>
              </g>

              <!-- Node 3: Loomy Pool -->
              <g transform="translate(294, 16)">
                <rect width="78" height="54" rx="12" class="fill-emerald-50/95 dark:fill-emerald-950/85 stroke-emerald-500/55" stroke-width="1.2" />
                <text x="39" y="25" text-anchor="middle" class="fill-emerald-600 dark:fill-emerald-400 text-[10px] font-bold">Loomy 号池</text>
                <text x="39" y="41" text-anchor="middle" class="fill-slate-500 dark:fill-slate-400 text-[8.5px] font-mono">
                  {{ data?.pool?.usable_accounts ?? 0 }} 就绪节点
                </text>
              </g>
            </svg>
          </div>
        </div>
      </div>
    </div>

    <!-- Top 4 Animated 3D KPI Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
      <div class="card card-hover tilt-3d p-5 animate-rise delay-1" data-tilt-max="3.2">
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-slate-500 dark:text-slate-400">号池可用总积分</span>
          <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-blue-500/20 to-indigo-500/15 border border-blue-500/20 text-blue-600 dark:text-blue-400 flex items-center justify-center">
            <Coins class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-2.5 text-2xl font-bold tracking-tight tabular-nums">
          <AnimatedNumber :value="data?.pool?.total_points ?? 0" />
        </div>
        <div class="mt-2 text-[11px] text-slate-500 dark:text-slate-400 flex items-center justify-between tabular-nums">
          <span>常驻 {{ formatNumber(data?.pool?.total_balance ?? 0) }}</span>
          <span class="text-emerald-600 dark:text-emerald-400 font-medium">每日赠 {{ formatNumber(data?.pool?.total_daily_balance ?? 0) }}</span>
        </div>
      </div>

      <div class="card card-hover tilt-3d p-5 animate-rise delay-2" data-tilt-max="3.2">
        <div class="flex items-center justify-between gap-2">
          <div>
            <span class="text-xs font-medium text-slate-500 dark:text-slate-400">号池健康状态</span>
            <div class="mt-2.5 text-2xl font-bold tracking-tight tabular-nums flex items-baseline gap-1.5">
              <span class="text-emerald-600 dark:text-emerald-400"><AnimatedNumber :value="data?.pool?.usable_accounts ?? 0" /></span>
              <span class="text-sm font-normal text-slate-400">/ {{ data?.pool?.total_accounts ?? 0 }}</span>
            </div>
          </div>

          <!-- Animated SVG Circular Health Gauge -->
          <div class="relative w-12 h-12 shrink-0 flex items-center justify-center">
            <svg class="w-12 h-12 -rotate-90" viewBox="0 0 44 44">
              <circle cx="22" cy="22" r="18" fill="none" stroke-width="3.5" class="stroke-slate-200/80 dark:stroke-slate-800" />
              <circle
                cx="22"
                cy="22"
                r="18"
                fill="none"
                stroke-width="3.5"
                stroke-linecap="round"
                class="stroke-emerald-500 transition-all duration-700 ease-out"
                :stroke-dasharray="113.1"
                :stroke-dashoffset="113.1 * (1 - healthRatio)"
              />
            </svg>
            <span class="absolute text-[10px] font-bold tabular-nums text-emerald-600 dark:text-emerald-400">
              {{ Math.round(healthRatio * 100) }}%
            </span>
          </div>
        </div>
        <div class="mt-2 text-[11px] text-slate-500 dark:text-slate-400 flex items-center justify-between tabular-nums">
          <span>冷却 {{ data?.pool?.cooldown_accounts ?? 0 }} · 熔断 {{ data?.pool?.circuit_broken_accounts ?? 0 }}</span>
          <span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 pulse-dot-green" />健康
          </span>
        </div>
      </div>

      <div class="card card-hover tilt-3d p-5 animate-rise delay-3" data-tilt-max="3.2">
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-slate-500 dark:text-slate-400">今日调用 & 性能</span>
          <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-indigo-500/20 to-violet-500/15 border border-indigo-500/20 text-indigo-600 dark:text-indigo-400 flex items-center justify-center">
            <Activity class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-2.5 text-2xl font-bold tracking-tight tabular-nums">
          <AnimatedNumber :value="data?.stats?.today_requests ?? 0" />
          <span class="text-xs font-semibold text-emerald-600 dark:text-emerald-400 ml-1.5">{{ successRate }}</span>
        </div>
        <div class="mt-2 text-[11px] text-slate-500 dark:text-slate-400 flex items-center justify-between tabular-nums">
          <span>首字 TTFT {{ data?.stats?.avg_ttft_ms ?? 0 }} ms</span>
          <span>均耗 {{ data?.stats?.avg_latency_ms ?? 0 }} ms</span>
        </div>
      </div>

      <div class="card card-hover tilt-3d p-5 animate-rise delay-4" data-tilt-max="3.2">
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-slate-500 dark:text-slate-400">今日消耗 & 规则</span>
          <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-amber-500/20 to-orange-500/15 border border-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center">
            <Flame class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-2.5 text-2xl font-bold tracking-tight tabular-nums">
          <AnimatedNumber :value="data?.stats?.today_points ?? 0" />
          <span class="text-xs font-normal text-slate-400 ml-1">pts</span>
        </div>
        <div class="mt-2 text-[11px] text-slate-500 dark:text-slate-400 flex items-center justify-between tabular-nums">
          <span>Keys {{ data?.keys?.active ?? 0 }}/{{ data?.keys?.total ?? 0 }}</span>
          <span>映射 {{ data?.mappings_count ?? 0 }} · 提示词 {{ data?.prompts_count ?? 0 }}</span>
        </div>
      </div>
    </div>

    <!-- 7-day luminous trend chart + Top Models / Keys -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
      <div class="card card-hover p-5 lg:col-span-2 animate-rise delay-3">
        <div class="flex items-center justify-between mb-5">
          <div>
            <h3 class="text-sm font-semibold">近 7 天调用趋势</h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">悬停柱状图查看每日请求、积分与 Token 明细</p>
          </div>
          <div class="flex items-center gap-3 text-[11px] text-slate-500 dark:text-slate-400">
            <span class="inline-flex items-center gap-1.5"><span class="w-2.5 h-2.5 rounded-sm bg-gradient-to-t from-blue-600 to-cyan-400"></span>成功</span>
            <span class="inline-flex items-center gap-1.5"><span class="w-2.5 h-2.5 rounded-sm bg-rose-400"></span>失败</span>
          </div>
        </div>

        <div class="relative h-48">
          <!-- Subtle SVG glow trend line overlay -->
          <svg
            v-if="trend.length > 1"
            class="pointer-events-none absolute left-0 right-0 top-6 h-28 w-full overflow-visible"
            viewBox="0 0 700 112"
            preserveAspectRatio="none"
          >
            <defs>
              <linearGradient id="trendAreaGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="#3b82f6" stop-opacity="0.22" />
                <stop offset="100%" stop-color="#3b82f6" stop-opacity="0" />
              </linearGradient>
              <linearGradient id="trendLineGrad" x1="0" y1="0" x2="1" y2="0">
                <stop offset="0%" stop-color="#3b82f6" />
                <stop offset="50%" stop-color="#6366f1" />
                <stop offset="100%" stop-color="#06b6d4" />
              </linearGradient>
            </defs>
            <path :d="trendAreaPath" fill="url(#trendAreaGrad)" />
            <path :d="trendLinePath" fill="none" stroke="url(#trendLineGrad)" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" opacity="0.7" />
          </svg>

          <div class="relative z-10 h-full flex items-end justify-between gap-2 sm:gap-4 px-1">
            <div
              v-for="(item, idx) in trend"
              :key="item.date"
              class="relative flex-1 flex flex-col items-center gap-1.5 group"
            >
              <!-- Glass hover tooltip -->
              <div class="pointer-events-none opacity-0 group-hover:opacity-100 group-hover:-translate-y-1.5 transition-all duration-250 absolute -top-14 left-1/2 -translate-x-1/2 z-20 whitespace-nowrap rounded-xl bg-slate-900/95 dark:bg-slate-800/95 border border-blue-500/30 text-white px-3 py-1.5 text-[10.5px] shadow-2xl backdrop-blur-md">
                <div class="font-semibold text-blue-300">{{ item.date }}</div>
                <div class="tabular-nums opacity-90">{{ item.requests }} 次 · {{ item.points }} pts</div>
              </div>

              <div class="text-[11px] font-medium tabular-nums text-slate-500 dark:text-slate-400 group-hover:text-blue-600 dark:group-hover:text-blue-400 group-hover:scale-110 transition">
                {{ item.requests }}
              </div>
              <div class="w-full max-w-[44px] h-28 rounded-xl bg-slate-100/75 dark:bg-slate-800/60 border border-slate-200/50 dark:border-slate-700/40 flex flex-col justify-end overflow-hidden p-0.5 group-hover:ring-2 group-hover:ring-blue-500/45 group-hover:scale-x-105 transition">
                <div
                  v-if="item.errors > 0"
                  class="bar-animate w-full bg-rose-400/90 rounded-t-md"
                  :style="{ height: barPct(item.errors), animationDelay: `${idx * 65}ms` }"
                />
                <div
                  class="bar-animate w-full bg-gradient-to-t from-blue-600 via-indigo-500 to-cyan-400 rounded-md shadow-[0_0_14px_rgba(59,130,246,0.45)]"
                  :style="{ height: barPct(Math.max(0, item.requests - item.errors)), animationDelay: `${idx * 65}ms` }"
                />
              </div>
              <div class="text-[11px] text-slate-500 dark:text-slate-400 tabular-nums">
                {{ item.date.slice(5) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="card card-hover p-5 space-y-4 animate-rise delay-4">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold">近 7 天排行</h3>
          <div class="inline-flex rounded-xl bg-slate-100/90 dark:bg-slate-800/80 p-0.5 text-[11px]">
            <button type="button" @click="rankTab = 'models'" :class="rankTab === 'models' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-300 shadow-xs' : 'text-slate-500'" class="px-2.5 py-1 rounded-lg font-medium cursor-pointer transition">按模型</button>
            <button type="button" @click="rankTab = 'keys'" :class="rankTab === 'keys' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-300 shadow-xs' : 'text-slate-500'" class="px-2.5 py-1 rounded-lg font-medium cursor-pointer transition">按 Key</button>
          </div>
        </div>

        <Transition name="page-morph" mode="out-in">
          <div v-if="rankTab === 'models'" key="models">
            <div v-if="(data?.stats?.top_models_7d?.length || 0) === 0" class="h-36 flex flex-col items-center justify-center text-xs text-slate-400">
              <Cpu class="w-8 h-8 mb-2 opacity-40 animate-float" />
              暂无调用记录
            </div>
            <div v-else class="space-y-3">
              <div v-for="(m, idx) in data.stats.top_models_7d" :key="m.model" class="space-y-1">
                <div class="flex items-center justify-between text-xs">
                  <span class="font-mono font-medium truncate pr-2">{{ m.model }}</span>
                  <span class="tabular-nums text-slate-500 dark:text-slate-400 shrink-0">{{ m.requests }} 次 · {{ m.points }} pts</span>
                </div>
                <div class="h-2 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
                  <div class="progress-animate h-full rounded-full bg-gradient-to-r from-blue-600 via-indigo-500 to-cyan-400" :style="{ width: modelPct(m.requests), animationDelay: `${idx * 65}ms` }" />
                </div>
              </div>
            </div>
          </div>

          <div v-else key="keys">
            <div v-if="(data?.stats?.top_keys_7d?.length || 0) === 0" class="h-36 flex flex-col items-center justify-center text-xs text-slate-400">
              <KeyRound class="w-8 h-8 mb-2 opacity-40 animate-float" />
              暂无消费记录
            </div>
            <div v-else class="space-y-3">
              <div v-for="(k, idx) in data.stats.top_keys_7d" :key="k.key_name" class="space-y-1">
                <div class="flex items-center justify-between text-xs">
                  <span class="font-medium truncate pr-2">{{ k.key_name }}</span>
                  <span class="tabular-nums text-slate-500 dark:text-slate-400 shrink-0">{{ k.points }} pts · {{ k.requests }} 次</span>
                </div>
                <div class="h-2 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
                  <div class="progress-animate h-full rounded-full bg-gradient-to-r from-amber-500 via-orange-500 to-rose-400" :style="{ width: keyPct(k.requests), animationDelay: `${idx * 65}ms` }" />
                </div>
              </div>
            </div>
          </div>
        </Transition>
      </div>
    </div>

    <!-- Quick integration + Upstream models -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div class="card card-hover p-5 animate-rise delay-4">
        <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
          <div>
            <h3 class="text-sm font-semibold">三协议快速接入</h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">支持 OpenAI Chat、Codex Responses、Claude Code</p>
          </div>
          <div class="inline-flex rounded-xl bg-slate-100/90 dark:bg-slate-800/80 p-0.5 text-[11px]">
            <button type="button" @click="snippetTab = 'openai'" :class="snippetTab === 'openai' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-300 shadow-xs' : 'text-slate-500'" class="px-2.5 py-1 rounded-lg font-medium cursor-pointer transition">OpenAI</button>
            <button type="button" @click="snippetTab = 'responses'" :class="snippetTab === 'responses' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-300 shadow-xs' : 'text-slate-500'" class="px-2.5 py-1 rounded-lg font-medium cursor-pointer transition">Responses</button>
            <button type="button" @click="snippetTab = 'anthropic'" :class="snippetTab === 'anthropic' ? 'bg-white dark:bg-slate-700 text-blue-600 dark:text-blue-300 shadow-xs' : 'text-slate-500'" class="px-2.5 py-1 rounded-lg font-medium cursor-pointer transition">Claude Code</button>
          </div>
        </div>

        <div class="relative">
          <Transition name="page-morph" mode="out-in">
            <pre :key="snippetTab" class="rounded-xl bg-slate-900/95 dark:bg-black/70 border border-slate-800 text-slate-100 p-4 text-xs font-mono overflow-x-auto leading-relaxed">{{ activeSnippet }}</pre>
          </Transition>
          <button type="button" @click="copySnippet" class="btn-ripple absolute top-2.5 right-2.5 inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-blue-600 text-slate-200 hover:text-white text-[11px] cursor-pointer">
            <Copy class="w-3 h-3" />
            复制
          </button>
        </div>
      </div>

      <div class="card card-hover p-5 animate-rise delay-5">
        <div class="flex items-center justify-between mb-3">
          <div>
            <h3 class="text-sm font-semibold">可用模型目录</h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">含上游模型与已启用的映射别名（共 {{ data?.models?.length || 0 }} 个）</p>
          </div>
          <button type="button" @click="refreshModels" :disabled="refreshingModels" class="btn-ripple inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-medium hover:border-blue-500/40 cursor-pointer disabled:opacity-50">
            <RefreshCw class="w-3.5 h-3.5" :class="refreshingModels ? 'animate-spin text-blue-500' : ''" />
            同步模型
          </button>
        </div>

        <div class="max-h-56 overflow-y-auto divide-y divide-slate-100/80 dark:divide-slate-800/80 pr-1">
          <div v-for="m in data?.models || []" :key="m.id" class="py-2 flex items-center justify-between gap-2 text-xs hover:bg-blue-50/50 dark:hover:bg-blue-500/10 rounded-lg px-2 transition">
            <div class="min-w-0">
              <div class="flex items-center gap-1.5">
                <span class="font-mono font-medium truncate">{{ m.id }}</span>
                <span v-if="m.mapped_to" class="px-1.5 py-0.5 rounded bg-violet-50 dark:bg-violet-500/15 text-violet-600 dark:text-violet-300 text-[10px]">→ {{ m.mapped_to }}</span>
              </div>
              <div v-if="m.name && !m.mapped_to" class="text-[11px] text-slate-400 truncate">{{ m.name }}</div>
            </div>
            <button type="button" @click="copyModel(m.id)" class="btn-ripple shrink-0 px-2.5 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 hover:bg-blue-600 hover:text-white text-[11px] text-slate-600 dark:text-slate-300 cursor-pointer">复制</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Coins, Server, Activity, Flame, KeyRound, Cpu, Copy, RefreshCw, Sparkles, MessageSquareCode } from 'lucide-vue-next'
import AnimatedNumber from '@/components/AnimatedNumber.vue'
import { apiFetch, copyToClipboard, formatNumber } from '@/lib/api'
import { pushToast } from '@/lib/toast'

defineEmits<{ (e: 'navigate', tab: 'accounts' | 'prompts' | 'playground'): void }>()

const data = ref<any>(null)
const snippetTab = ref<'openai' | 'responses' | 'anthropic'>('openai')
const rankTab = ref<'models' | 'keys'>('models')
const refreshingModels = ref(false)
const origin = window.location.origin

const trend = computed(() => data.value?.stats?.trend_7d || [])
const maxTrend = computed(() => Math.max(1, ...trend.value.map((t: any) => t.requests || 0)))
const maxModelReq = computed(() => Math.max(1, ...(data.value?.stats?.top_models_7d || []).map((m: any) => m.requests || 0)))
const maxKeyReq = computed(() => Math.max(1, ...(data.value?.stats?.top_keys_7d || []).map((k: any) => k.requests || 0)))

const healthRatio = computed(() => {
  const total = data.value?.pool?.total_accounts ?? 0
  const usable = data.value?.pool?.usable_accounts ?? 0
  if (!total) return 0
  return Math.max(0, Math.min(1, usable / total))
})

const trendCoords = computed(() => {
  const list = trend.value
  if (!list.length) return []
  const step = 700 / list.length
  return list.map((item: any, i: number) => {
    const x = step * i + step / 2
    const ratio = (item.requests || 0) / maxTrend.value
    const y = 104 - ratio * 88
    return { x, y }
  })
})

const trendLinePath = computed(() => {
  const pts = trendCoords.value
  if (pts.length < 2) return ''
  let d = `M ${pts[0].x} ${pts[0].y}`
  for (let i = 1; i < pts.length; i++) {
    const prev = pts[i - 1]
    const curr = pts[i]
    const cx = (prev.x + curr.x) / 2
    d += ` C ${cx} ${prev.y}, ${cx} ${curr.y}, ${curr.x} ${curr.y}`
  }
  return d
})

const trendAreaPath = computed(() => {
  const pts = trendCoords.value
  if (pts.length < 2) return ''
  return `${trendLinePath.value} L ${pts[pts.length - 1].x} 112 L ${pts[0].x} 112 Z`
})

const successRate = computed(() => {
  const req = data.value?.stats?.today_requests || 0
  const err = data.value?.stats?.today_errors || 0
  if (!req) return '100%'
  return `${(((req - err) / req) * 100).toFixed(1)}%`
})

const activeSnippet = computed(() => {
  const model = data.value?.settings?.default_model || 'deepseek-v4-flash-0731'
  if (snippetTab.value === 'openai') {
    return `curl ${origin}/v1/chat/completions \\
  -H "Authorization: Bearer sk-lm-你的APIKey" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "${model}",
    "stream": true,
    "messages": [{"role": "user", "content": "你好"}]
  }'`
  }
  if (snippetTab.value === 'responses') {
    return `# OpenAI Responses API / Codex CLI
curl ${origin}/v1/responses \\
  -H "Authorization: Bearer sk-lm-你的APIKey" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "${model}",
    "input": "用一句话介绍 Go 语言"
  }'`
  }
  return `# Claude Code / Anthropic SDK（可配合「模型映射」与「模型提示词」）
export ANTHROPIC_BASE_URL="${origin}"
export ANTHROPIC_API_KEY="sk-lm-你的APIKey"
export ANTHROPIC_MODEL="${model}"`
})

function barPct(val: number): string {
  if (!val) return '0%'
  return `${Math.max(6, Math.round((val / maxTrend.value) * 100))}%`
}
function modelPct(val: number): string {
  return `${Math.max(8, Math.round((val / maxModelReq.value) * 100))}%`
}
function keyPct(val: number): string {
  return `${Math.max(8, Math.round((val / maxKeyReq.value) * 100))}%`
}
function strategyLabel(s?: string): string {
  if (s === 'round_robin') return '轮询'
  if (s === 'lru') return '最少近期'
  return '高积分优先'
}

async function load() {
  try {
    data.value = await apiFetch('/dashboard')
  } catch (err: any) {
    pushToast(err?.message || '加载仪表盘失败', 'error')
  }
}

async function refreshModels() {
  refreshingModels.value = true
  try {
    const res = await apiFetch('/models/refresh', { method: 'POST' })
    if (data.value) {
      data.value.models = res.models
      data.value.models_count = res.models?.length || 0
    }
    pushToast(`已同步上游 ${res.models?.length || 0} 个模型`, 'success')
  } catch (err: any) {
    pushToast(err?.message || '同步失败（请先确保号池有可用账号）', 'error')
  } finally {
    refreshingModels.value = false
  }
}

async function copySnippet() {
  if (await copyToClipboard(activeSnippet.value)) pushToast('接入代码已复制', 'success')
}
async function copyModel(id: string) {
  if (await copyToClipboard(id)) pushToast(`已复制模型 ID: ${id}`, 'success')
}

defineExpose({ load })
onMounted(load)
</script>

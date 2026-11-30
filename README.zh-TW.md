# Loomy Gateway · Go 安全重構多協議 AI 閘道

<p align="center">
  <a href="./README.md">简体中文</a> ·
  <a href="./README.en.md">English</a> ·
  <b>繁體中文</b> ·
  <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-單一執行檔零依賴-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Vue%203-動態互動控制台-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/SQLite-AES--256--GCM%20加密-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Encrypted" />
  <img src="https://img.shields.io/badge/協議-OpenAI%20%7C%20Responses%20%7C%20Anthropic-6366F1?style=flat-square" alt="Protocols" />
  <img src="https://img.shields.io/badge/授權協議-MIT-blue?style=flat-square" alt="MIT License" />
  <a href="https://t.me/yyds5679"><img src="https://img.shields.io/badge/Telegram-@yyds5679-26A5E4?style=flat-square&logo=telegram&logoColor=white" alt="Telegram" /></a>
</p>

## 程式簡介

**Loomy Gateway** 是一款專為個人與團隊自託管場景打造的 **高效能 Loomy 多帳號池 API 代理與管理閘道**。

本專案參考開源專案 [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api) 的上游協議分析，在此基礎上採用 **Go 語言 + 純 Go SQLite（WAL）+ Vue 3 + Tailwind CSS v4** 進行**從底層架構到前端介面的全面重構與深度二次開發**，透過 `go:embed` 將完整控制台內嵌於單一靜態執行檔中，部署時零外部執行環境依賴。

### 二次開發核心升級對比

| 比較項目 | 原版輕量腳本 | 本重構版本（Loomy Gateway） |
| --- | --- | --- |
| 語言與部署 | Python 執行環境 + 多檔案依賴 | **Go 靜態單一執行檔（`CGO_ENABLED=0`）**，開箱即用 |
| 儲存與安全 | 明文設定檔、缺乏權限隔離 | **SQLite WAL 持久化 + AES-256-GCM 靜態加密**，隱蔽隨機後台路徑，管理員與 API Key 徹底隔離 |
| 協議支援 | 基礎對話轉發 | **OpenAI Chat / OpenAI Responses / Anthropic Messages** 三協議完整支援（SSE 串流、思考過程、工具呼叫） |
| 提示詞控管 | 無 | **依模型自動下發系統提示詞**（精確/萬用字元/全域兜底、前置/附加/覆蓋三種策略、即時命中模擬器） |
| 號池與多租戶 | 基礎輪詢 | **分組優先級、單帳號獨立代理、冷卻與熔斷、官方積分明細查詢、API Key RPM/IP 白名單/額度上限** |
| 介面與運維 | 簡易靜態面板 | **全新 Vue 3 動態互動控制台**（神經網路星河畫布、聚光燈卡片、圓形波紋換膚、CSV 匯出、Webhook/TG 告警） |

---

## 核心功能特色

### 1. 生產級安全防護（隱蔽後台・零明文落盤）
- **後台完全隱身**：根路徑 `/`、`/panel`、`/admin`、`/v1/admin/*` 預設回傳 `404`；首次啟動自動隨機產生隱蔽管理入口（如 `/console-xxxxxxxxxx/`）。
- **獨立管理員驗證**：內建強雜湊密碼儲存、`HttpOnly + SameSite` 會話 Cookie、登入防暴力破解限流，修改密碼後自動登出其他裝置。
- **權限嚴格隔離**：對外簽發的 API Key（`sk-lm-...`）僅可存取 `/v1/*` 推論介面，**完全無法呼叫任何後台管理 API**（一律回傳 `401`）。
- **靜態加密落盤**：帳號 `session`、密碼與告警憑證皆以 **AES-256-GCM**（32 位元組主金鑰）加密寫入 SQLite；API Key 僅存雜湊值。

### 2. 三協議整合與模型別名映射
- **OpenAI Chat Completions**：`POST /v1/chat/completions`（串流 / 非串流 / 深度思考 `reasoning_content` / Function Calling）
- **OpenAI Responses API**：`POST /v1/responses`（相容 Codex CLI 等新一代用戶端）
- **Anthropic Messages API**：`POST /v1/messages`（相容 Claude Code / Anthropic SDK）
- **模型別名映射**：可將 `claude-sonnet-4-5`、`gpt-4o` 等常用模型名稱無縫路由至指定上游模型，並內建一鍵預設匯入。

### 3. 依模型自動下發系統提示詞
- 支援 **精確模型名稱**、**萬用字元**（如 `claude-*`、`deepseek-*`）與 **全域兜底**（`*`）。
- 四層優先級自動匹配：`請求模型精確匹配 → 映射後模型精確匹配 → 最長萬用字元 → 全域 *`。
- 支援 **前置拼接（prepend）**、**後置附加（append）**、**強制覆蓋（replace）** 三種注入模式，三協議與線上測試即時熱生效。

### 4. 多帳號池、精細化 Key 與可觀測性
- **號池管理**：支援 `account-*.json` 批次拖曳匯入、密碼/簡訊登入、分組與優先級、單帳號獨立代理及裝置指紋重綁。
- **積分與容災**：自動彙總常駐與每日贈送積分，支援查看官方積分流水；內建高積分優先/輪詢/最久未用策略、失敗自動換號重試、軟冷卻與自動熔斷。
- **多租戶 API Key**：獨立 RPM 限流、IP/CIDR 白名單、綁定號池分組、模型白名單、積分上限、有效期限與一鍵輪換金鑰。
- **日誌與告警**：持久化記錄 Request ID、首字延遲 TTFT、總耗時、Tokens 與消耗積分，支援多維篩選與 CSV 匯出；支援飛書/釘釘/企業微信/Discord Webhook 及 Telegram 告警。

---

## 快速部署

### 方式一：原始碼編譯（純 Go 環境即可建置）

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway

# 直接編譯單一靜態執行檔（已內嵌最新前端資源）
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o build/loomy-gateway ./cmd/loomy-gateway

# 若修改了 web/ 前端原始碼，使用 Makefile 一併建置
make build

# 啟動服務
./build/loomy-gateway serve -config ./config.json
```

### 方式二：Docker Compose 一鍵部署

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway
docker compose up -d --build
docker compose logs -f loomy-gateway
```

---

## 交流與聯絡

- **Telegram**：[@yyds5679](https://t.me/yyds5679)
- **問題回饋與建議**：歡迎直接提交 [GitHub Issues](https://github.com/divinegmannligi-bit/loomy-gateway/issues)

---

## 致謝與開源協議

- **致謝**：上游協議分析參考自開源專案 [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api)。
- **授權協議**：本專案採用 [MIT License](./LICENSE) 開源授權。

---

## 免責聲明

> [!WARNING]
> **在使用、部署或二次開發本專案前，請詳閱以下免責聲明：**
>
> 1. **僅供技術學習與研究**：本專案屬於開源技術研究與個人自託管實驗性質，旨在交流 Go 併發閘道架構、SQLite 加密持久化、OpenAI/Anthropic 協議轉換與前端互動設計，**不提供任何帳號、金鑰、額度或商業代理服務**。
> 2. **與官方無任何關聯**：本專案為社群獨立二次開發作品，與科大訊飛（iFLYTEK）、Loomy 官方及其他模型廠商無任何隸屬、合作或授權關係。
> 3. **嚴禁違法與濫用**：禁止將本專案用於任何違反法律法規、侵害第三方權益、破壞平台秩序、批量濫用資源或未經授權之商業轉售行為。
> 4. **合規與風險自負**：使用者須自行遵守相關平台服務條款（ToS）及當地法令；因使用本專案所產生之帳號停權、額度損失、資料外洩或任何法律與經濟責任，概由使用者自行承擔，作者與貢獻者不負任何責任。
> 5. **權益聯繫與下架**：若權利人認為本專案涉及權益爭議，請透過 GitHub Issue 或 Telegram [@yyds5679](https://t.me/yyds5679) 聯繫作者，我們將於核實後第一時間處理。

# Loomy Gateway · Go 安全重构多协议 AI 网关

<p align="center">
  <b>简体中文</b> ·
  <a href="./README.en.md">English</a> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-单二进制零依赖-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Vue%203-动态交互控制台-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/SQLite-AES--256--GCM%20加密-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Encrypted" />
  <img src="https://img.shields.io/badge/协议-OpenAI%20%7C%20Responses%20%7C%20Anthropic-6366F1?style=flat-square" alt="Protocols" />
  <img src="https://img.shields.io/badge/开源协议-MIT-blue?style=flat-square" alt="MIT License" />
  <a href="https://t.me/yyds5679"><img src="https://img.shields.io/badge/Telegram-@yyds5679-26A5E4?style=flat-square&logo=telegram&logoColor=white" alt="Telegram" /></a>
</p>

## 程序简介

**Loomy Gateway** 是一款面向个人与团队自托管场景打造的 **高性能 Loomy 多账号池 API 代理与管理网关**。

本项目参考了开源项目 [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api) 的上游协议分析，在此基础上使用 **Go 语言 + 纯 Go SQLite（WAL）+ Vue 3 + Tailwind CSS v4** 进行了**从底层架构到前端界面的全面重构与深度二次开发**，打包为单个静态可执行文件（前端页面通过 `go:embed` 直接内嵌，零外部运行环境依赖）。

### 为什么重构这个二开版本？

相比原始轻量版脚本，本重构版重点解决了**生产可用性、安全隔离、持久化管理与可视化运维**四大痛点：

| 对比维度 | 原版轻量脚本 | 本二开重构版（Loomy Gateway） |
| --- | --- | --- |
| 开发语言与部署 | Python 运行时 + 多文件依赖 | **Go 静态单二进制（`CGO_ENABLED=0`）**，一个文件直接跑 |
| 数据存储与安全 | 明文配置文件，缺少后台鉴权隔离 | **SQLite WAL 持久化 + AES-256-GCM 静态加密**，后台路径随机隐身，管理会话与 API Key 彻底隔离 |
| 协议兼容性 | 基础对话转发 | **OpenAI Chat / OpenAI Responses / Anthropic Messages** 三协议全兼容（含流式 SSE、思考过程、工具调用） |
| 提示词管控 | 无 | **按模型自动下发系统提示词**（精确/通配符/全局兜底、前置/追加/覆盖三种策略、内置命中模拟器） |
| 多账号池与管控 | 基础轮询 | **分组优先级、单账号代理、自动冷却与熔断、官方积分流水查询、API Key RPM/IP 白名单/额度管控** |
| 运维与界面 | 简易静态页 | **全新 Vue 3 动态交互控制台**（神经网络星河画布、聚光灯卡片、明暗波纹换肤、实时算力拓扑、日志 CSV 导出、Webhook/TG 告警） |

---

## 核心功能亮点

### 1. 生产级安全设计（隐蔽后台 · 零明文落盘）
- **后台彻底隐身**：根路径 `/`、`/panel`、`/admin`、`/v1/admin/*` 均默认返回 `404`；首次启动自动生成随机隐蔽后台路径（如 `/console-xxxxxxxxxx/`）。
- **独立管理员体系**：内置管理员账号密码强哈希存储、`HttpOnly + SameSite` 登录态 Cookie、登录防爆破限流、修改密码后自动强制注销其他设备。
- **权限严格隔离**：对外签发的 API Key（`sk-lm-...`）仅能调用 `/v1/*` 模型推理接口，**绝对无法访问任何后台管理 API**（强制返回 `401`）。
- **敏感数据全加密**：账号 `session`、密码及告警凭据均经 **AES-256-GCM**（32 字节主密钥）加密落盘；API Key 仅存哈希，生成后明文只展示一次。

### 2. 三协议兼容与模型别名映射
- **OpenAI Chat Completions**：`POST /v1/chat/completions`（流式 / 非流式 / 深度思考 `reasoning_content` / Function Calling）
- **OpenAI Responses API**：`POST /v1/responses`（适配 Codex CLI 等新一代客户端）
- **Anthropic Messages API**：`POST /v1/messages`（适配 Claude Code / Anthropic SDK）
- **模型别名映射**：把 `claude-sonnet-4-5`、`gpt-4o` 等常用模型名自动路由到目标上游模型，内置常用映射一键导入。

### 3. 按模型自动下发系统提示词
- 支持 **精确模型名**、**通配符**（如 `claude-*`、`deepseek-*`）及 **全局兜底**（`*`）。
- 按四级优先级自动匹配：`请求模型名精确匹配 → 映射后真实模型精确匹配 → 最长通配符 → 全局 *`。
- 支持 **前置拼接（prepend）**、**后置追加（append）**、**强制覆盖（replace）** 三种注入模式，对三协议及在线测试全部实时生效。
- 后台内置 **实时命中模拟测试** 与多套预设模板，规则热更新无需重启。

### 4. 多账号池、精细化 Key 与可观测性
- **号池管理**：支持 `account-*.json` 批量拖拽导入、手机号密码登录、短信验证码登录、分组与优先级管理、单账号独立 HTTP 代理、设备指纹重绑（`devid`）。
- **积分与容灾**：自动汇总常驻积分与每日赠送积分，支持查看单账号官方积分流水；支持高积分优先 / 轮询 / 最久未用三种策略，内置失败自动换号重试、软冷却与连续失败自动熔断。
- **多租户 API Key**：支持独立 RPM 限流、IP/CIDR 白名单、绑定号池分组、模型白名单、积分额度上限、到期时间与密钥一键轮换。
- **全量日志与告警**：SQLite 持久化记录 Request ID、首字延迟 TTFT、总耗时、Token 用量、消耗积分与错误详情，支持多条件筛选与 CSV 导出；支持飞书 / 钉钉 / 企业微信 / Discord Webhook 及 Telegram 告警推送。

### 5. 现代动态交互控制台
- 内置 60fps 神经网络粒子星河画布、卡片鼠标聚光灯发光边框、3D 视差卡片、侧边栏弹簧滑动高亮胶囊与 View Transitions 圆形水波纹明暗换肤。
- 仪表盘提供实时脉冲心电波、三节点流水拓扑管道、SVG 环形健康仪表与 7 天柱线融合趋势图。
- 内置在线连通性测试（Playground），实时显示当前模型命中的后台提示词并逐字流式展示思考过程与正文；顶栏支持一键切换「炫彩 / 静谧」动效模式。

---

## 快速部署指南

### 方式一：源码编译（推荐，纯 Go 环境即可直接构建）

> 仓库已内嵌编译好的前端静态资源，仅安装 **Go 1.24+** 即可直接编译出单二进制文件；如需二次修改 `web/` 前端页面，再额外安装 Node.js 20+。

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway

# 直接编译单二进制文件
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o build/loomy-gateway ./cmd/loomy-gateway

# 如果修改了前端源码，可执行完整构建（自动编译前端 + 后端）
make build
```

启动服务：

```bash
./build/loomy-gateway serve -config ./config.json
```

首次启动会自动生成 `config.json`（权限 `0600`）与 SQLite 数据库，并在终端打印一次性初始管理员信息与隐蔽后台地址：

```text
================================================================
INITIAL ADMIN CREATED (shown once, change immediately in console)
  Admin Path : /console-xxxxxxxxxx/
  Username   : admin
  Password   : <随机生成的 16 位强密码>
================================================================
```

### 方式二：Docker Compose 一键部署

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway
docker compose up -d --build
docker compose logs -f loomy-gateway
```

> 生产环境挂在 HTTPS 反向代理之后时，请将环境变量 `LOOMY_COOKIE_SECURE` 设为 `"true"`。

### 方式三：生产环境 Nginx 反向代理参考

建议程序仅监听在 `127.0.0.1:17890`，由 Nginx 提供 HTTPS 加密与反向代理（务必关闭缓冲以保证流式 SSE 实时返回）：

```nginx
server {
    listen 443 ssl http2;
    server_name api.example.com;

    location / {
        proxy_pass http://127.0.0.1:17890;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # 关闭缓冲，确保 SSE 流式输出实时推送
        proxy_buffering off;
        proxy_cache off;
        chunked_transfer_encoding on;
        proxy_read_timeout 1200s;
        proxy_send_timeout 1200s;
    }
}
```

---

## 命令行与环境变量

### 常用子命令

| 命令 | 说明 |
| --- | --- |
| `loomy-gateway serve -config ./config.json` | 启动网关服务（默认命令） |
| `loomy-gateway info -config ./config.json` | 查看当前监听地址、隐蔽后台路径与数据库路径 |
| `loomy-gateway reset-admin -config ./config.json [-user admin] [-pass 新密码]` | 重置管理员账号或密码，并立即注销所有历史会话 |

### 环境变量说明

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `LOOMY_HOST` | `127.0.0.1` | 服务监听地址（Docker 容器内一般设为 `0.0.0.0`） |
| `LOOMY_DATA_DIR` | `./data` | SQLite 数据库存放目录 |
| `LOOMY_ADMIN_PATH` | 自动随机 `/console-xxxxxxxxxx` | 自定义隐蔽后台路径 |
| `LOOMY_COOKIE_SECURE` | `true` | 是否仅在 HTTPS 下下发管理员 Cookie（纯 HTTP 本地调试请设为 `false`） |
| `LOOMY_ADMIN_USER` | `admin` | 首次启动初始化的管理员用户名 |
| `LOOMY_ADMIN_PASS` | 自动随机 16 位强密码 | 首次启动初始化的管理员密码 |

---

## 项目目录结构

```text
loomy-gateway/
├── cmd/loomy-gateway/       # 程序入口（serve / reset-admin / info）
├── internal/
│   ├── config/              # 配置加载与自动安全初始化（0600 权限）
│   ├── db/                  # 纯 Go SQLite（WAL）与加密数据表仓库
│   ├── loomy/               # 账号签名（HMAC-SHA1 / RSA）与上游模型网关客户端
│   ├── notify/              # 飞书/钉钉/企微/Discord Webhook 与 Telegram 告警
│   ├── pool/                # 多账号池调度、熔断、模型映射与系统提示词注入引擎
│   ├── protocol/            # OpenAI Responses 与 Anthropic Messages 协议双向转换
│   ├── security/            # AES-256-GCM 静态加密、强密码哈希、防爆破与 RPM 限流
│   ├── server/              # HTTP 路由、权限隔离中间件与完整自动化测试
│   └── web/                 # go:embed 前端静态产物嵌入层
└── web/                     # Vue 3 + TypeScript + Tailwind CSS v4 动态控制台源码
```

---

## 交流与联系

- **Telegram**：[@yyds5679](https://t.me/yyds5679)
- **问题反馈与建议**：欢迎直接提交 [GitHub Issues](https://github.com/divinegmannligi-bit/loomy-gateway/issues)

---

## 致谢与开源协议

- **协议与思路致谢**：上游接口协议分析参考自开源项目 [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api)，在此向原作者表示感谢。
- **开源协议**：本项目遵循 [MIT License](./LICENSE) 开源，欢迎二次开发与交流学习。

---

## 免责声明

> [!WARNING]
> **请在使用、部署或二次开发本项目前仔细阅读以下免责声明：**
>
> 1. **仅限技术学习与研究**：本项目为开源技术研究与个人自托管实验项目，旨在学习 Go 并发网关架构、SQLite 加密持久化、OpenAI/Anthropic 协议转换及前端可视化交互，**不提供任何账号、密钥、额度或商业代理服务**。
> 2. **与官方无任何关联**：本项目为社区独立二次开发作品，与科大讯飞（iFLYTEK）、Loomy 官方及其他任何大模型厂商不存在任何隶属、合作、授权或背书关系。
> 3. **严禁违法与违规用途**：严禁将本项目用于任何违反国家法律法规、侵害第三方合法权益、破坏平台正常运行秩序、批量滥用资源或未经授权的商业转售等行为。
> 4. **合规与风险自负**：使用者在部署与运行本项目时，须自行遵守目标服务提供商的用户协议（ToS）、API 使用条款及所在地区的法律法规；因使用本项目导致的账号封禁、额度损失、数据泄露或任何直接/间接法律责任与经济损失，均由使用者自行承担，项目作者及贡献者概不负责。
> 5. **合规删除机制**：如相关权利方认为本项目涉及权益争议，请通过 GitHub Issue 或 Telegram [@yyds5679](https://t.me/yyds5679) 与作者联系，我们将在核实后第一时间配合处理或下架相关内容。

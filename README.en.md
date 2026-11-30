# Loomy Gateway · Hardened Go Multi-Protocol AI Gateway

<p align="center">
  <a href="./README.md">简体中文</a> ·
  <b>English</b> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-Single%20Binary%20Zero--Dep-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Vue%203-Interactive%20Console-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/SQLite-AES--256--GCM%20Encrypted-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Encrypted" />
  <img src="https://img.shields.io/badge/Protocols-OpenAI%20%7C%20Responses%20%7C%20Anthropic-6366F1?style=flat-square" alt="Protocols" />
  <img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT License" />
  <a href="https://t.me/yyds5679"><img src="https://img.shields.io/badge/Telegram-@yyds5679-26A5E4?style=flat-square&logo=telegram&logoColor=white" alt="Telegram" /></a>
</p>

## Overview

**Loomy Gateway** is a self-hosted, high-performance **multi-account Loomy API proxy and management gateway** built for personal and team deployments.

Inspired by the upstream protocol research from [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api), this project is a **ground-up architectural rewrite and enhanced fork** powered by **Go + pure-Go SQLite (WAL) + Vue 3 + Tailwind CSS v4**. The entire web console is embedded directly inside a single static binary (`go:embed`) with zero external runtime dependencies.

### What's Improved in This Rewrite?

| Dimension | Original Lightweight Script | Loomy Gateway (This Fork) |
| --- | --- | --- |
| Language & Packaging | Python runtime + multi-file setup | **Static single Go binary (`CGO_ENABLED=0`)**, drop-in deployment |
| Storage & Security | Plaintext config, minimal admin isolation | **SQLite WAL + AES-256-GCM encryption at rest**, stealth random admin path, strict API-Key vs Admin isolation |
| Protocol Support | Basic chat relay | Full **OpenAI Chat / OpenAI Responses / Anthropic Messages** (SSE streaming, reasoning, tool calling) |
| System Prompt Engine | Not available | **Per-model automatic System Prompt injection** (exact / wildcard / `*` fallback, prepend / append / replace, live match simulator) |
| Pool & Tenant Control | Basic round-robin | **Groups & priority tiers, per-account proxy, cooldown & circuit breaker, official points ledger, API Key RPM/IP whitelist/quotas** |
| Console & Operations | Basic static panel | **Modern Vue 3 interactive console** (neural constellation canvas, spotlight cards, View Transitions theme reveal, CSV export, Webhook/TG alerts) |

---

## Key Features

### 1. Production-Grade Security
- **Stealth Admin Console**: Root `/`, `/panel`, `/admin`, and `/v1/admin/*` return `404` by default. First startup automatically generates a randomized admin path (e.g., `/console-xxxxxxxxxx/`).
- **Hardened Admin Auth**: Strong password hashing, `HttpOnly + SameSite` session cookies, brute-force login rate limiting, and automatic revocation of other sessions on password change.
- **Strict Privilege Isolation**: Issued client API Keys (`sk-lm-...`) can only call `/v1/*` inference endpoints and are strictly blocked (`401`) from every admin route.
- **Encrypted at Rest**: Upstream account sessions, passwords, and alert tokens are encrypted with **AES-256-GCM** (32-byte master key) inside SQLite; API Keys are stored as hashes only.

### 2. Tri-Protocol Compatibility & Model Alias Mapping
- **OpenAI Chat Completions**: `POST /v1/chat/completions` (SSE streaming, non-streaming, `reasoning_content`, tool calls)
- **OpenAI Responses API**: `POST /v1/responses` (compatible with Codex CLI and newer SDKs)
- **Anthropic Messages API**: `POST /v1/messages` (compatible with Claude Code & Anthropic SDKs)
- **Model Alias Mapping**: Transparently route requested aliases like `claude-sonnet-4-5` or `gpt-4o` to target upstream models, with one-click preset imports.

### 3. Per-Model Automatic System Prompt Injection
- Supports **exact model IDs**, **glob wildcards** (e.g., `claude-*`, `deepseek-*`), and a **global catch-all** (`*`).
- Four-tier priority resolution: `exact requested model → exact mapped model → longest wildcard → global *`.
- Three injection modes: **Prepend**, **Append**, and **Replace** — hot-applied across all three protocols and the built-in Playground, complete with a live match simulator.

### 4. Account Pool, Fine-Grained API Keys & Observability
- **Account Pool**: Drag-and-drop batch import of `account-*.json`, password login, SMS login, groups & priorities, per-account HTTP proxy, and device fingerprint (`devid`) rebinding.
- **Quota & Failover**: Aggregates permanent + daily gift points, inspects official upstream points ledgers, and handles retries, soft cooldowns, and circuit breaking automatically.
- **Multi-Tenant API Keys**: Independent RPM limits, IP/CIDR allowlists, bound pool groups, model whitelists, points caps, expiration dates, and one-click key rotation.
- **Logs & Alerting**: Persistent SQLite request logs (Request ID, TTFT, latency, tokens, points, retries) with multi-filter search & CSV export; Feishu / DingTalk / WeCom / Discord Webhook & Telegram alerts.

### 5. Interactive Vue 3 Web Console
- 60fps interactive neural network canvas, mouse-tracking spotlight glass cards, 3D micro-tilt KPI cards, spring-sliding sidebar indicator, and View Transitions circular theme toggle.
- Live Command Center dashboard with animated heartbeat wave, live pipeline topology, SVG circular health gauge, and 7-day trend chart.
- Built-in Playground showing live matched model prompts, streaming reasoning blocks, and a one-click Rich/Calm motion toggle.

---

## Quick Start

### Option 1: Build from Source (Go Only)

> Pre-built frontend assets are already embedded in the repository. Only **Go 1.24+** is needed to compile the binary (Node.js 20+ is only required when modifying `web/`).

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway

# Build static single binary directly
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o build/loomy-gateway ./cmd/loomy-gateway

# Or rebuild both frontend & backend after editing web/
make build
```

Run the gateway:

```bash
./build/loomy-gateway serve -config ./config.json
```

On first launch, `config.json` (`0600`) and SQLite are initialized automatically, printing your one-time admin credentials and stealth console path.

### Option 2: Docker Compose

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway
docker compose up -d --build
docker compose logs -f loomy-gateway
```

> Set `LOOMY_COOKIE_SECURE="true"` when deploying behind an HTTPS reverse proxy in production.

### Option 3: Production Nginx Reverse Proxy

Listen on `127.0.0.1:17890` and terminate TLS in Nginx with buffering disabled for real-time SSE streaming:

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

        proxy_buffering off;
        proxy_cache off;
        chunked_transfer_encoding on;
        proxy_read_timeout 1200s;
        proxy_send_timeout 1200s;
    }
}
```

---

## CLI & Environment Variables

### CLI Subcommands

| Command | Description |
| --- | --- |
| `loomy-gateway serve -config ./config.json` | Start the gateway server (default) |
| `loomy-gateway info -config ./config.json` | Print listen address, stealth admin path, and DB path |
| `loomy-gateway reset-admin -config ./config.json [-user admin] [-pass newpass]` | Reset admin credentials and revoke all active sessions |

### Environment Overrides

| Variable | Default | Description |
| --- | --- | --- |
| `LOOMY_HOST` | `127.0.0.1` | Listen host (`0.0.0.0` inside Docker) |
| `LOOMY_DATA_DIR` | `./data` | SQLite database directory |
| `LOOMY_ADMIN_PATH` | Random `/console-xxxxxxxxxx` | Custom stealth console path |
| `LOOMY_COOKIE_SECURE` | `true` | Require HTTPS for admin cookies (`false` for local HTTP) |
| `LOOMY_ADMIN_USER` | `admin` | Initial admin username on first boot |
| `LOOMY_ADMIN_PASS` | Random 16-char strong password | Initial admin password on first boot |

---

## Contact & Community

- **Telegram**: [@yyds5679](https://t.me/yyds5679)
- **Issues & Feedback**: [GitHub Issues](https://github.com/divinegmannligi-bit/loomy-gateway/issues)

---

## Acknowledgements & License

- **Credit**: Upstream protocol references are inspired by [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api).
- **License**: Released under the [MIT License](./LICENSE).

---

## Disclaimer

> [!WARNING]
> **Please read the following disclaimer carefully before using, deploying, or modifying this software:**
>
> 1. **Educational & Research Use Only**: This project is created strictly for software engineering study and personal self-hosting research (Go concurrency, encrypted SQLite storage, OpenAI/Anthropic protocol translation, and modern frontend UX). It does **not** provide accounts, keys, credits, or commercial proxy services.
> 2. **No Official Affiliation**: This is an independent community project and is not affiliated with, endorsed by, or authorized by iFLYTEK, Loomy, or any model provider.
> 3. **No Abuse or Unlawful Use**: You must not use this software for any unlawful activity, unauthorized commercial reselling, resource abuse, or actions that violate third-party rights or platform integrity.
> 4. **User Responsibility**: Users are solely responsible for complying with applicable laws and upstream Terms of Service (ToS). The authors and contributors assume no liability for account suspension, quota loss, data exposure, or any direct/indirect damages arising from use of this software.
> 5. **Takedown & Rights Requests**: If any rights holder has concerns regarding this repository, please contact us via GitHub Issues or Telegram [@yyds5679](https://t.me/yyds5679) for prompt review and resolution.

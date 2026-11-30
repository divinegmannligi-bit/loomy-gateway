# Loomy Gateway · Go 製セキュリティ強化マルチプロトコル AI ゲートウェイ

<p align="center">
  <a href="./README.md">简体中文</a> ·
  <a href="./README.en.md">English</a> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <b>日本語</b>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-単一バイナリ・依存ゼロ-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Vue%203-インタラクティブ管理画面-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/SQLite-AES--256--GCM%20暗号化-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Encrypted" />
  <img src="https://img.shields.io/badge/プロトコル-OpenAI%20%7C%20Responses%20%7C%20Anthropic-6366F1?style=flat-square" alt="Protocols" />
  <img src="https://img.shields.io/badge/ライセンス-MIT-blue?style=flat-square" alt="MIT License" />
  <a href="https://t.me/yyds5679"><img src="https://img.shields.io/badge/Telegram-@yyds5679-26A5E4?style=flat-square&logo=telegram&logoColor=white" alt="Telegram" /></a>
</p>

## 概要

**Loomy Gateway** は、個人およびチームでのセルフホスト運用向けに設計された、**高性能な Loomy マルチアカウントプール対応 API ゲートウェイ**です。

オープンソースプロジェクト [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api) のアップストリームプロトコル解析を参考に、**Go + Pure-Go SQLite (WAL) + Vue 3 + Tailwind CSS v4** でゼロから全面的に再構築・拡張しました。管理コンソールは `go:embed` により単一の静的バイナリへ内蔵されており、外部ランタイム依存なしで動作します。

### 主な強化ポイント

| 比較項目 | オリジナル版スクリプト | Loomy Gateway（本フォーク版） |
| --- | --- | --- |
| 開発言語・配布形式 | Python 実行環境 + 複数ファイル | **Go 単一静的バイナリ（`CGO_ENABLED=0`）**、ファイル 1 つで起動 |
| 保存方式・セキュリティ | 平文設定・権限分離なし | **SQLite WAL + AES-256-GCM 保存時暗号化**、ステルス管理 URL、API Key と管理権限の完全分離 |
| 対応プロトコル | 基本的なチャット中継 | **OpenAI Chat / OpenAI Responses / Anthropic Messages** の 3 プロトコル完全対応（SSE・思考過程・Tool Calling） |
| プロンプト制御 | なし | **モデル別システムプロンプト自動注入**（完全一致 / ワイルドカード / `*`、先頭追加・末尾追加・上書き、シミュレーター付） |
| プール・テナント管理 | 基本ラウンドロビン | **グループ優先度・アカウント別プロキシ・冷却/サーキットブレーカー・公式ポイント履歴・RPM/IP 制限** |
| 管理コンソール | 簡易静的 UI | **モダンな Vue 3 インタラクティブ画面**（ニューラル粒子背景・スポットライトカード・円形テーマ切替・CSV 出力・Webhook/TG 通知） |

---

## 主な機能

### 1. 本番運用レベルのセキュリティ設計
- **ステルス管理パス**：`/`、`/panel`、`/admin`、`/v1/admin/*` はデフォルトで `404` を返却。初回起動時にランダムな管理パス（例：`/console-xxxxxxxxxx/`）を自動生成します。
- **独立した管理者認証**：強力なパスワードハッシュ、`HttpOnly + SameSite` セッション Cookie、ブルートフォース対策レート制限、パスワード変更時の他端末強制ログアウトを搭載。
- **厳格な権限分離**：発行された API Key（`sk-lm-...`）は `/v1/*` 推論エンドポイントのみ利用可能で、管理 API へのアクセスはすべて `401` で拒否されます。
- **保存時暗号化**：アカウントの `session`・パスワード・通知トークンは **AES-256-GCM** で暗号化して SQLite へ保存。API Key もハッシュのみ保存します。

### 2. 3 プロトコル統合 & モデルエイリアスマッピング
- **OpenAI Chat Completions**：`POST /v1/chat/completions`
- **OpenAI Responses API**：`POST /v1/responses`（Codex CLI 等に対応）
- **Anthropic Messages API**：`POST /v1/messages`（Claude Code / Anthropic SDK 等に対応）
- **モデルエイリアスマッピング**：`claude-sonnet-4-5` や `gpt-4o` などのモデル名を任意のアップストリームモデルへ透過ルーティング可能。

### 3. モデル別システムプロンプト自動配信
- **完全一致**・**ワイルドカード**（`claude-*`、`deepseek-*` 等）・**全体フォールバック**（`*`）に対応。
- 優先順位：`リクエストモデル完全一致 → マッピング後モデル完全一致 → 最長ワイルドカード → *`。
- **先頭追加（prepend）** / **末尾追加（append）** / **強制上書き（replace）** の 3 モードをリアルタイム反映。管理画面にマッチテスト機能を搭載しています。

### 4. マルチアカウントプール・監視・通知
- `account-*.json` の一括ドラッグ＆ドロップ取り込み、パスワード/SMS ログイン、グループ・優先度設定、アカウント別 HTTP プロキシ、デバイス指紋（`devid`）再生成に対応。
- 残高優先 / ラウンドロビン / LRU 戦略、障害時の自動フェイルオーバー・冷却・サーキットブレーカーを内蔵。
- Request ID・TTFT・レイテンシ・トークン数・消費ポイントを SQLite へ永続化し、フィルタ検索・CSV エクスポートおよび Webhook / Telegram アラート通知をサポートします。

---

## クイックスタート

### 方法 1：ソースからビルド（Go のみで完結）

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway

# 内蔵済みフロントエンドを含めて単一バイナリをビルド
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o build/loomy-gateway ./cmd/loomy-gateway

# web/ を編集した場合はフロントエンド含めて一括ビルド
make build

# 起動
./build/loomy-gateway serve -config ./config.json
```

### 方法 2：Docker Compose で起動

```bash
git clone https://github.com/divinegmannligi-bit/loomy-gateway.git
cd loomy-gateway
docker compose up -d --build
docker compose logs -f loomy-gateway
```

---

## お問い合わせ

- **Telegram**：[@yyds5679](https://t.me/yyds5679)
- **不具合報告・ご要望**：[GitHub Issues](https://github.com/divinegmannligi-bit/loomy-gateway/issues)

---

## 謝辞・ライセンス

- **謝辞**：アップストリーム通信プロトコルの解析は [`Patrick130306/loomy2api`](https://github.com/Patrick130306/loomy2api) を参考にしています。
- **ライセンス**：[MIT License](./LICENSE) の下で公開されています。

---

## 免責事項

> [!WARNING]
> **本ソフトウェアの利用・デプロイ・改変を行う前に、以下の免責事項を必ずご確認ください：**
>
> 1. **技術学習・研究目的限定**：本プロジェクトは Go 並行ゲートウェイ設計、暗号化 SQLite 永続化、OpenAI/Anthropic プロトコル変換およびモダンな UI 開発の学習・個人セルフホスト研究を目的として公開されており、**アカウント・API キー・クレジット・商用プロキシサービスは一切提供しません**。
> 2. **公式とは無関係**：本プロジェクトはコミュニティによる独立した二次開発であり、iFLYTEK、Loomy 公式および各モデル提供元とは一切関係・提携・認可がありません。
> 3. **違法行為・不正利用の禁止**：法令違反、第三者の権利侵害、プラットフォーム運営の妨害、大量リソースの不正利用、無許可の商用再販等への利用を固く禁じます。
> 4. **自己責任**：利用者は対象サービスの利用規約（ToS）および居住地域の法令を遵守する責任を負います。本ソフトウェアの利用によって生じたアカウント停止、クレジット損失、データ漏洩、その他一切の直接・間接損害について、作者および貢献者は一切の責任を負いません。
> 5. **権利者様からのご連絡**：権利侵害等の懸念がある場合は、GitHub Issue または Telegram [@yyds5679](https://t.me/yyds5679) までご連絡ください。確認後、速やかに対応いたします。

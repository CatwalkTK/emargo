# 社長に怒られる前チェッカー (emargo)

提出前のビジネス文書を、**Go バックエンド**のオーケストレーション型マルチエージェントで点検する Web アプリです。

## 構成

| コンポーネント | 技術 | 役割 |
|----------------|------|------|
| `apps/api` | **Go 1.22** | REST API、LLM オーケストレーション、スコア算出 |
| `apps/web` | **React 18 + Vite 5** | UI（`/api` は開発時 Vite プロキシ、Docker 本番は nginx → Go） |

公式リポジトリ: https://github.com/CatwalkTK/emargo

### GitHub にプッシュする

```bash
cd /path/to/emargo
git init
git remote add origin https://github.com/CatwalkTK/emargo.git
git add .
git commit -m "Initial: Go API + React (Vite) frontend"
git branch -M main
git push -u origin main
```

既に `origin` がある場合は `git remote set-url origin https://github.com/CatwalkTK/emargo.git` で差し替えてください。

## ローカル開発

ターミナルを 2 つ使います。

**1. Go API**

```bash
cd /Users/Jobs1/AI/emargo
cp .env.example .env
# OPENAI_API_KEY または ANTHROPIC_API_KEY を設定

cd apps/api
go run ./cmd/server
# → http://localhost:8080
```

**2. Next.js**

```bash
cd /Users/Jobs1/AI/emargo
npm install --prefix apps/web
API_URL=http://localhost:8080 npm --prefix apps/web run dev
# → http://localhost:3000 （Vite が /api を localhost:8080 にプロキシ）
```

ブラウザは `http://localhost:3000` の `/api/*` を Next の rewrite 経由で Go に転送します。

## Docker（この PC 上）

しばらくはローカル Docker で動かし、問題なければ Cloud Run に移行する想定です。

```bash
cd /Users/Jobs1/AI/emargo
cp .env.docker.example .env.docker
# .env.docker に OPENAI_API_KEY または ANTHROPIC_API_KEY を設定

docker compose up --build
```

または `make docker-up`（`.env.docker` が無ければ `.env.docker.example` をコピーします）。

- **UI**: http://localhost:3000  
- **API 直叩き**（デバッグ用）: http://localhost:8080  

`web` イメージはビルド時に `API_URL=http://api:8080` を渡し、コンテナ内の Next が `api` サービスへプロキシします。ホストのブラウザからは常に `:3000` だけ見れば足ります。

停止: `docker compose down`

## API

| Method | Path | 説明 |
|--------|------|------|
| GET | `/health` | ヘルスチェック |
| GET | `/api/modes` | チェックモード一覧 |
| POST | `/api/check` | オーケストレーション実行 |

リクエスト例:

```json
{
  "mode": "customer_review",
  "text": "必ず売上が向上します",
  "memo": "お客様向けメール",
  "provider": "openai"
}
```

`provider` は `openai` | `claude`（省略時は `LLM_PROVIDER`）。

## Cloud Run への移行（あとで）

ローカル Docker で問題なければ、同じ `Dockerfile` / `apps/web/Dockerfile` をそのままビルドして Cloud Run に載せられます（環境変数・シークレットだけ本番用に差し替え）。

## Cloud Run デプロイ

**API（推奨: 先にデプロイ）**

```bash
gcloud builds submit --tag gcr.io/PROJECT_ID/shacho-checker-api -f Dockerfile .
gcloud run deploy shacho-checker-api \
  --image gcr.io/PROJECT_ID/shacho-checker-api \
  --region asia-northeast1 \
  --set-env-vars LLM_PROVIDER=openai \
  --set-secrets OPENAI_API_KEY=openai-key:latest \
  --port 8080 \
  --allow-unauthenticated
```

**Web（任意）**

```bash
gcloud builds submit \
  --tag gcr.io/PROJECT_ID/shacho-checker-web \
  -f apps/web/Dockerfile .
gcloud run deploy shacho-checker-web \
  --image gcr.io/PROJECT_ID/shacho-checker-web \
  --region asia-northeast1 \
  --set-env-vars API_UPSTREAM=https://shacho-checker-api-XXXX.run.app \
  --port 80 \
  --allow-unauthenticated
```

nginx テンプレートが `API_UPSTREAM` を参照し、`/api` を上記 URL にプロキシします。

MVP として API のみ公開し、静的 LP から直接 `POST /api/check` しても構いません。

## オーケストレーション

モードに応じて専門エージェント（fact / legal / security / expression / executive / ai_smell）を **goroutine 並列**実行 → マージ → ルールベーススコア → Writer で修正版生成。

## セキュリティ

- 入力本文はログに出力しない
- IP 単位レート制限（10 回 / 10 分）
- 正規表現による機密パターン事前スキャン

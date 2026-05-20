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

**2. React（Vite）**

```bash
cd /Users/Jobs1/AI/emargo
npm install --prefix apps/web
npm --prefix apps/web run dev
# → http://localhost:3000 （Vite が /api を localhost:8080 にプロキシ）
```

ブラウザは `http://localhost:3000` から利用します。

## Docker（この PC 上）

しばらくはローカル Docker で動かし、問題なければ Cloud Run に移行する想定です。

```bash
cd /Users/Jobs1/AI/emargo
cp .env.docker.example .env.docker
# .env.docker に OPENAI_API_KEY または ANTHROPIC_API_KEY を設定

docker compose up --build
```

または `make docker-up`（`.env.docker` が無ければ `.env.docker.example` をコピーします）。

### macOS（ダブルクリックで起動・停止）

**`.vbs` と `.bat` は Windows 専用です。** macOS では開くアプリがなく、キャプチャのような警告になります。

| ファイル | 内容 |
|----------|------|
| **`Start.command`** | ダブルクリックで **ターミナル** が開き、`docker compose up -d --build` を実行 |
| **`Stop.command`** | ダブルクリックで `docker compose down` を実行 |

初回だけターミナルで実行権限を付けると確実です（Finder からだとブロックされる場合があります）。

```bash
cd /path/to/emargo
chmod +x Start.command Stop.command
```

その後、Finder で **`Start.command`** をダブルクリックしてください。

### Windows（バッチで起動・停止）

リポジトリをクローンしたフォルダで、**Docker Desktop を起動した状態**で次を実行します。

| ファイル | 内容 |
|----------|------|
| **`Start.vbs`** / **`Stop.vbs`** | **推奨（ダブルクリック用）** `.bat` が Visual Studio Code / **Antigravity** 等のエディタの既定になっているとき、`cmd.exe` 経由でバッチを実行します |
| `Start.bat` | `docker compose up -d --build`。`.env.docker` が無い場合は例からコピー |
| `Stop.bat` | `docker compose down` |

`.bat` をダブルクリックしたときにエディタだけが開く場合は、**`Start.vbs` / `Stop.vbs` をダブルクリック**してください。

恒久対策として Windows の「既定のアプリ」で `.bat` の関連付けを **ターミナル / コマンド プロンプト** に戻すこともできます（設定 → アプリ → 既定のアプリ → `.bat` を検索）。

初回は `.env.docker` に API キーを書いてから再度起動してください。

- **UI**: http://localhost:3000  
- **API 直叩き**（デバッグ用）: http://localhost:8080  

`web` コンテナの nginx が `/api` を `api` サービス（Go）へプロキシします。

停止: **`Stop.command`**（macOS）／ **`Stop.vbs` / `Stop.bat`**（Windows）／ または `docker compose down`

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

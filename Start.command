#!/usr/bin/env bash
# macOS: ダブルクリックでターミナルが開き、このスクリプトが実行されます。
set -euo pipefail
cd "$(dirname "$0")"

echo "[emargo] 作業ディレクトリ: $(pwd)"

if [[ ! -f .env.docker ]] && [[ -f .env.docker.example ]]; then
  cp .env.docker.example .env.docker
  echo "[emargo] .env.docker を作成しました。.env.docker に API キーを設定してください。"
fi

if ! command -v docker &>/dev/null; then
  echo "[エラー] docker が見つかりません。Docker Desktop を起動してください。"
  read -r
  exit 1
fi

echo "[emargo] Docker Compose を起動しています..."
docker compose up -d --build

echo ""
echo "[emargo] 起動しました。"
echo "  UI  : http://localhost:3000"
echo "  API : http://localhost:8080"
echo ""
echo "停止する場合は Stop.command をダブルクリックするか、ターミナルで ./Stop.command を実行してください。"
read -r -p "Enter キーを押すとウィンドウを閉じます..."

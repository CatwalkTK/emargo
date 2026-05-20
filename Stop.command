#!/usr/bin/env bash
# macOS: ダブルクリックでターミナルが開き、Docker Compose を停止します。
set -euo pipefail
cd "$(dirname "$0")"

echo "[emargo] 作業ディレクトリ: $(pwd)"

if ! command -v docker &>/dev/null; then
  echo "[エラー] docker が見つかりません。"
  read -r
  exit 1
fi

echo "[emargo] Docker Compose を停止しています..."
docker compose down

echo "[emargo] 停止しました。"
read -r -p "Enter キーを押すとウィンドウを閉じます..."

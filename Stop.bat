@echo off
REM ダブルクリックでエディタが開く場合は Stop.vbs を使ってください。
chcp 65001 >nul
setlocal
cd /d "%~dp0"

echo [emargo] 作業ディレクトリ: %CD%

where docker >nul 2>nul
if errorlevel 1 (
  echo [エラー] Docker が見つかりません。
  pause
  exit /b 1
)

echo [emargo] Docker Compose を停止しています...
docker compose down
if errorlevel 1 (
  echo [エラー] docker compose down が失敗しました。
  pause
  exit /b 1
)

echo [emargo] 停止しました。
pause

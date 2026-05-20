@echo off
REM ダブルクリックでエディタが開く場合は Start.vbs を使ってください（cmd 経由で実行）。
chcp 65001 >nul
setlocal
cd /d "%~dp0"

echo [emargo] 作業ディレクトリ: %CD%

if not exist ".env.docker" (
  if exist ".env.docker.example" (
    copy /Y ".env.docker.example" ".env.docker" >nul
    echo [emargo] .env.docker を作成しました。.env.docker に API キーを設定してください。
  )
)

where docker >nul 2>nul
if errorlevel 1 (
  echo [エラー] Docker が見つかりません。Docker Desktop をインストールして起動してください。
  pause
  exit /b 1
)

echo [emargo] Docker Compose を起動しています...
docker compose up -d --build
if errorlevel 1 (
  echo [エラー] docker compose が失敗しました。Docker Desktop が起動しているか確認してください。
  pause
  exit /b 1
)

echo.
echo [emargo] 起動しました。
echo   UI  : http://localhost:3000
echo   API : http://localhost:8080
echo.
echo 停止する場合は Stop.bat を実行してください。
pause

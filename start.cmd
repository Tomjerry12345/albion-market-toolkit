@echo off
setlocal
cd /d "%~dp0"
set "DATA=%APPDATA%\AlbionMarketDataClient\data"

if not exist "albion-market-toolkit.exe" (
  echo [X] albion-market-toolkit.exe not found in this folder.
  echo     Run build.cmd first, or extract the full release zip.
  pause
  exit /b 1
)

if not exist "%SystemRoot%\System32\Npcap\wpcap.dll" if not exist "%SystemRoot%\System32\wpcap.dll" (
  echo [X] Npcap is not installed.
  echo     Install it from: https://npcap.com
  start https://npcap.com
  pause
  exit /b 1
)

if not exist "%DATA%\items.txt" call get-items.cmd

albion-market-toolkit.exe %*
pause
@echo off
rem ============================================================
rem  Get items.txt (maps item number -> unique name -> display name)
rem  Source     : https://github.com/ao-data/ao-bin-dumps (formatted/items.txt)
rem  Destination: %APPDATA%\AlbionMarketDataClient\data\items.txt
rem  Optional   : get-items.cmd "D:\my\data"   (same folder you pass to -data)
rem  The main program never downloads anything; only this script does,
rem  and only when you run it yourself. Run it again after game patches.
rem ============================================================
setlocal
set "URL=https://raw.githubusercontent.com/ao-data/ao-bin-dumps/master/formatted/items.txt"
set "DATA=%~1"
if "%DATA%"=="" set "DATA=%APPDATA%\AlbionMarketDataClient\data"
set "TMP_FILE=%DATA%\items.txt.tmp"

if not exist "%DATA%" mkdir "%DATA%"

echo Downloading items.txt ...
powershell -NoProfile -ExecutionPolicy Bypass -Command "[Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12; Invoke-WebRequest -UseBasicParsing -Uri '%URL%' -OutFile '%TMP_FILE%'" || goto :fail

rem Sanity check: the real file is hundreds of KB. Do not overwrite if it is too small.
for %%F in ("%TMP_FILE%") do set "SIZE=%%~zF"
if %SIZE% LSS 100000 (echo [X] Downloaded file is too small (%SIZE% bytes), aborted. & del "%TMP_FILE%" & goto :fail)

move /y "%TMP_FILE%" "%DATA%\items.txt" >nul || goto :fail
echo.
echo Done: %DATA%\items.txt
echo The program reads this file automatically; no restart needed if it is already running.
pause
exit /b 0

:fail
echo.
echo Could not get items.txt. Download it manually from:
echo   %URL%
echo and save it as %DATA%\items.txt
pause
exit /b 1

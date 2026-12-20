@echo off
rem ============================================================
rem  Build Albion Market Toolkit (Windows CMD)
rem  Adjust the 3 paths below if your installs live elsewhere.
rem  Use forward slashes (/) in NPCAP_SDK.
rem ============================================================
set "GO_BIN=C:\Program Files\Go\bin"
set "GCC_BIN=C:\msys64\ucrt64\bin"
set "NPCAP_SDK=C:/npcap-sdk"

set "PATH=%GO_BIN%;%GCC_BIN%;%PATH%"
set CGO_ENABLED=1
set "CGO_CFLAGS=-I%NPCAP_SDK%/Include"
set "CGO_LDFLAGS=-L%NPCAP_SDK%/Lib/x64"

where go >nul 2>nul || (echo [X] Go not found. Check GO_BIN. & goto :fail)
where gcc >nul 2>nul || (echo [X] gcc not found. Check GCC_BIN / install MSYS2 gcc. & goto :fail)
if not exist "%NPCAP_SDK%/Include/pcap.h" (echo [X] Npcap SDK not found at %NPCAP_SDK% & goto :fail)

echo [1/2] go mod tidy
go mod tidy || goto :fail
echo [2/2] go build
go build -trimpath -o albion-market-toolkit.exe . || goto :fail

echo.
echo Done: albion-market-toolkit.exe
echo Run it with: albion-market-toolkit.exe
pause
exit /b 0

:fail
echo.
echo Build failed. Check the error above.
pause
exit /b 1

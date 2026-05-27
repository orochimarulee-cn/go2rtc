@echo off
REM Build go2rtc for Windows 7 compatibility
REM Requires Go 1.20.14

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

REM Use China Go proxy mirror for faster downloads
if "%GOPROXY%"=="" set GOPROXY=https://goproxy.cn,direct

echo Building go2rtc for Windows 7 (Go 1.20)...
echo GOPROXY=%GOPROXY%
go build -ldflags="-s -w" -o go2rtc-win7.exe .

if %ERRORLEVEL% EQU 0 (
    echo Build successful: go2rtc-win7.exe
) else (
    echo Build failed! Make sure Go 1.20.14 is installed.
    echo Download: https://go.dev/dl/go1.20.14.windows-amd64.msi
    exit /b 1
)

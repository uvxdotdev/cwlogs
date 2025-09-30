@echo off
setlocal enabledelayedexpansion

REM Build script for cwlogs - CloudWatch Logs TUI (Windows)
REM Builds optimized binaries for all supported platforms

echo Building cwlogs...
echo.

REM Get version info (fallback to "dev" if git not available)
for /f %%i in ('git describe --tags --always --dirty 2^>nul') do set VERSION=%%i
if "%VERSION%"=="" set VERSION=dev

REM Get build time
for /f "tokens=1-4 delims=/ " %%i in ('date /t') do set BUILD_DATE=%%k-%%i-%%j
for /f "tokens=1-2 delims=: " %%i in ('time /t') do set BUILD_TIME=%%i:%%j
set BUILD_TIMESTAMP=%BUILD_DATE%_%BUILD_TIME%

echo Building cwlogs v%VERSION%
echo Build time: %BUILD_TIMESTAMP%
echo.

REM Clean previous builds
if exist dist rmdir /s /q dist
mkdir dist

REM Build flags
set LDFLAGS=-s -w -X main.version=%VERSION% -X main.buildTime=%BUILD_TIMESTAMP%

REM Build for Windows x86
echo Building for windows/386...
mkdir dist\windows-x86
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=386
go build -ldflags="%LDFLAGS%" -o dist\windows-x86\cwlogs.exe .
if errorlevel 1 (
    echo Failed to build for windows/386
    exit /b 1
)
echo   [32m✓ windows-x86/cwlogs.exe[0m

REM Build for Windows x64
echo Building for windows/amd64...
mkdir dist\windows-x64
set GOARCH=amd64
go build -ldflags="%LDFLAGS%" -o dist\windows-x64\cwlogs.exe .
if errorlevel 1 (
    echo Failed to build for windows/amd64
    exit /b 1
)
echo   [32m✓ windows-x64/cwlogs.exe[0m

REM Build for Linux x86
echo Building for linux/386...
mkdir dist\linux-x86
set GOOS=linux
set GOARCH=386
go build -ldflags="%LDFLAGS%" -o dist\linux-x86\cwlogs .
if errorlevel 1 (
    echo Failed to build for linux/386
    exit /b 1
)
echo   [32m✓ linux-x86/cwlogs[0m

REM Build for Linux x64
echo Building for linux/amd64...
mkdir dist\linux-x64
set GOARCH=amd64
go build -ldflags="%LDFLAGS%" -o dist\linux-x64\cwlogs .
if errorlevel 1 (
    echo Failed to build for linux/amd64
    exit /b 1
)
echo   [32m✓ linux-x64/cwlogs[0m

REM Build for macOS Intel
echo Building for darwin/amd64...
mkdir dist\darwin-x64
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="%LDFLAGS%" -o dist\darwin-x64\cwlogs .
if errorlevel 1 (
    echo Failed to build for darwin/amd64
    exit /b 1
)
echo   [32m✓ darwin-x64/cwlogs[0m

REM Build for macOS Apple Silicon
echo Building for darwin/arm64...
mkdir dist\darwin-arm64
set GOARCH=arm64
go build -ldflags="%LDFLAGS%" -o dist\darwin-arm64\cwlogs .
if errorlevel 1 (
    echo Failed to build for darwin/arm64
    exit /b 1
)
echo   [32m✓ darwin-arm64/cwlogs[0m

echo.
echo [32mBuild completed successfully![0m
echo.
echo [34mAvailable binaries:[0m
dir /s dist\cwlogs* | findstr /v "Directory"
echo.
echo [34mTo run on different platforms:[0m
echo   [33mWindows:[0m dist\windows-x64\cwlogs.exe
echo   [33mLinux:[0m   dist\linux-x64\cwlogs
echo   [33mmacOS:[0m   dist\darwin-arm64\cwlogs (Apple Silicon)
echo   [33mmacOS:[0m   dist\darwin-x64\cwlogs (Intel)
echo.
echo [34mPrerequisites:[0m AWS credentials configured
echo [34mPermissions needed:[0m logs:DescribeLogGroups, logs:DescribeLogStreams, logs:GetLogEvents

endlocal

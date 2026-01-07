@echo off
REM Build script with copyright protection
REM Usage: build.bat [version]

setlocal enabledelayedexpansion

set VERSION=%1
if "%VERSION%"=="" set VERSION=1.0.0

REM Get build time in UTC format (YYYY-MM-DDTHH:MM:SSZ)
for /f %%I in ('powershell -Command "(Get-Date).ToUniversalTime().ToString(\"yyyy-MM-ddTHH:mm:ssZ\")"') do set BUILD_TIME=%%I

echo Building URL Shortener with copyright protection...
echo Version: %VERSION%
echo Build Time: %BUILD_TIME%
echo.

set LDFLAGS=-X "main.buildCopyright=Copyright (c) 2024 Fluxor Framework. All Rights Reserved." -X "main.buildLicense=Proprietary - Unauthorized copying, modification, or distribution is prohibited." -X "main.buildVersion=%VERSION%" -X "main.buildTime=%BUILD_TIME%" -s -w

go build -ldflags "%LDFLAGS%" -o url-shortener.exe .

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ✓ Build complete: url-shortener.exe
    echo ✓ Copyright information embedded in binary
    echo.
    echo To run: url-shortener.exe
) else (
    echo.
    echo ✗ Build failed
    exit /b 1
)

endlocal


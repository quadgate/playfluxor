@echo off
REM Set port (default is 8080)
set PORT=8080

REM Set database path (default is urlshortener.db)
set DB_PATH=urlshortener.db

REM build
cd examples\url-shortener
call build.bat
if %ERRORLEVEL% NEQ 0 (
    echo Build failed
    exit /b 1
)

REM back to root
cd ..\..

REM Run app
examples\url-shortener\url-shortener.exe


@echo off
REM LPost Automatic Git Commit & Push with Auto-Generated Change Notes
REM Owner: Liliana Roksanne Diaz Maldonado
REM Modified: 2026-12-01

setlocal EnableExtensions
chcp 65001 >nul 2>&1
set "SCRIPT_DIR=%~dp0"
set "PS_SCRIPT=%SCRIPT_DIR%scripts\auto_commit_push.ps1"

if not exist "%PS_SCRIPT%" (
    echo [LPOST // GIT AUTO-PUSH] ERROR: Falta el script "%PS_SCRIPT%"
    pause
    exit /b 1
)

powershell -NoProfile -ExecutionPolicy Bypass -File "%PS_SCRIPT%" %*
set "EXIT_CODE=%ERRORLEVEL%"

echo %* | findstr /I /C:"--no-pause" >nul 2>&1
if errorlevel 1 (
    echo.
    pause
)

exit /b %EXIT_CODE%

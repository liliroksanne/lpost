@echo off
REM LPost Global Windows Smart Runner
REM Owner: Liliana Roksanne Diaz Maldonado
REM Modified: 2026-12-01

setlocal EnableExtensions
set "SCRIPT_DIR=%~dp0"
set "PS_RUNNER=%SCRIPT_DIR%scripts\runner.ps1"

if not exist "%PS_RUNNER%" (
    echo [LPOST // RUNNER] ERROR: Missing orchestrator script: "%PS_RUNNER%"
    exit /b 1
)

powershell -NoProfile -ExecutionPolicy Bypass -File "%PS_RUNNER%" %*
set "EXIT_CODE=%ERRORLEVEL%"
exit /b %EXIT_CODE%

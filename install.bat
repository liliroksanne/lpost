@echo off
REM LPost Simple Windows Installer Entrypoint
REM Owner: Liliana Roksanne Diaz Maldonado
REM Modified: 2026-12-01
setlocal
chcp 65001 >nul
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\installer.ps1" %*
exit /b %ERRORLEVEL%

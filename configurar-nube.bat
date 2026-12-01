@echo off
REM LPost Foolproof Cloud Backup Setup Wizard (Google Drive / OneDrive / Dropbox)
REM Owner: Liliana Roksanne Diaz Maldonado
REM Modified: 2026-12-01
setlocal
chcp 65001 >nul
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\cloud-setup.ps1" %*
exit /b %ERRORLEVEL%

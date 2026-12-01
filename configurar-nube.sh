#!/usr/bin/env bash
# LPost Guided Linux Cloud Backup Setup Wizard (Google Drive Step-by-Step + OneDrive/Dropbox Guide)
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN="$REPO_ROOT/build/bin/lpost"
if [[ ! -x "$BIN" ]] && command -v lpost >/dev/null 2>&1; then
  BIN="$(command -v lpost)"
fi

open_url() {
  if command -v xdg-open >/dev/null 2>&1; then
    xdg-open "$1" >/dev/null 2>&1 &
  elif command -v open >/dev/null 2>&1; then
    open "$1" >/dev/null 2>&1 &
  else
    echo "Abre esta URL en tu navegador: $1"
  fi
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  echo "LPOST // ASISTENTE FACIL DE RESPALDO EN LA NUBE — Liliana Roksanne Diaz Maldonado"
  echo "Uso: ./configurar-nube.sh [--status] [--help]"
  exit 0
fi

if [[ ! -x "$BIN" ]]; then
  echo "// Compilando LPost primero..."
  bash "$REPO_ROOT/run.sh" --no-launch
  BIN="$REPO_ROOT/build/bin/lpost"
fi

if [[ "${1:-}" == "--status" ]]; then
  "$BIN" sync status
  exit 0
fi

echo ""
echo "================================================================================"
echo "  LPOST // ASISTENTE FACIL DE RESPALDO EN LA NUBE (GOOGLE DRIVE / ONEDRIVE)"
echo "  Autora y Propietaria Unica: Liliana Roksanne Diaz Maldonado"
echo "================================================================================"
echo ""
echo "PASO 1: Habilitar Google Drive API (crea proyecto LPost y presiona HABILITAR)."
read -rp "Presiona ENTER para abrir el Paso 1 en tu navegador..."
open_url "https://console.cloud.google.com/apis/library/drive.googleapis.com"
read -rp "Cuando ya este habilitada, presiona ENTER para el Paso 2..."

echo ""
echo "PASO 2: Pantalla de consentimiento -> Externo -> nombre LPost -> agrega TU correo en Usuarios de prueba."
read -rp "Presiona ENTER para abrir el Paso 2 en tu navegador..."
open_url "https://console.cloud.google.com/apis/credentials/consent"
read -rp "Cuando hayas guardado, presiona ENTER para el Paso 3..."

echo ""
echo "PASO 3: Crear ID de cliente OAuth -> Tipo 'App de escritorio' (Desktop app) -> Crear."
read -rp "Presiona ENTER para abrir el Paso 3 en tu navegador..."
open_url "https://console.cloud.google.com/apis/credentials/oauthclient"

echo ""
read -rp "Pega tu Client ID (.apps.googleusercontent.com): " CLIENT_ID
if [[ -z "${CLIENT_ID// }" ]]; then
  echo "No se ingreso Client ID. Saliendo."
  exit 0
fi
read -rp "Client Secret (OPCIONAL, ENTER para omitir): " CLIENT_SECRET

ARGS=(sync config --provider google-drive --client-id "$CLIENT_ID" --auto-sync=true)
if [[ -n "${CLIENT_SECRET// }" ]]; then
  ARGS+=(--client-secret "$CLIENT_SECRET")
fi
"$BIN" "${ARGS[@]}"

read -rp "Iniciar sesion con Google Drive ahora mismo? (s/N): " DO_LOGIN
if [[ "${DO_LOGIN,,}" == "s" || "${DO_LOGIN,,}" == "y" ]]; then
  "$BIN" sync login
fi
echo "[OK] Listo! Abre LPost -> boton 'RESPALDO EN LA NUBE' -> elige tu carpeta."

#!/usr/bin/env bash
# LPost Simple Linux Binary Installer (User-Scope, XDG Desktop Entry + PATH)
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SOURCE_BIN="$REPO_ROOT/build/bin/lpost"
SOURCE_ICON="$REPO_ROOT/build/appicon.png"
SOURCE_LICENSE="$REPO_ROOT/LICENSE"

PREFIX="$HOME/.local"
DO_BUILD=0
DO_UNINSTALL=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --prefix) PREFIX="${2:-$HOME/.local}"; shift 2 ;;
    --build) DO_BUILD=1; shift ;;
    --uninstall) DO_UNINSTALL=1; shift ;;
    -h|--help)
      echo "LPOST // INSTALLER — Author & Sole Owner: Liliana Roksanne Diaz Maldonado"
      echo "Usage: ./install.sh [--build] [--prefix <dir>] [--uninstall]"
      exit 0
      ;;
    *) shift ;;
  esac
done

BIN_DIR="$PREFIX/bin"
SHARE_DIR="$PREFIX/share"
INSTALLED_BIN="$BIN_DIR/lpost"
ICON_DIR="$SHARE_DIR/icons/hicolor/256x256/apps"
ICON_PATH="$ICON_DIR/lpost.png"
DESKTOP_DIR="$SHARE_DIR/applications"
DESKTOP_FILE="$DESKTOP_DIR/lpost.desktop"
LICENSE_DIR="$SHARE_DIR/licenses/lpost"

C_PINK=$'\033[38;2;235;94;155m'
C_PLUM=$'\033[38;2;158;59;107m'
C_OK=$'\033[38;2;31;138;91m'
C_DIM=$'\033[38;2;110;93;104m'
C_RST=$'\033[0m'

detect_locale() {
  local raw="${LPOST_LANG:-${LC_ALL:-${LANG:-en_US}}}"
  raw="$(echo "$raw" | tr '[:upper:]' '[:lower:]')"
  if [[ "$raw" == es* ]]; then echo "es"; else echo "en"; fi
}

LOCALE="$(detect_locale)"

msg() {
  local key="$1"
  if [[ "$LOCALE" == "es" ]]; then
    case "$key" in
      banner_sub)   echo "Instalador Linux | Autora y Propietaria Unica: Liliana Roksanne Diaz Maldonado" ;;
      building)     echo "Binario no encontrado o --build solicitado — compilando LPost..." ;;
      installing)   echo "Instalando binario en:" ;;
      desktop_ok)   echo "Acceso directo XDG creado en:" ;;
      path_tip)     echo "Asegurate de tener $BIN_DIR en tu PATH (agregado a ~/.profile si faltaba)." ;;
      done)         echo "Instalacion completada. Tus datos en ~/.config/LPost se conservan intactos." ;;
      uninstall_ok) echo "LPost desinstalado correctamente. Tus proyectos en ~/.config/LPost NO fueron eliminados." ;;
    esac
  else
    case "$key" in
      banner_sub)   echo "Linux Installer | Author & Sole Owner: Liliana Roksanne Diaz Maldonado" ;;
      building)     echo "Binary missing or --build requested — compiling LPost..." ;;
      installing)   echo "Installing binary into:" ;;
      desktop_ok)   echo "XDG desktop launcher created at:" ;;
      path_tip)     echo "Ensure $BIN_DIR is in your PATH (appended to ~/.profile if missing)." ;;
      done)         echo "Installation complete. Your local data in ~/.config/LPost remains untouched." ;;
      uninstall_ok) echo "LPost uninstalled cleanly. Your local projects in ~/.config/LPost were preserved." ;;
    esac
  fi
}

echo ""
echo "${C_PINK}================================================================================${C_RST}"
echo "${C_PINK}  LPOST // INSTALLER  [LINUX | LOCALE: ${LOCALE}]${C_RST}"
echo "${C_DIM}  $(msg banner_sub)${C_RST}"
echo "${C_PINK}================================================================================${C_RST}"

if [[ "$DO_UNINSTALL" -eq 1 ]]; then
  rm -f "$INSTALLED_BIN" "$ICON_PATH" "$DESKTOP_FILE"
  rm -rf "$LICENSE_DIR"
  echo "${C_OK}[OK] $(msg uninstall_ok)${C_RST}"
  exit 0
fi

if [[ "$DO_BUILD" -eq 1 || ! -x "$SOURCE_BIN" ]]; then
  echo "${C_PLUM}// $(msg building)${C_RST}"
  bash "$REPO_ROOT/run.sh" --no-launch
fi

mkdir -p "$BIN_DIR" "$ICON_DIR" "$DESKTOP_DIR" "$LICENSE_DIR"
echo "${C_PLUM}// $(msg installing) $INSTALLED_BIN${C_RST}"
install -m 755 "$SOURCE_BIN" "$INSTALLED_BIN"

if [[ -f "$SOURCE_ICON" ]]; then
  install -m 644 "$SOURCE_ICON" "$ICON_PATH"
fi
if [[ -f "$SOURCE_LICENSE" ]]; then
  install -m 644 "$SOURCE_LICENSE" "$LICENSE_DIR/LICENSE"
fi

cat > "$DESKTOP_FILE" <<EOF
[Desktop Entry]
Type=Application
Name=LPost
Comment=Local-first API client, QA Automated Flow, Stress Runner & Drive Backup — Liliana Roksanne Diaz Maldonado
Exec=$INSTALLED_BIN --gui
Icon=$ICON_PATH
Terminal=false
Categories=Development;Utility;
EOF

echo "${C_OK}[OK] $(msg desktop_ok) $DESKTOP_FILE${C_RST}"

if [[ ":$PATH:" != *":$BIN_DIR:"* ]]; then
  if [[ -f "$HOME/.profile" ]] && ! grep -q "$BIN_DIR" "$HOME/.profile"; then
    echo "export PATH=\"$BIN_DIR:\$PATH\"" >> "$HOME/.profile"
  fi
  echo "${C_DIM}$(msg path_tip)${C_RST}"
fi

echo ""
echo "${C_OK}[OK] $(msg done)${C_RST}"
echo "${C_DIM}     $INSTALLED_BIN${C_RST}"

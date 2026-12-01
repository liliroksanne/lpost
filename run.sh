#!/usr/bin/env bash
# LPost Global Linux Smart Runner
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
STATE_DIR="$REPO_ROOT/.lpost-state"
HASH_FILE="$STATE_DIR/module-hashes.env"
BINARY_PATH="$REPO_ROOT/build/bin/lpost"
FRONTEND_DIR="$REPO_ROOT/frontend"
CLOUD_DIR="$REPO_ROOT/cloud/lpost"
XAMPP_HTDOCS="${XAMPP_HTDOCS:-/opt/lampp/htdocs}"

PHASE=5
MODE_DEV=0
MODE_BUILD=0
MODE_DEPLOY_API=0
MODE_NO_LAUNCH=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --phase) PHASE="${2:-1}"; shift 2 ;;
    --dev) MODE_DEV=1; shift ;;
    --build) MODE_BUILD=1; shift ;;
    --deploy-api) MODE_DEPLOY_API=1; shift ;;
    --no-launch) MODE_NO_LAUNCH=1; shift ;;
    -h|--help)
      echo "LPOST // RUNNER — Author & Sole Owner: Liliana Roksanne Diaz Maldonado"
      echo "Usage: ./run.sh [--phase <1..6>] [--dev] [--build] [--deploy-api] [--no-launch]"
      exit 0
      ;;
    *) shift ;;
  esac
done

# Canonical Light Cyberpunk Console ANSI colors (#EB5E9B hot pink, #9E3B6B plum).
C_PINK=$'\033[38;2;235;94;155m'
C_PLUM=$'\033[38;2;158;59;107m'
C_OK=$'\033[38;2;31;138;91m'
C_WARN=$'\033[38;2;200;125;24m'
C_ERR=$'\033[38;2;214;54;92m'
C_DIM=$'\033[38;2;110;93;104m'
C_RST=$'\033[0m'

# detect_locale resolves host POSIX locale to es or en.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
detect_locale() {
  local raw="${LPOST_LANG:-${LC_ALL:-${LANG:-en_US}}}"
  raw="$(echo "$raw" | tr '[:upper:]' '[:lower:]')"
  if [[ "$raw" == es* ]]; then
    echo "es"
  else
    echo "en"
  fi
}

LOCALE="$(detect_locale)"

# msg returns localized console copy for Linux runner stages.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
msg() {
  local key="$1"
  if [[ "$LOCALE" == "es" ]]; then
    case "$key" in
      banner_sub)     echo "Ejecutor Global Inteligente | Autora y Propietaria Unica: Liliana Roksanne Diaz Maldonado" ;;
      checking_deps)  echo "Verificando dependencias (Go, Node.js, npm, Wails)..." ;;
      checking_hash)  echo "Escaneando cambios por modulo (frontend/, nucleo Go)..." ;;
      rebuilding)     echo "Cambios detectados o binario ausente — recompilando LPost..." ;;
      up_to_date)     echo "Sin cambios en codigo fuente — reutilizando binario compilado." ;;
      api_notice)     echo "El respaldo en la nube usa Google Drive directamente dentro de LPost." ;;
      api_synced)     echo "Respaldo Drive listo." ;;
      api_no_xampp)   echo "El respaldo en la nube usa Google Drive directamente dentro de LPost." ;;
      bootstrap_hdr)  echo "CONFIGURACION INICIAL DEL ESPACIO DE TRABAJO" ;;
      bootstrap_done) echo "Configuracion local guardada de forma segura." ;;
      launching_gui)  echo "Iniciando espacio de trabajo LPost..." ;;
      build_done)     echo "Compilacion finalizada correctamente. Binario listo en:" ;;
    esac
  else
    case "$key" in
      banner_sub)     echo "Global Smart Runner | Author & Sole Owner: Liliana Roksanne Diaz Maldonado" ;;
      checking_deps)  echo "Checking toolchain dependencies (Go, Node.js, npm, Wails)..." ;;
      checking_hash)  echo "Scanning module changes (frontend/, Go core, cloud/lpost/)..." ;;
      rebuilding)     echo "Source changes detected or binary missing — compiling LPost..." ;;
      up_to_date)     echo "No source changes detected — reusing compiled LPost binary." ;;
      api_notice)     echo "NOTICE: Changes detected in cloud/lpost/ — PHP Cloud APIs & panel will be updated in XAMPP htdocs/lpost." ;;
      api_synced)     echo "Cloud APIs synchronized into:" ;;
      api_no_xampp)   echo "XAMPP htdocs directory not found. Install XAMPP (latest PHP version) and re-run with --deploy-api." ;;
      bootstrap_hdr)  echo "FIRST-TIME AES-256 CONFIGURATION BOOTSTRAP" ;;
      bootstrap_done) echo "Local configuration encrypted with AES-256-GCM and saved successfully." ;;
      launching_gui)  echo "Launching LPost Desktop Workspace..." ;;
      build_done)     echo "Build completed cleanly. Binary ready at:" ;;
    esac
  fi
}

# hash_paths computes a deterministic SHA-256 checksum for a directory/file set.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
hash_paths() {
  local hasher="sha256sum"
  command -v sha256sum >/dev/null 2>&1 || hasher="shasum -a 256"
  find "$@" -type f \
    -not -path "*/node_modules/*" \
    -not -path "*/dist/*" \
    -not -path "*/wailsjs/*" 2>/dev/null \
    | LC_ALL=C sort \
    | xargs -r $hasher 2>/dev/null \
    | $hasher | awk '{print $1}'
}

# ensure_deps verifies Go, Node.js, npm, Wails CLI, and frontend node_modules.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
ensure_deps() {
  export PATH="$HOME/go/bin:/usr/local/go/bin:$PATH"
  echo "${C_PLUM}// $(msg checking_deps)${C_RST}"

  if ! command -v go >/dev/null 2>&1; then
    echo "${C_ERR}[MISSING] Go not found. Install via your package manager (e.g., sudo apt install golang-go) or https://go.dev/dl/${C_RST}"
    exit 1
  fi
  echo "${C_OK}[OK]${C_RST} $(go version)"

  if ! command -v node >/dev/null 2>&1 || ! command -v npm >/dev/null 2>&1; then
    echo "${C_ERR}[MISSING] Node.js / npm not found. Install Node.js LTS via https://nodejs.org/${C_RST}"
    exit 1
  fi
  echo "${C_OK}[OK]${C_RST} node $(node -v) / npm $(npm -v)"

  if ! command -v wails >/dev/null 2>&1; then
    echo "${C_WARN}-> Installing Wails CLI...${C_RST}"
    go install github.com/wailsapp/wails/v2/cmd/wails@latest
  fi

  if [[ ! -d "$FRONTEND_DIR/node_modules" ]]; then
    (cd "$FRONTEND_DIR" && npm install)
  fi
}

# sync_cloud_api alerts the user and copies modified cloud/lpost/ PHP assets to XAMPP htdocs/lpost.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
sync_cloud_api() {
  local curr="$1"
  local prev="$2"
  if [[ ! -d "$CLOUD_DIR" ]] || [[ -z "$(find "$CLOUD_DIR" -type f \( -name '*.php' -o -name '*.html' -o -name '*.css' \) 2>/dev/null)" ]]; then
    return
  fi
  if [[ "$MODE_DEPLOY_API" -eq 1 || "$curr" != "$prev" ]]; then
    echo ""
    echo "${C_PINK}********************************************************************************${C_RST}"
    echo "${C_PINK}  LPOST // CLOUD API UPDATE NOTICE${C_RST}"
    echo "${C_WARN}  $(msg api_notice)${C_RST}"
    echo "${C_PINK}********************************************************************************${C_RST}"
    if [[ ! -d "$XAMPP_HTDOCS" ]]; then
      echo "${C_WARN}$(msg api_no_xampp) ($XAMPP_HTDOCS)${C_RST}"
      return
    fi
    mkdir -p "$XAMPP_HTDOCS/lpost"
    cp -R "$CLOUD_DIR/." "$XAMPP_HTDOCS/lpost/"
    echo "${C_OK}[OK]${C_RST} $(msg api_synced) $XAMPP_HTDOCS/lpost"
  fi
}

# run_bootstrap prompts interactively on first run to initialize AES-256 encrypted config.enc.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
run_bootstrap() {
  if [[ ! -t 0 ]]; then return; fi
  if "$BINARY_PATH" config status 2>/dev/null | grep -q '"initialized": true'; then
    return
  fi
  echo ""
  echo "${C_PINK}// $(msg bootstrap_hdr)${C_RST}"
  read -r -p "USERNAME [admin]: " user
  user="${user:-admin}"
  read -r -s -p "PASSWORD (min 4 chars): " pass
  echo ""
  pass="${pass:-lpost1234}"
  read -r -p "INITIAL API BASE URL [http://localhost:8080]: " base_url
  base_url="${base_url:-http://localhost:8080}"
  read -r -p "LOCAL SERVER API PORT [8787]: " port
  port="${port:-8787}"

  "$BINARY_PATH" init --username "$user" --password "$pass" --base-url "$base_url" --port "$port" --lang auto >/dev/null
  echo "${C_OK}[OK]${C_RST} $(msg bootstrap_done)"
}

echo ""
echo "${C_PINK}================================================================================${C_RST}"
echo "${C_PINK}  LPOST // RUNNER${C_RST}  ${C_PLUM}[PHASE $PHASE | LOCALE: $LOCALE]${C_RST}"
echo "${C_DIM}  $(msg banner_sub)${C_RST}"
echo "${C_PINK}================================================================================${C_RST}"

ensure_deps

if [[ "$MODE_DEV" -eq 1 ]]; then
  cd "$REPO_ROOT"
  exec wails dev
fi

echo "${C_PLUM}// $(msg checking_hash)${C_RST}"
PREV_FRONTEND=""
PREV_GO=""
PREV_CLOUD=""
if [[ -f "$HASH_FILE" ]]; then
  # shellcheck disable=SC1090
  source "$HASH_FILE"
fi

CURR_FRONTEND="$(hash_paths "$FRONTEND_DIR")"
CURR_GO="$(hash_paths "$REPO_ROOT/main.go" "$REPO_ROOT/go.mod" "$REPO_ROOT/wails.json" "$REPO_ROOT/internal")"
CURR_CLOUD=""
if [[ -d "$CLOUD_DIR" ]]; then
  CURR_CLOUD="$(hash_paths "$CLOUD_DIR")"
fi

if [[ "$MODE_BUILD" -eq 1 || "$CURR_FRONTEND" != "$PREV_FRONTEND" || ! -f "$FRONTEND_DIR/dist/index.html" ]]; then
  echo "${C_WARN}-> $(msg rebuilding)${C_RST}"
  (cd "$FRONTEND_DIR" && npm run build)
fi

if [[ "$MODE_BUILD" -eq 1 || "$CURR_GO" != "$PREV_GO" || "$CURR_FRONTEND" != "$PREV_FRONTEND" || ! -f "$BINARY_PATH" ]]; then
  mkdir -p "$(dirname "$BINARY_PATH")"
  (cd "$REPO_ROOT" && (wails build -skipbindings -s || go build -tags desktop,production -o "$BINARY_PATH" .))
else
  echo "${C_OK}[OK]${C_RST} $(msg up_to_date)"
fi

sync_cloud_api "$CURR_CLOUD" "$PREV_CLOUD"

mkdir -p "$STATE_DIR"
cat > "$HASH_FILE" <<EOF
PREV_FRONTEND="$CURR_FRONTEND"
PREV_GO="$CURR_GO"
PREV_CLOUD="$CURR_CLOUD"
EOF

if [[ "$MODE_BUILD" -eq 1 || "$MODE_NO_LAUNCH" -eq 1 ]]; then
  echo "${C_OK}[OK]${C_RST} $(msg build_done) $BINARY_PATH"
  exit 0
fi

run_bootstrap
echo "${C_PINK}// $(msg launching_gui)${C_RST}"
exec "$BINARY_PATH"

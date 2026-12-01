# LPost Global Windows Smart Runner Orchestrator
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01

param(
    [int]$Phase = 5,
    [switch]$Dev,
    [switch]$Build,
    [switch]$DeployApi,
    [switch]$NoLaunch,
    [switch]$Help
)

$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)

# Support POSIX-style double-dash flags forwarded from run.bat (e.g., --dev, --build, --deploy-api, --phase 1).
for ($i = 0; $i -lt $args.Count; $i++) {
    switch ($args[$i].ToLowerInvariant()) {
        '--dev'        { $Dev = $true }
        '--build'      { $Build = $true }
        '--deploy-api' { $DeployApi = $true }
        '--no-launch'  { $NoLaunch = $true }
        '--help'       { $Help = $true }
        '-h'           { $Help = $true }
        '--phase' {
            if ($i + 1 -lt $args.Count) {
                $Phase = [int]$args[$i + 1]
                $i++
            }
        }
    }
}

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$StateDir = Join-Path $RepoRoot '.lpost-state'
$HashFile = Join-Path $StateDir 'module-hashes.json'
$BinaryPath = Join-Path $RepoRoot 'build\bin\lpost.exe'
$FrontendDir = Join-Path $RepoRoot 'frontend'
$CloudDir = Join-Path $RepoRoot 'cloud\lpost'
$XamppHtdocs = if ($env:XAMPP_HTDOCS) { $env:XAMPP_HTDOCS } else { 'C:\xampp\htdocs' }

# Canonical Light Cyberpunk Console ANSI colors (#EB5E9B hot pink, #9E3B6B plum, semantic statuses).
$ESC = [char]27
$C_PINK = "$ESC[38;2;235;94;155m"
$C_PLUM = "$ESC[38;2;158;59;107m"
$C_OK   = "$ESC[38;2;31;138;91m"
$C_WARN = "$ESC[38;2;200;125;24m"
$C_ERR  = "$ESC[38;2;214;54;92m"
$C_DIM  = "$ESC[38;2;110;93;104m"
$C_RST  = "$ESC[0m"

# Get-RunnerLocale detects host Windows UI culture and normalizes to es or en.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Get-RunnerLocale {
    $raw = if ($env:LPOST_LANG) { $env:LPOST_LANG } else { (Get-UICulture).Name }
    if ($raw -and $raw.ToLowerInvariant().StartsWith('es')) { return 'es' }
    return 'en'
}

$Lang = Get-RunnerLocale

# T resolves localized runner messages with zero hardcoded output duplication.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function T([string]$Key) {
    $en = @{
        banner_sub      = 'Global Smart Runner | Author & Sole Owner: Liliana Roksanne Diaz Maldonado'
        checking_deps   = 'Checking toolchain dependencies (Go, Node.js, npm, Wails)...'
        installing_dep  = 'Missing dependency detected — installing automatically:'
        dep_ok          = 'Dependency verified:'
        dep_manual      = 'Automatic installation requires elevation or manual setup:'
        checking_hash   = 'Scanning module changes (frontend/, Go core)...'
        rebuilding      = 'Source changes detected or binary missing — compiling LPost...'
        up_to_date      = 'No source changes detected — reusing compiled LPost binary.'
        npm_install     = 'Installing frontend npm dependencies...'
        frontend_build  = 'Compiling Vue 3 frontend bundle...'
        go_build        = 'Compiling Go + Wails desktop & CLI binary...'
        api_notice      = 'Cloud backup uses Google Drive directly inside LPost — no external PHP/XAMPP deployment required.'
        api_synced      = 'Cloud backup ready.'
        api_no_xampp    = 'Cloud backup uses Google Drive directly inside LPost.'
        api_empty       = 'Cloud backup uses Google Drive directly inside LPost.'
        bootstrap_hdr   = 'INITIAL LOCAL WORKSPACE CONFIGURATION'
        bootstrap_done  = 'Local configuration saved securely.'
        launching_gui   = 'Launching LPost Desktop Workspace...'
        launching_dev   = 'Starting Wails hot-reload dev session...'
        build_done      = 'Build completed cleanly. Binary ready at:'
    }
    $es = @{
        banner_sub      = 'Ejecutor Global Inteligente | Autora y Propietaria Unica: Liliana Roksanne Diaz Maldonado'
        checking_deps   = 'Verificando dependencias del entorno (Go, Node.js, npm, Wails)...'
        installing_dep  = 'Dependencia faltante detectada — instalando automaticamente:'
        dep_ok          = 'Dependencia verificada:'
        dep_manual      = 'La instalacion automatica requiere elevacion o instalacion manual:'
        checking_hash   = 'Escaneando cambios por modulo (frontend/, nucleo Go)...'
        rebuilding      = 'Cambios detectados o binario ausente — recompilando LPost...'
        up_to_date      = 'Sin cambios en codigo fuente — reutilizando binario compilado.'
        npm_install     = 'Instalando dependencias npm del frontend...'
        frontend_build  = 'Compilando frontend Vue 3...'
        go_build        = 'Compilando binario Go + Wails (GUI y CLI)...'
        api_notice      = 'El respaldo en la nube se configura directamente con Google Drive dentro de LPost.'
        api_synced      = 'Respaldo en Drive listo.'
        api_no_xampp    = 'El respaldo en la nube usa Google Drive directamente desde LPost.'
        api_empty       = 'El respaldo en la nube usa Google Drive directamente desde LPost.'
        bootstrap_hdr   = 'CONFIGURACION INICIAL DEL ESPACIO DE TRABAJO'
        bootstrap_done  = 'Configuracion local guardada de forma segura.'
        launching_gui   = 'Iniciando espacio de trabajo LPost...'
        launching_dev   = 'Iniciando sesion Wails dev con recarga en vivo...'
        build_done      = 'Compilacion finalizada correctamente. Binario listo en:'
    }
    $dict = if ($Lang -eq 'es') { $es } else { $en }
    return $dict[$Key]
}

# Write-Banner prints the Light Cyberpunk Console header crediting Liliana Roksanne Diaz Maldonado.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Write-Banner {
    Write-Host ""
    Write-Host "${C_PINK}================================================================================${C_RST}"
    Write-Host "${C_PINK}  LPOST // RUNNER${C_RST}  ${C_PLUM}[PHASE $Phase | LOCALE: $Lang]${C_RST}"
    Write-Host "${C_DIM}  $(T 'banner_sub')${C_RST}"
    Write-Host "${C_PINK}================================================================================${C_RST}"
}

# Refresh-ToolPath prepends standard Go, Node.js, and GOPATH/bin folders to the current session PATH.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Refresh-ToolPath {
    $candidates = @(
        'C:\Program Files\Go\bin',
        'C:\Program Files\nodejs',
        (Join-Path $env:USERPROFILE 'go\bin')
    )
    foreach ($dir in $candidates) {
        if ((Test-Path $dir) -and ($env:PATH -notlike "*$dir*")) {
            $env:PATH = "$dir;$env:PATH"
        }
    }
}

# Ensure-Dependencies detects Go, Node, npm, Wails, and node_modules, installing missing items when possible.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Ensure-Dependencies {
    Write-Host "${C_PLUM}// $(T 'checking_deps')${C_RST}"
    Refresh-ToolPath

    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        Write-Host "${C_WARN}-> $(T 'installing_dep') Go (GoLang.Go)${C_RST}"
        if (Get-Command winget -ErrorAction SilentlyContinue) {
            winget install --id GoLang.Go --exact --silent --accept-package-agreements --accept-source-agreements
            Refresh-ToolPath
        }
        if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
            Write-Host "${C_ERR}$(T 'dep_manual') https://go.dev/dl/${C_RST}"
            exit 1
        }
    }
    Write-Host "${C_OK}[OK]${C_RST} $(T 'dep_ok') $((go version))"

    if (-not (Get-Command node -ErrorAction SilentlyContinue)) {
        Write-Host "${C_WARN}-> $(T 'installing_dep') Node.js LTS (OpenJS.NodeJS.LTS)${C_RST}"
        if (Get-Command winget -ErrorAction SilentlyContinue) {
            winget install --id OpenJS.NodeJS.LTS --exact --silent --accept-package-agreements --accept-source-agreements
            Refresh-ToolPath
        }
        if (-not (Get-Command node -ErrorAction SilentlyContinue)) {
            Write-Host "${C_ERR}$(T 'dep_manual') https://nodejs.org/${C_RST}"
            exit 1
        }
    }
    Write-Host "${C_OK}[OK]${C_RST} $(T 'dep_ok') node $(node -v) / npm $(npm.cmd -v)"

    if (-not (Get-Command wails -ErrorAction SilentlyContinue)) {
        Write-Host "${C_WARN}-> $(T 'installing_dep') Wails CLI${C_RST}"
        go install github.com/wailsapp/wails/v2/cmd/wails@latest
        Refresh-ToolPath
    }
    if (Get-Command wails -ErrorAction SilentlyContinue) {
        Write-Host "${C_OK}[OK]${C_RST} $(T 'dep_ok') wails CLI"
    }

    $nodeModules = Join-Path $FrontendDir 'node_modules'
    if (-not (Test-Path $nodeModules)) {
        Write-Host "${C_WARN}-> $(T 'npm_install')${C_RST}"
        Push-Location $FrontendDir
        try {
            npm.cmd install
        } finally {
            Pop-Location
        }
    }
}

# Get-TreeHash computes a deterministic SHA-256 fingerprint across a set of paths, ignoring build/vendor dirs.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Get-TreeHash([string[]]$Paths, [string[]]$ExcludeDirs) {
    $files = New-Object System.Collections.Generic.List[string]
    foreach ($p in $Paths) {
        if (-not (Test-Path $p)) { continue }
        $item = Get-Item $p
        if (-not $item.PSIsContainer) {
            $files.Add($item.FullName)
            continue
        }
        Get-ChildItem -Path $p -Recurse -File | ForEach-Object {
            $full = $_.FullName
            $skip = $false
            foreach ($ex in $ExcludeDirs) {
                if ($full -like "*\$ex\*") { $skip = $true; break }
            }
            if (-not $skip) { $files.Add($full) }
        }
    }
    $sorted = $files | Sort-Object
    $sb = New-Object System.Text.StringBuilder
    foreach ($f in $sorted) {
        $rel = $f.Substring($RepoRoot.Length)
        $h = (Get-FileHash -Path $f -Algorithm SHA256).Hash
        [void]$sb.AppendLine("$rel=$h")
    }
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($sb.ToString())
    $sha = [System.Security.Cryptography.SHA256]::Create()
    try {
        return ([System.BitConverter]::ToString($sha.ComputeHash($bytes))).Replace('-', '').ToLowerInvariant()
    } finally {
        $sha.Dispose()
    }
}

# Read-SavedHashes loads previous module checksums from .lpost-state/module-hashes.json.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Read-SavedHashes {
    if (Test-Path $HashFile) {
        try {
            return (Get-Content -Path $HashFile -Raw | ConvertFrom-Json)
        } catch {
            return $null
        }
    }
    return $null
}

# Save-Hashes writes updated module checksums to .lpost-state/module-hashes.json.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Save-Hashes([hashtable]$Hashes) {
    New-Item -ItemType Directory -Path $StateDir -Force | Out-Null
    ($Hashes | ConvertTo-Json -Depth 4) | Set-Content -Path $HashFile -Encoding UTF8
}

# Sync-CloudApiIfChanged notifies the user explicitly and copies cloud/lpost/ into XAMPP htdocs/lpost.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Sync-CloudApiIfChanged([string]$CurrentHash, [string]$PreviousHash) {
    $hasPhpFiles = (Test-Path $CloudDir) -and ((Get-ChildItem -Path $CloudDir -Recurse -File -Include *.php,*.html,*.css,*.js -ErrorAction SilentlyContinue).Count -gt 0)
    if (-not $hasPhpFiles) {
        if ($DeployApi) {
            Write-Host "${C_DIM}// $(T 'api_empty')${C_RST}"
        }
        return
    }
    if ($DeployApi -or ($CurrentHash -ne $PreviousHash)) {
        Write-Host ""
        Write-Host "${C_PINK}********************************************************************************${C_RST}"
        Write-Host "${C_PINK}  LPOST // CLOUD API UPDATE NOTICE${C_RST}"
        Write-Host "${C_WARN}  $(T 'api_notice')${C_RST}"
        Write-Host "${C_PINK}********************************************************************************${C_RST}"
        if (-not (Test-Path $XamppHtdocs)) {
            Write-Host "${C_WARN}$(T 'api_no_xampp') ($XamppHtdocs)${C_RST}"
            return
        }
        $targetDir = Join-Path $XamppHtdocs 'lpost'
        New-Item -ItemType Directory -Path $targetDir -Force | Out-Null
        Copy-Item -Path (Join-Path $CloudDir '*') -Destination $targetDir -Recurse -Force
        Write-Host "${C_OK}[OK]${C_RST} $(T 'api_synced') $targetDir"
    }
}

# Build-Artifacts compiles the Vue 3 frontend and Go/Wails binary cleanly.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Build-Artifacts([bool]$FrontendChanged, [bool]$GoChanged) {
    $distIndex = Join-Path $FrontendDir 'dist\index.html'
    if ($FrontendChanged -or (-not (Test-Path $distIndex))) {
        Write-Host "${C_PLUM}// $(T 'frontend_build')${C_RST}"
        Push-Location $FrontendDir
        try {
            npm.cmd run build
            if ($LASTEXITCODE -ne 0) { throw 'Frontend build failed' }
        } finally {
            Pop-Location
        }
    }

    if ($GoChanged -or $FrontendChanged -or (-not (Test-Path $BinaryPath))) {
        $running = Get-Process -Name 'lpost' -ErrorAction SilentlyContinue
        if ($running) {
            Write-Host "${C_WARN}-> Stopping running lpost.exe before recompiling (local data in AppData is preserved)...${C_RST}"
            $running | Stop-Process -Force -ErrorAction SilentlyContinue
            Start-Sleep -Milliseconds 400
        }
        Write-Host "${C_PLUM}// $(T 'go_build')${C_RST}"
        New-Item -ItemType Directory -Path (Split-Path $BinaryPath -Parent) -Force | Out-Null
        Push-Location $RepoRoot
        try {
            if (Get-Command wails -ErrorAction SilentlyContinue) {
                wails build -skipbindings -s
                if ($LASTEXITCODE -ne 0) {
                    go build -tags desktop,production -o $BinaryPath .
                }
            } else {
                go build -tags desktop,production -o $BinaryPath .
            }
            if ($LASTEXITCODE -ne 0 -or (-not (Test-Path $BinaryPath))) {
                throw 'Go/Wails binary compilation failed'
            }
        } finally {
            Pop-Location
        }
    }
}

# Ensure-InteractiveBootstrap runs first-time AES-256 encrypted configuration setup when config.enc is absent.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Ensure-InteractiveBootstrap {
    $statusJson = & $BinaryPath config status 2>$null
    if (-not $statusJson) { return }
    try {
        $status = $statusJson | ConvertFrom-Json
        if ($status.initialized) { return }
    } catch {
        return
    }

    if ([Console]::IsInputRedirected) { return }

    Write-Host ""
    Write-Host "${C_PINK}// $(T 'bootstrap_hdr')${C_RST}"
    $user = Read-Host 'USERNAME [admin]'
    if ([string]::IsNullOrWhiteSpace($user)) { $user = 'admin' }

    $secPass = Read-Host 'PASSWORD (min 4 chars)' -AsSecureString
    $bstr = [System.Runtime.InteropServices.Marshal]::SecureStringToBSTR($secPass)
    try {
        $plainPass = [System.Runtime.InteropServices.Marshal]::PtrToStringAuto($bstr)
    } finally {
        [System.Runtime.InteropServices.Marshal]::ZeroFreeBSTR($bstr)
    }
    if ([string]::IsNullOrWhiteSpace($plainPass)) { $plainPass = 'lpost1234' }

    $baseUrl = Read-Host 'INITIAL API BASE URL [http://localhost:8080]'
    if ([string]::IsNullOrWhiteSpace($baseUrl)) { $baseUrl = 'http://localhost:8080' }

    $port = Read-Host 'LOCAL SERVER API PORT [8787]'
    if ([string]::IsNullOrWhiteSpace($port)) { $port = '8787' }

    & $BinaryPath init --username $user --password $plainPass --base-url $baseUrl --port $port --lang auto | Out-String | Out-Null
    if ($LASTEXITCODE -eq 0) {
        Write-Host "${C_OK}[OK]${C_RST} $(T 'bootstrap_done')"
    }
}

Write-Banner

if ($Help) {
    Write-Host "Usage: run.bat [--phase <1..6>] [--dev] [--build] [--deploy-api] [--no-launch]"
    exit 0
}

Ensure-Dependencies

if ($Dev) {
    Write-Host "${C_PINK}// $(T 'launching_dev')${C_RST}"
    Push-Location $RepoRoot
    try {
        wails dev
    } finally {
        Pop-Location
    }
    exit $LASTEXITCODE
}

Write-Host "${C_PLUM}// $(T 'checking_hash')${C_RST}"
$saved = Read-SavedHashes
$prevFrontend = if ($saved) { [string]$saved.frontend } else { '' }
$prevGo       = if ($saved) { [string]$saved.go } else { '' }
$prevCloud    = if ($saved) { [string]$saved.cloud } else { '' }

$currFrontend = Get-TreeHash -Paths @($FrontendDir) -ExcludeDirs @('node_modules', 'dist', 'wailsjs')
$currGo       = Get-TreeHash -Paths @(
    (Join-Path $RepoRoot 'main.go'),
    (Join-Path $RepoRoot 'go.mod'),
    (Join-Path $RepoRoot 'go.sum'),
    (Join-Path $RepoRoot 'wails.json'),
    (Join-Path $RepoRoot 'internal')
) -ExcludeDirs @()
$currCloud    = Get-TreeHash -Paths @($CloudDir) -ExcludeDirs @()

$frontendChanged = $Build -or ($currFrontend -ne $prevFrontend)
$goChanged       = $Build -or ($currGo -ne $prevGo)

if ($frontendChanged -or $goChanged -or (-not (Test-Path $BinaryPath))) {
    Write-Host "${C_WARN}-> $(T 'rebuilding')${C_RST}"
    Build-Artifacts -FrontendChanged $frontendChanged -GoChanged $goChanged
} else {
    Write-Host "${C_OK}[OK]${C_RST} $(T 'up_to_date')"
}

Sync-CloudApiIfChanged -CurrentHash $currCloud -PreviousHash $prevCloud

Save-Hashes @{
    frontend = $currFrontend
    go       = $currGo
    cloud    = $currCloud
}

if ($Build -or $NoLaunch) {
    Write-Host "${C_OK}[OK]${C_RST} $(T 'build_done') $BinaryPath"
    exit 0
}

Ensure-InteractiveBootstrap
Write-Host "${C_PINK}// $(T 'launching_gui')${C_RST}"
& $BinaryPath
exit $LASTEXITCODE

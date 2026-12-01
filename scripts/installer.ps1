# LPost Simple Windows Binary Installer (User-Scope, No Admin Required)
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01

param(
    [string]$InstallDir = '',
    [switch]$Build,
    [switch]$NoDesktop,
    [switch]$NoPath,
    [switch]$Uninstall,
    [switch]$Help
)

$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)

for ($i = 0; $i -lt $args.Count; $i++) {
    switch ($args[$i].ToLowerInvariant()) {
        '--build'      { $Build = $true }
        '--no-desktop' { $NoDesktop = $true }
        '--no-path'    { $NoPath = $true }
        '--uninstall'  { $Uninstall = $true }
        '--help'       { $Help = $true }
        '-h'           { $Help = $true }
        '--install-dir' {
            if ($i + 1 -lt $args.Count) {
                $InstallDir = $args[$i + 1]
                $i++
            }
        }
    }
}

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$SourceExe = Join-Path $RepoRoot 'build\bin\lpost.exe'
$SourceLicense = Join-Path $RepoRoot 'LICENSE'
if ([string]::IsNullOrWhiteSpace($InstallDir)) {
    $InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\LPost'
}
$InstalledExe = Join-Path $InstallDir 'lpost.exe'
$AppDataBase = if ($env:APPDATA) { $env:APPDATA } else { Join-Path $env:USERPROFILE 'AppData\Roaming' }
$StartMenuDir = Join-Path $AppDataBase 'Microsoft\Windows\Start Menu\Programs\LPost'
$StartMenuLnk = Join-Path $StartMenuDir 'LPost.lnk'
$DesktopDir = [Environment]::GetFolderPath('Desktop')
if ([string]::IsNullOrWhiteSpace($DesktopDir)) {
    $DesktopDir = Join-Path $env:USERPROFILE 'Desktop'
}
$DesktopLnk = Join-Path $DesktopDir 'LPost.lnk'

$ESC = [char]27
$C_PINK = "$ESC[38;2;235;94;155m"
$C_PLUM = "$ESC[38;2;158;59;107m"
$C_OK   = "$ESC[38;2;31;138;91m"
$C_WARN = "$ESC[38;2;200;125;24m"
$C_DIM  = "$ESC[38;2;110;93;104m"
$C_RST  = "$ESC[0m"

# Get-InstallerLocale detects Windows UI culture and normalizes to es or en.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Get-InstallerLocale {
    $raw = if ($env:LPOST_LANG) { $env:LPOST_LANG } else { (Get-UICulture).Name }
    if ($raw -and $raw.ToLowerInvariant().StartsWith('es')) { return 'es' }
    return 'en'
}

$Lang = Get-InstallerLocale

# T resolves localized installer console messages.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function T([string]$Key) {
    $es = @{
        banner_sub    = 'Instalador Windows | Autora y Propietaria Unica: Liliana Roksanne Diaz Maldonado'
        building      = 'Binario no encontrado o --build solicitado — compilando LPost...'
        copying       = 'Instalando binario en:'
        path_added    = 'Agregado al PATH de usuario (ya puedes ejecutar "lpost" desde cualquier consola).'
        path_exists   = 'La carpeta ya estaba en el PATH de usuario.'
        shortcut_ok   = 'Acceso directo creado:'
        done          = 'Instalacion completada. Tus datos locales en %APPDATA%\LPost se conservan intactos.'
        uninstall_ok  = 'LPost fue desinstalado correctamente. Tus proyectos locales en %APPDATA%\LPost NO fueron eliminados.'
        help_usage    = 'Uso: install.bat [--build] [--install-dir <ruta>] [--no-desktop] [--no-path] [--uninstall]'
    }
    $en = @{
        banner_sub    = 'Windows Installer | Author & Sole Owner: Liliana Roksanne Diaz Maldonado'
        building      = 'Binary missing or --build requested — compiling LPost...'
        copying       = 'Installing binary into:'
        path_added    = 'Added to User PATH (you can now run "lpost" from any terminal).'
        path_exists   = 'Install directory is already in User PATH.'
        shortcut_ok   = 'Shortcut created:'
        done          = 'Installation complete. Your local data in %APPDATA%\LPost remains untouched.'
        uninstall_ok  = 'LPost uninstalled cleanly. Your local projects in %APPDATA%\LPost were preserved.'
        help_usage    = 'Usage: install.bat [--build] [--install-dir <path>] [--no-desktop] [--no-path] [--uninstall]'
    }
    $dict = if ($Lang -eq 'es') { $es } else { $en }
    return $dict[$Key]
}

Write-Host ""
Write-Host "${C_PINK}================================================================================${C_RST}"
Write-Host "${C_PINK}  LPOST // INSTALLER  [WINDOWS | LOCALE: $Lang]${C_RST}"
Write-Host "${C_DIM}  $(T 'banner_sub')${C_RST}"
Write-Host "${C_PINK}================================================================================${C_RST}"

if ($Help) {
    Write-Host "  $(T 'help_usage')"
    exit 0
}

# Remove-UserPathEntry removes InstallDir from the user PATH environment variable.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Remove-UserPathEntry([string]$DirToRemove) {
    $current = [Environment]::GetEnvironmentVariable('Path', 'User')
    if ([string]::IsNullOrWhiteSpace($current)) { return }
    $parts = $current.Split(';') | Where-Object { $_ -and ($_.TrimEnd('\') -ine $DirToRemove.TrimEnd('\')) }
    [Environment]::SetEnvironmentVariable('Path', ($parts -join ';'), 'User')
}

# Add-UserPathEntry appends InstallDir to the user PATH environment variable if absent.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Add-UserPathEntry([string]$DirToAdd) {
    $current = [Environment]::GetEnvironmentVariable('Path', 'User')
    $entries = @()
    if (-not [string]::IsNullOrWhiteSpace($current)) {
        $entries = $current.Split(';') | Where-Object { $_ }
    }
    foreach ($e in $entries) {
        if ($e.TrimEnd('\') -ieq $DirToAdd.TrimEnd('\')) {
            Write-Host "${C_DIM}[OK] $(T 'path_exists')${C_RST}"
            return
        }
    }
    $updated = if ($entries.Count -gt 0) { ($entries + $DirToAdd) -join ';' } else { $DirToAdd }
    [Environment]::SetEnvironmentVariable('Path', $updated, 'User')
    Write-Host "${C_OK}[OK] $(T 'path_added')${C_RST}"
}

# New-WindowsShortcut creates a Windows .lnk shortcut using WScript.Shell.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function New-WindowsShortcut([string]$LinkPath, [string]$TargetExe, [string]$WorkDir) {
    $parent = Split-Path -Parent $LinkPath
    if (-not (Test-Path $parent)) {
        New-Item -ItemType Directory -Path $parent -Force | Out-Null
    }
    $wsh = New-Object -ComObject WScript.Shell
    $sc = $wsh.CreateShortcut($LinkPath)
    $sc.TargetPath = $TargetExe
    $sc.WorkingDirectory = $WorkDir
    $sc.IconLocation = "$TargetExe,0"
    $sc.Description = 'LPost — Liliana Roksanne Diaz Maldonado'
    $sc.Save()
    Write-Host "${C_OK}[OK] $(T 'shortcut_ok') $LinkPath${C_RST}"
}

if ($Uninstall) {
    if (Test-Path $StartMenuDir) { Remove-Item -Recurse -Force $StartMenuDir -ErrorAction SilentlyContinue }
    if (Test-Path $DesktopLnk)   { Remove-Item -Force $DesktopLnk -ErrorAction SilentlyContinue }
    if (Test-Path $InstallDir)   { Remove-Item -Recurse -Force $InstallDir -ErrorAction SilentlyContinue }
    if (-not $NoPath)            { Remove-UserPathEntry $InstallDir }
    Write-Host "${C_OK}[OK] $(T 'uninstall_ok')${C_RST}"
    exit 0
}

if ($Build -or -not (Test-Path $SourceExe)) {
    Write-Host "${C_PLUM}// $(T 'building')${C_RST}"
    & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $RepoRoot 'scripts\runner.ps1') --no-launch
    if ($LASTEXITCODE -ne 0) {
        throw "Build failed before install (exit $LASTEXITCODE)"
    }
}

if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

Write-Host "${C_PLUM}// $(T 'copying') $InstallDir${C_RST}"
Copy-Item -Path $SourceExe -Destination $InstalledExe -Force
if (Test-Path $SourceLicense) {
    Copy-Item -Path $SourceLicense -Destination (Join-Path $InstallDir 'LICENSE') -Force
}

if (-not $NoPath) {
    Add-UserPathEntry $InstallDir
}

New-WindowsShortcut -LinkPath $StartMenuLnk -TargetExe $InstalledExe -WorkDir $InstallDir
if (-not $NoDesktop) {
    New-WindowsShortcut -LinkPath $DesktopLnk -TargetExe $InstalledExe -WorkDir $InstallDir
}

Write-Host ""
Write-Host "${C_OK}[OK] $(T 'done')${C_RST}"
Write-Host "${C_DIM}     $InstalledExe${C_RST}"

# LPost Guided Cloud Backup Setup Wizard (Google Drive Step-by-Step + OneDrive/Dropbox Guide)
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01

param(
    [switch]$Status,
    [switch]$Help
)

$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)

for ($i = 0; $i -lt $args.Count; $i++) {
    switch ($args[$i].ToLowerInvariant()) {
        '--status' { $Status = $true }
        '--help'   { $Help = $true }
        '-h'       { $Help = $true }
    }
}

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$LocalExe = Join-Path $RepoRoot 'build\bin\lpost.exe'
$InstalledExe = Join-Path $env:LOCALAPPDATA 'Programs\LPost\lpost.exe'
$ExePath = if (Test-Path $LocalExe) { $LocalExe } elseif (Test-Path $InstalledExe) { $InstalledExe } else { '' }

$ESC = [char]27
$C_PINK = "$ESC[38;2;235;94;155m"
$C_PLUM = "$ESC[38;2;158;59;107m"
$C_OK   = "$ESC[38;2;31;138;91m"
$C_WARN = "$ESC[38;2;200;125;24m"
$C_DIM  = "$ESC[38;2;110;93;104m"
$C_RST  = "$ESC[0m"

Write-Host ""
Write-Host "${C_PINK}================================================================================${C_RST}"
Write-Host "${C_PINK}  LPOST // ASISTENTE FACIL DE RESPALDO EN LA NUBE (GOOGLE DRIVE / ONEDRIVE)${C_RST}"
Write-Host "${C_DIM}  Autora y Propietaria Unica: Liliana Roksanne Diaz Maldonado${C_RST}"
Write-Host "${C_PINK}================================================================================${C_RST}"

if ($Help) {
    Write-Host "  Uso: configurar-nube.bat [--status] [--help]"
    Write-Host "  Sin argumentos abre el asistente interactivo paso a paso para Google Drive."
    exit 0
}

if ([string]::IsNullOrWhiteSpace($ExePath)) {
    Write-Host "${C_WARN}[!] No se encontro lpost.exe compilado. Compilando primero con run.bat --no-launch...${C_RST}"
    & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $RepoRoot 'scripts\runner.ps1') --no-launch
    $ExePath = $LocalExe
}

if ($Status) {
    & $ExePath sync status | Out-String | Write-Host
    exit 0
}

# Start-GoogleDriveWizard guides the user step by step through enabling Drive API, creating a Desktop OAuth Client ID, saving it, and signing in.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Start-GoogleDriveWizard {
    Write-Host ""
    Write-Host "${C_PINK}--- CONFIGURACION FACIL DE GOOGLE DRIVE (3 PASOS RAPIDOS) ---${C_RST}"
    Write-Host "No necesitas programar nada. Este asistente abrira cada pantalla en tu navegador."
    Write-Host ""

    Write-Host "${C_PLUM}[PASO 1 DE 3] Habilitar Google Drive API${C_RST}"
    Write-Host "  1. En la pagina que se va a abrir, inicia sesion con tu cuenta de Google."
    Write-Host "  2. Arriba crea un proyecto llamado 'LPost' (o selecciona uno que ya tengas)."
    Write-Host "  3. Dale clic al boton azul 'HABILITAR' (Enable) en Google Drive API."
    Read-Host "  Presiona ENTER para abrir el PASO 1 en tu navegador"
    Start-Process "https://console.cloud.google.com/apis/library/drive.googleapis.com"
    Read-Host "  Cuando ya le hayas dado HABILITAR, presiona ENTER para seguir al Paso 2"

    Write-Host ""
    Write-Host "${C_PLUM}[PASO 2 DE 3] Autorizar tu propio correo en la pantalla de consentimiento${C_RST}"
    Write-Host "  1. Elige 'Externo' (External) -> Crear."
    Write-Host "  2. Nombre de la app: LPost  |  Correo de asistencia y desarrollador: TU correo."
    Write-Host "  3. En la seccion 'Usuarios de prueba' (Test users) dale '+ ADD USERS' y agrega TU PROPIO CORREO."
    Write-Host "  4. Dale Guardar y continuar hasta terminar."
    Read-Host "  Presiona ENTER para abrir el PASO 2 en tu navegador"
    Start-Process "https://console.cloud.google.com/apis/credentials/consent"
    Read-Host "  Cuando ya hayas guardado tu correo como usuario de prueba, presiona ENTER para el Paso 3"

    Write-Host ""
    Write-Host "${C_PLUM}[PASO 3 DE 3] Crear tu Client ID de 'App de escritorio'${C_RST}"
    Write-Host "  1. En 'Tipo de aplicacion' elige: 'App de escritorio' (Desktop app)."
    Write-Host "  2. Nombre: LPost Desktop -> dale clic en CREAR."
    Write-Host "  3. Te aparecera una ventanita con tu 'ID de cliente' (termina en .apps.googleusercontent.com)."
    Write-Host "     Copialo! (Tambien puedes copiar el Secreto del cliente si aparece)."
    Read-Host "  Presiona ENTER para abrir el PASO 3 en tu navegador"
    Start-Process "https://console.cloud.google.com/apis/credentials/oauthclient"

    Write-Host ""
    $clientId = (Read-Host "  Pega aqui tu Client ID de Google (.apps.googleusercontent.com)").Trim()
    if ([string]::IsNullOrWhiteSpace($clientId)) {
        Write-Host "${C_WARN}[!] No pegaste ningun Client ID. Puedes volver a correr configurar-nube.bat cuando gustes.${C_RST}"
        return
    }
    if (-not $clientId.Contains('googleusercontent.com')) {
        Write-Host "${C_WARN}[AVISO] Normalmente el Client ID de Google termina en .apps.googleusercontent.com — se guardara de todas formas.${C_RST}"
    }
    $clientSecret = (Read-Host "  Pega tu Client Secret (OPCIONAL — solo presiona ENTER para omitir)").Trim()

    Write-Host "${C_PLUM}// Guardando tu configuracion segura en LPost...${C_RST}"
    $cliArgs = @('sync', 'config', '--provider', 'google-drive', '--client-id', $clientId, '--auto-sync=true')
    if (-not [string]::IsNullOrWhiteSpace($clientSecret)) {
        $cliArgs += @('--client-secret', $clientSecret)
    }
    & $ExePath @cliArgs | Out-String | Write-Host
    Write-Host "${C_OK}[OK] Credenciales de Google Drive guardadas!${C_RST}"

    $loginNow = (Read-Host "  Quieres iniciar sesion con tu cuenta de Google AHORA MISMO? (S/N)").Trim().ToUpperInvariant()
    if ($loginNow -eq 'S' -or $loginNow -eq 'Y' -or $loginNow -eq 'SI') {
        Write-Host "${C_PLUM}// Abriendo navegador para autorizar LPost con tu Google Drive...${C_RST}"
        & $ExePath sync login | Out-String | Write-Host
        Write-Host "${C_OK}[OK] Listo! Ahora abre LPost -> boton 'RESPALDO EN LA NUBE' -> elige o crea tu carpeta y dale Sincronizar.${C_RST}"
    } else {
        Write-Host "${C_OK}[OK] Perfecto! Abre LPost -> boton 'RESPALDO EN LA NUBE' -> dale 'INICIAR SESION CON GOOGLE DRIVE'.${C_RST}"
    }
}

# Show-OneDriveDropboxGuide explains how upcoming OneDrive and Dropbox providers will be configured.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Show-OneDriveDropboxGuide {
    Write-Host ""
    Write-Host "${C_PINK}--- GUIA RAPIDA: ONEDRIVE Y DROPBOX (PROXIMOS PROVEEDORES) ---${C_RST}"
    Write-Host "Actualmente LPost tiene soporte activo para GOOGLE DRIVE."
    Write-Host "Cuando activemos OneDrive y Dropbox el proceso sera igual de facil:"
    Write-Host "  * OneDrive: Entra a portal.azure.com -> App registrations -> Nueva app (Mobile & desktop)"
    Write-Host "    -> Redirect URI: http://127.0.0.1 -> Permiso delegado: Files.ReadWrite -> copia tu Application (client) ID."
    Write-Host "  * Dropbox: Entra a dropbox.com/developers/apps -> Create app (Scoped access -> App folder)"
    Write-Host "    -> Redirect URI: http://127.0.0.1 -> copia tu App key."
    Write-Host ""
}

# Start-DesktopFolderWizard detects installed Google Drive (G:\Mi unidad), OneDrive, and Dropbox folders for 1-click zero-API setup.
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01
function Start-DesktopFolderWizard {
    Write-Host ""
    Write-Host "${C_PINK}--- CONFIGURACION RAPIDA POR CARPETA DE ESCRITORIO (SIN APIS NI LOGINS) ---${C_RST}"
    Write-Host "Ideal si ya tienes Google Drive (G:\Mi unidad), OneDrive o Dropbox instalado en Windows."
    Write-Host ""

    $detectedJson = (& $ExePath sync detect | Out-String)
    $suggested = "G:\Mi unidad\lpost"
    try {
        $parsed = $detectedJson | ConvertFrom-Json
        if ($parsed.detected -and $parsed.detected.Count -gt 0) {
            Write-Host "${C_OK}Carpetas de nube detectadas automaticamente en tu PC:${C_RST}"
            for ($idx = 0; $idx -lt $parsed.detected.Count; $idx++) {
                $item = $parsed.detected[$idx]
                Write-Host "  [$($idx + 1)] $($item.label) -> $($item.suggestedPath)"
            }
            $suggested = $parsed.detected[0].suggestedPath
            Write-Host ""
        }
    } catch { }

    $inputPath = (Read-Host "  Escribe la ruta de tu carpeta de respaldo (ENTER para usar '$suggested')").Trim()
    if ([string]::IsNullOrWhiteSpace($inputPath)) {
        $inputPath = $suggested
    }
    Write-Host "${C_PLUM}// Configurando y creando carpeta '$inputPath'...${C_RST}"
    & $ExePath sync local-folder --path $inputPath --auto-sync=true | Out-String | Write-Host

    $syncNow = (Read-Host "  Quieres hacer el primer respaldo AHORA MISMO en esa carpeta? (S/N)").Trim().ToUpperInvariant()
    if ($syncNow -eq 'S' -or $syncNow -eq 'Y' -or $syncNow -eq 'SI') {
        & $ExePath sync now | Out-String | Write-Host
    }
    Write-Host "${C_OK}[OK] Listo! Tu workspace ya respalda directo en: $inputPath${C_RST}"
}

while ($true) {
    Write-Host ""
    Write-Host "  [1] Carpeta de Escritorio: Google Drive (G:\Mi unidad\lpost), OneDrive o Dropbox (MAS FACIL - Recomendado)"
    Write-Host "  [2] API directa de Google Drive paso a paso (si no tienes app de escritorio)"
    Write-Host "  [3] Ver guia rapida de OneDrive / Dropbox API (proximamente)"
    Write-Host "  [4] Ver estado actual de Respaldo en la Nube"
    Write-Host "  [0] Salir"
    Write-Host ""
    $choice = (Read-Host "  Elige una opcion (1, 2, 3, 4 o 0)").Trim()
    switch ($choice) {
        '1' { Start-DesktopFolderWizard }
        '2' { Start-GoogleDriveWizard }
        '3' { Show-OneDriveDropboxGuide }
        '4' { & $ExePath sync status | Out-String | Write-Host }
        '0' { break }
        default { Write-Host "${C_WARN}Opcion no reconocida. Escribe 1, 2, 3, 4 o 0.${C_RST}" }
    }
    if ($choice -eq '0') { break }
}

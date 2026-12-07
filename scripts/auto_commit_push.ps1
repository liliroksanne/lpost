# LPost Automatic Git Commit & Push with Auto-Generated Release/Change Notes
# Owner: Liliana Roksanne Diaz Maldonado
# Modified: 2026-12-01

param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$RawArgs
)

$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8

$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot '..')
Set-Location $RepoRoot

$DryRun = $false
$NoPush = $false
$CustomTitleParts = New-Object System.Collections.Generic.List[string]

foreach ($arg in ($RawArgs | Where-Object { $_ })) {
    switch ($arg.ToLowerInvariant()) {
        '--dry-run'  { $DryRun = $true }
        '--no-push'  { $NoPush = $true }
        '--no-pause' { }
        default      { $CustomTitleParts.Add($arg) }
    }
}
$CustomTitle = ($CustomTitleParts -join ' ').Trim()

Write-Host '================================================================================' -ForegroundColor Magenta
Write-Host '  LPOST // GIT AUTO-COMMIT & PUSH' -ForegroundColor White
Write-Host '  Autora y Propietaria Unica: Liliana Roksanne Diaz Maldonado' -ForegroundColor DarkGray
Write-Host '================================================================================' -ForegroundColor Magenta

if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    Write-Host '[ERROR] No se encontro git en el PATH.' -ForegroundColor Red
    exit 1
}

$Branch = (git branch --show-current).Trim()
if (-not $Branch) { $Branch = 'main' }
$RemoteUrl = (git remote get-url origin 2>$null)
if (-not $RemoteUrl) { $RemoteUrl = '(sin remote origin)' }

Write-Host "// Rama actual : $Branch" -ForegroundColor Cyan
Write-Host "// Remoto      : $RemoteUrl" -ForegroundColor Cyan

# Ensure UTF-8 paths (no octal escaping on accented filenames)
$StatusLines = @(git -c core.quotepath=false status --porcelain)
if ($StatusLines.Count -eq 0) {
    Write-Host '[OK] No hay cambios pendientes por subir. El repositorio esta al dia.' -ForegroundColor Green
    exit 0
}

$Added = New-Object System.Collections.Generic.List[string]
$Modified = New-Object System.Collections.Generic.List[string]
$Deleted = New-Object System.Collections.Generic.List[string]
$Renamed = New-Object System.Collections.Generic.List[string]

foreach ($line in $StatusLines) {
    if ($line.Length -lt 4) { continue }
    $code = $line.Substring(0, 2)
    $path = $line.Substring(3).Trim().Trim('"')
    if ($code -eq '??' -or $code -match 'A') {
        $Added.Add($path)
    } elseif ($code -match 'D') {
        $Deleted.Add($path)
    } elseif ($code -match 'R') {
        $Renamed.Add($path)
    } else {
        $Modified.Add($path)
    }
}

$AllFiles = @($Added) + @($Modified) + @($Deleted) + @($Renamed)

# Build smart Spanish feature highlights automatically based on touched components/services/files.
$Highlights = New-Object System.Collections.Generic.List[string]
$AddHighlight = {
    param([string]$Text)
    if (-not $Highlights.Contains($Text)) {
        $Highlights.Add($Text)
    }
}

$hasMatch = {
    param([string]$Pattern)
    foreach ($f in $AllFiles) {
        if ($f -match $Pattern) { return $true }
    }
    return $false
}

if (& $hasMatch 'VariantStripBar\.vue') {
    & $AddHighlight 'Variantes por proyecto (APIs, Flujos QA y Estres) con notas editables, reordenamiento arrastrando, combobox de desbordamiento y clonacion inteligente'
}
if (& $hasMatch 'VariablePoolsModal\.vue|field_generator\.go') {
    & $AddHighlight 'Pools de Variables globales o por variante con vinculacion en campos avanzados, propagacion masiva a APIs y aviso en JSON crudo'
}
if (& $hasMatch 'ChangeHistoryModal\.vue') {
    & $AddHighlight 'Historial de cambios reversible y Ctrl+Z por seccion (deshacer altas, ediciones, borrados y movimientos)'
}
if (& $hasMatch 'GlobalEditContextMenu\.vue') {
    & $AddHighlight 'Menu desplegable universal con clic derecho en inputs y editores (Deshacer, Rehacer, Cortar, Copiar, Pegar, Seleccionar todo)'
}
if (& $hasMatch 'ResponseTicketModal\.vue') {
    & $AddHighlight 'Vista Ticket / Voucher de respuesta con secciones colapsables, disenador y generador de prompt IA'
}
if (& $hasMatch 'ResponseViewer\.vue') {
    & $AddHighlight 'Aserciones inteligentes desde seleccion en JSON de respuesta (con vista previa) e historial de ejecuciones aislado por API y Variante'
}
if (& $hasMatch 'ApiSidebar\.vue') {
    & $AddHighlight 'Sidebar de APIs y carpetas con menu contextual clic derecho, renombrado inline, seleccion multiple (Shift/Ctrl+Clic) y borrado/movimiento en lote'
}
if (& $hasMatch 'RequestEditor\.vue') {
    & $AddHighlight 'Editor de peticiones mejorado: nombre editable en cabecera, etiqueta AUTH [GLOBAL], selector de variante, buscador y soporte de pools'
}
if (& $hasMatch 'theme\.css|LPostLogo\.vue') {
    & $AddHighlight 'Actualizacion de paleta de colores rosa polvo / magenta ciruela (Modo Claro y Modo Oscuro)'
}
if (& $hasMatch 'FlowBuilderView\.vue|FlowAiPromptModal\.vue|flow_service\.go|flow_repo\.go') {
    & $AddHighlight 'Flujos Automatizados QA actualizados con soporte de Variantes y contexto IA'
}
if (& $hasMatch 'StressTestView\.vue|stress_service\.go|stress_repo\.go') {
    & $AddHighlight 'Pruebas de Estres actualizadas con soporte de Variantes y objetivos filtrados'
}
if (& $hasMatch 'sqlite\.go|project_service\.go|api_service\.go|app_controller\.go') {
    & $AddHighlight 'Backend Go + migraciones SQLite no destructivas y bindings Wails actualizados'
}
if (& $hasMatch 'phase[0-9]+_test\.go|_test\.go$') {
    & $AddHighlight 'Pruebas unitarias Go actualizadas y verificadas'
}
if (& $hasMatch 'locales/(es|en)\.json') {
    & $AddHighlight 'Textos e internacionalizacion (es / en) actualizados'
}
if (& $hasMatch 'ANDROID_SYNC_CHANGELOG\.md') {
    & $AddHighlight 'Registro de paridad Desktop -> Android (ANDROID_SYNC_CHANGELOG.md) actualizado'
}
if (& $hasMatch 'androidapp/') {
    & $AddHighlight 'Actualizaciones en la app acompanante Android (Kotlin / Jetpack Compose)'
}
if (& $hasMatch 'subir-cambios\.bat|auto_commit_push\.ps1|scripts/') {
    & $AddHighlight 'Scripts de automatizacion y utilidades de desarrollo'
}

if ($Highlights.Count -eq 0) {
    & $AddHighlight 'Actualizacion general de archivos del proyecto'
}

# Build concise commit subject line
$DateStamp = Get-Date -Format 'yyyy-MM-dd HH:mm'
if ($CustomTitle) {
    $CommitTitle = $CustomTitle
} else {
    $ShortTags = New-Object System.Collections.Generic.List[string]
    if (& $hasMatch 'VariantStripBar')       { $ShortTags.Add('Variantes') }
    if (& $hasMatch 'VariablePoolsModal')    { $ShortTags.Add('Pools') }
    if (& $hasMatch 'ChangeHistoryModal')    { $ShortTags.Add('Historial/Ctrl+Z') }
    if (& $hasMatch 'GlobalEditContextMenu') { $ShortTags.Add('Menu edicion') }
    if (& $hasMatch 'ResponseTicketModal')   { $ShortTags.Add('Ticket/Aserciones') }
    if (& $hasMatch 'theme\.css')            { $ShortTags.Add('Paleta UI') }
    if (& $hasMatch 'ApiSidebar\.vue')       { $ShortTags.Add('Sidebar') }
    if (& $hasMatch 'androidapp/')           { $ShortTags.Add('Android') }

    if ($ShortTags.Count -gt 0) {
        $TopTags = ($ShortTags | Select-Object -First 4) -join ', '
        $CommitTitle = "feat(lpost): $TopTags ($DateStamp)"
    } else {
        $CommitTitle = "chore(lpost): actualizacion automatica ($($AllFiles.Count) archivos) [$DateStamp]"
    }
}

# Build detailed commit body
$BodyLines = New-Object System.Collections.Generic.List[string]
$BodyLines.Add($CommitTitle)
$BodyLines.Add('')
$BodyLines.Add('Resumen automatico de cambios:')
foreach ($h in $Highlights) {
    $BodyLines.Add("- $h")
}

$BodyLines.Add('')
$BodyLines.Add("Detalle de archivos (+$($Added.Count) nuevos, ~$($Modified.Count) modificados, -$($Deleted.Count) eliminados, R$($Renamed.Count) renombrados):")

$appendList = {
    param([string]$Prefix, [System.Collections.Generic.List[string]]$List)
    $shown = 0
    foreach ($item in $List) {
        if ($shown -ge 15) {
            $rem = $List.Count - $shown
            $BodyLines.Add("  $Prefix ... (+$rem mas)")
            break
        }
        $BodyLines.Add("  $Prefix $item")
        $shown++
    }
}

if ($Added.Count -gt 0)    { & $appendList '[+]' $Added }
if ($Modified.Count -gt 0) { & $appendList '[~]' $Modified }
if ($Renamed.Count -gt 0)  { & $appendList '[R]' $Renamed }
if ($Deleted.Count -gt 0)  { & $appendList '[-]' $Deleted }

$CommitMessage = ($BodyLines -join "`n")

Write-Host ''
Write-Host '--- NOTAS GENERADAS PARA EL COMMIT ---' -ForegroundColor Yellow
Write-Host $CommitMessage
Write-Host '--------------------------------------' -ForegroundColor Yellow
Write-Host ''

if ($DryRun) {
    Write-Host '[DRY-RUN] Vista previa completa. No se realizo commit ni push.' -ForegroundColor Cyan
    exit 0
}

Write-Host '// Agregando cambios (git add -A)...' -ForegroundColor Cyan
git add -A
if ($LASTEXITCODE -ne 0) {
    Write-Host '[ERROR] Fallo git add -A.' -ForegroundColor Red
    exit 1
}

$TempMsgFile = Join-Path ([System.IO.Path]::GetTempPath()) ("lpost_commit_" + [Guid]::NewGuid().ToString('N') + '.txt')
try {
    [System.IO.File]::WriteAllText($TempMsgFile, $CommitMessage, (New-Object System.Text.UTF8Encoding($false)))
    Write-Host '// Creando commit...' -ForegroundColor Cyan
    git -c i18n.commitEncoding=UTF-8 commit -F $TempMsgFile
    if ($LASTEXITCODE -ne 0) {
        Write-Host '[ERROR] Fallo git commit.' -ForegroundColor Red
        exit 1
    }
} finally {
    if (Test-Path $TempMsgFile) {
        Remove-Item $TempMsgFile -Force -ErrorAction SilentlyContinue
    }
}

$CommitHash = (git rev-parse --short HEAD).Trim()
Write-Host "[OK] Commit creado correctamente: $CommitHash" -ForegroundColor Green

if ($NoPush) {
    Write-Host '[OK] Modo --no-push activo: commit guardado solo localmente.' -ForegroundColor Cyan
    exit 0
}

Write-Host "// Subiendo a origin/$Branch (git push -u origin $Branch)..." -ForegroundColor Cyan
git push -u origin $Branch
if ($LASTEXITCODE -ne 0) {
    Write-Host '[ERROR] Fallo git push. Revisa tu conexion o credenciales de GitHub.' -ForegroundColor Red
    exit 1
}

Write-Host ''
Write-Host "[OK] Commit $CommitHash subido con exito a origin/$Branch." -ForegroundColor Green
exit 0

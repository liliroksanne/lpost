# LPost - commit y push desde subir-cambios.bat
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$RawArgs
)

$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8

function Invoke-RepoGit {
    git @args
    if ($LASTEXITCODE -ne 0) {
        throw "Fallo git $($args[0]) (codigo $LASTEXITCODE). Revisa el mensaje de Git."
    }
}

try {
    Set-Location -LiteralPath (Join-Path $PSScriptRoot '..')
    $dryRun = $RawArgs -contains '--dry-run'
    $noPush = $RawArgs -contains '--no-push'
    $current = $RawArgs -contains '--current'
    $title = ($RawArgs | Where-Object { $_ -notin '--dry-run', '--no-push', '--no-pause', '--current' }) -join ' '

    $branch = Invoke-RepoGit branch --show-current
    if (-not $branch) { throw 'HEAD esta separado. Abre una rama antes de ejecutar el BAT.' }

    # A merge, rebase or cherry-pick must be completed explicitly.
    foreach ($marker in 'MERGE_HEAD', 'CHERRY_PICK_HEAD', 'REVERT_HEAD', 'rebase-merge', 'rebase-apply', 'sequencer') {
        $gitPath = Invoke-RepoGit rev-parse --git-path $marker
        if (Test-Path -LiteralPath $gitPath) {
            throw "Hay una operacion de Git en curso ($marker). Terminala antes de ejecutar el BAT."
        }
    }

    $remote = 'origin'
    if (-not $noPush) {
        $null = Invoke-RepoGit remote get-url --push $remote
    }

    Write-Host "Rama actual: $branch"
    if (-not ($current -or $dryRun)) {
        $branches = @(Invoke-RepoGit for-each-ref '--format=%(refname:short)' refs/heads |
            Where-Object { $_ -ne $branch })
        $remoteBranches = @(Invoke-RepoGit for-each-ref '--format=%(refname:strip=3)' "refs/remotes/$remote" |
            Where-Object { $_ -ne 'HEAD' -and $_ -ne $branch -and $_ -notin $branches })
        $choices = @($branches + $remoteBranches)
        Write-Host '[Enter / 0] Usar la rama actual'
        for ($index = 0; $index -lt $choices.Count; $index++) {
            Write-Host "[$($index + 1)] $($choices[$index])"
        }
        Write-Host '[N] Crear una rama desde la actual'
        Write-Host '[Q] Cancelar'
        Write-Host 'Los cambios sin commit se incluyen en la rama elegida si Git permite el cambio.'

        while ($true) {
            $selection = Read-Host 'Elige una opcion'
            if ($selection -eq 'q') { exit 0 }
            if ($selection -in '', '0') { break }
            if ($selection -eq 'n') {
                $newBranch = (Read-Host 'Nombre de la rama nueva (Enter para volver)').Trim()
                if (-not $newBranch) { continue }
                $null = Invoke-RepoGit check-ref-format --branch $newBranch
                Invoke-RepoGit switch -c $newBranch
                break
            }
            $number = 0
            if ([int]::TryParse($selection, [ref]$number) -and $number -ge 1 -and $number -le $choices.Count) {
                $selectedBranch = $choices[$number - 1]
                if ($selectedBranch -in $branches) {
                    Invoke-RepoGit switch --no-guess -- $selectedBranch
                } else {
                    Invoke-RepoGit switch --track -c $selectedBranch -- "$remote/$selectedBranch"
                }
                break
            }
            Write-Host 'Opcion invalida.'
        }
        $branch = Invoke-RepoGit branch --show-current
    }

    $status = @(Invoke-RepoGit -c core.quotepath=false status --porcelain=v1 --untracked-files=all)
    if ($status.Count -gt 0) {
        if ($dryRun) {
            $changes = $status
        } else {
            Invoke-RepoGit add -A
            $changes = @(Invoke-RepoGit -c core.quotepath=false diff --cached --name-status --find-renames)
        }

        if ($changes.Count -gt 0) {
            $details = [System.Collections.Generic.List[string]]::new()
            $areas = [System.Collections.Generic.List[string]]::new()
            foreach ($change in $changes) {
                if ($dryRun) {
                    $statusCode = $change.Substring(0, 2).Trim()
                    $file = $change.Substring(3)
                } else {
                    $fields = $change -split "`t"
                    $statusCode = $fields[0]
                    $file = $fields[1]
                    if ($statusCode -match '^[RC]' -and $fields.Count -ge 3) {
                        $file = "$($fields[1]) a $($fields[2])"
                    }
                }
                $action = switch -Regex ($statusCode) {
                    '^R' { 'Renombré'; break }
                    '^C' { 'Copié'; break }
                    'D' { 'Eliminé'; break }
                    '(^A|^\?\?)' { 'Agregué'; break }
                    default { 'Actualicé' }
                }
                $area = switch -Regex ($file) {
                    '(?i)stress|estr[eé]s' { 'las pruebas de estrés'; break }
                    '(?i)flow|flujo' { 'los flujos de QA'; break }
                    '(?i)requesteditor|responseviewer|assertion|response_reference|extractor' { 'el editor de peticiones y respuestas'; break }
                    '(?i)variables?pool|pool' { 'los pools de variables'; break }
                    '(?i)auto_commit_push|subir-cambios' { 'el script de Git'; break }
                    '(?i)\.md(?:".*)?$|^docs/' { 'la documentación'; break }
                    default { '' }
                }
                if ($area -and -not $areas.Contains($area)) { $areas.Add($area) }
                $details.Add("- $action $file")
            }
            if (-not $title.Trim()) {
                if ($areas.Count -gt 0) {
                    $title = 'Actualizo ' + (($areas | Select-Object -First 2) -join ' y ')
                } elseif ($changes.Count -eq 1) {
                    $title = $details[0].Substring(2).Trim()
                } else {
                    $title = "Ajusto $($changes.Count) archivos de LPost"
                }
            }
            $notes = @($title, '', 'Qué cambié') + $details
            $message = $notes -join [Environment]::NewLine
            Write-Host ''
            Write-Host $message
            if (-not $dryRun) {
                $messageFile = [System.IO.Path]::GetTempFileName()
                try {
                    [System.IO.File]::WriteAllText($messageFile, $message, [System.Text.UTF8Encoding]::new($false))
                    Invoke-RepoGit -c i18n.commitEncoding=UTF-8 commit -F $messageFile
                } finally {
                    Remove-Item -LiteralPath $messageFile -ErrorAction SilentlyContinue
                }
            }
        }
    } else {
        Write-Host 'No hay cambios para crear un commit.'
    }

    if ($dryRun) {
        Write-Host 'Vista previa en la rama actual. No se realizo commit ni push.'
        exit 0
    }
    if ($noPush) { exit 0 }

    Write-Host "Subiendo a $remote/$branch..."
    Invoke-RepoGit push --set-upstream -- $remote "refs/heads/${branch}:refs/heads/$branch"
    Write-Host "[OK] Push completado a $remote/$branch." -ForegroundColor Green
    exit 0
} catch {
    Write-Host "[ERROR] $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

<#
.SYNOPSIS
    Mesure C.1 : rend un clip depuis la scene 3D dans la fenetre de l'application de bureau installee et mesure le rendu.

.DESCRIPTION
    A jouer par le pilote sur le poste. L'application doit etre FERMEE : le script refuse (code 1) de partir si
    levelup-desktop ou levelup-server tourne deja.

    Sequence :

      1. lancement de l'application installee avec WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=<Port>
         pour CE processus seulement (l'environnement du shell appelant n'est pas modifie) ;
      2. recherche du ffprobe livre avec l'application (dossier du serveur, puis de l'application) ; absent, le
         harnais le signale et ne verifie pas la duree ni les pistes du fichier ;
      3. measure-clip.mjs (Node) ouvre la page de rendu du match (page de rejeu avec ?clip=render&...), suit
         l'attribut data-clip-render de la racine du document (loading, rendering:<n>/<total>, done, error:<raison>),
         releve la memoire des processus WebView2 pendant le rendu, enregistre le MP4 dans -OutDir, le verifie avec
         ffprobe et ecrit le rapport (rapport.txt) : temps de rendu et rapport au temps reel, taille, memoire de
         pointe, WebCodecs H.264 et AAC, duree du fichier contre les bornes (une image pres), cadence, pistes ;
      4. fermeture de l'application dans tous les cas : le processus de la coquille levelup-desktop est arrete (le
         serveur s'arrete alors sur la fin de son entree standard). Le script attend la fin du serveur (60 s), puis
         exige, dans les journaux du serveur sous <donnees>\logs, une ligne `arret: termine` NOUVELLE avec clean=true
         et aucun fichier *.wal sous <donnees>\titles.

    Le dossier de donnees est LEVELUP_DATA_DIR s'il est pose, sinon %LOCALAPPDATA%\LevelUp (regle de la coquille).
    Le script n'ecrit rien dans ce dossier : seuls l'application et son serveur y ecrivent, comme a chaque lancement.
    Code de sortie 0 (reussi) ou 1.

    Le match doit avoir son rejeu 3D PRET (carte construite) : la page de rendu n'en lance pas la preparation et
    echoue en `scene-timeout` si la scene ne se charge pas.

.PARAMETER App
    levelup-desktop.exe (defaut : %LOCALAPPDATA%\Programs\LevelUp\levelup-desktop.exe).

.PARAMETER Player
    Slug du joueur (le segment `players/<joueur>` de l'adresse).

.PARAMETER MatchId
    Identifiant du match.

.PARAMETER StartSec
    Debut du clip, en secondes du film (defaut 60).

.PARAMETER DurationSec
    Duree du clip, en secondes (defaut 15 : le clip de la mesure C.1).

.PARAMETER Fps
    Cadence : 30 ou 60 (defaut 60).

.PARAMETER Res
    Hauteur : 720 ou 1080 (defaut 1080).

.PARAMETER Pov
    Xuid du joueur dont la vue est rendue (defaut : le joueur de la page).

.PARAMETER Rules
    exact (defaut : les bornes telles quelles, pour mesurer) ou moment (les regles de duree d'un moment fort :
    de 8 a 20 s, arret 1,5 s apres la mort).

.PARAMETER Acts
    Instants des actes du moment, en secondes du film, separes par des virgules (regles `moment` seulement).

.PARAMETER Window
    normal (defaut), minimized ou offscreen : la comparaison fenetre cachee / hors ecran de C.1. L'etat est applique
    par le protocole de debogage ; s'il est refuse, le rapport le dit.

.PARAMETER TimeoutSec
    Delai du rendu apres la navigation, en secondes (defaut 1200).

.PARAMETER Port
    Port de debogage de WebView2 (defaut 9333).

.PARAMETER OutDir
    Dossier du MP4 et du rapport (defaut : un dossier date sous %TEMP%\levelup-measure-clip\).

.PARAMETER Ffprobe
    Chemin de ffprobe.exe (defaut : celui livre avec l'application).

.EXAMPLE
    powershell -NoProfile -File apps/desktop/scripts/measure-clip.ps1 -Player <joueur> -MatchId <match> -StartSec 120 -DurationSec 15 -Fps 60
#>
[CmdletBinding()]
param(
    [string]$App = '',
    [Parameter(Mandatory = $true)][string]$Player,
    [Parameter(Mandatory = $true)][string]$MatchId,
    [string]$Title = 'halo_infinite',
    [string]$Lang = 'fr',
    [double]$StartSec = 60,
    [double]$DurationSec = 15,
    [ValidateSet(30, 60)][int]$Fps = 60,
    [ValidateSet(720, 1080)][int]$Res = 1080,
    [string]$Pov = '',
    [ValidateSet('exact', 'moment')][string]$Rules = 'exact',
    [string]$Acts = '',
    [ValidateSet('normal', 'minimized', 'offscreen')][string]$Window = 'normal',
    [int]$TimeoutSec = 1200,
    [int]$Port = 9333,
    [string]$OutDir = '',
    [string]$Ffprobe = ''
)

$ErrorActionPreference = 'Stop'
if (-not $App) { $App = Join-Path $env:LOCALAPPDATA 'Programs\LevelUp\levelup-desktop.exe' }
if (-not $OutDir) { $OutDir = Join-Path (Join-Path $env:TEMP 'levelup-measure-clip') (Get-Date -Format 'yyyyMMdd-HHmmss') }
$Probe = Join-Path $PSScriptRoot 'measure-clip.mjs'
# Delai pour que la fenetre apparaisse : le premier demarrage peut migrer des bases (meme budget que smoke-3d.ps1).
$StartupTimeoutSec = 240
$ServerStopBudgetSec = 60
# Ligne de journal du serveur a l'arret, construite sans caracteres non ASCII dans ce fichier.
$StopMessage = 'arr' + [char]0xEA + 't: termin' + [char]0xE9

function Step([string]$text) { Write-Host ('[measure-clip] ' + $text) }

function Get-DataRoot {
    if ($env:LEVELUP_DATA_DIR) { return $env:LEVELUP_DATA_DIR }
    return (Join-Path $env:LOCALAPPDATA 'LevelUp')
}

# Les lignes `arret: termine` du journal du serveur (desktop.log relaie sa sortie d'erreur : exclu), avec leur heure.
function Get-StopRecords([string]$DataRoot) {
    $logs = Join-Path $DataRoot 'logs'
    $records = @()
    if (-not (Test-Path $logs)) { return $records }
    foreach ($file in Get-ChildItem -Path $logs -Filter '*.log' -File -Recurse | Where-Object { $_.Name -ne 'desktop.log' }) {
        foreach ($line in (Get-Content -Path $file.FullName -Encoding UTF8 | Where-Object { $_ -like "*$StopMessage*" })) {
            $time = [datetime]::MinValue
            if ($line -match '"time"\s*:\s*"([^"]+)"') {
                [void][datetime]::TryParse($Matches[1], [Globalization.CultureInfo]::InvariantCulture, [Globalization.DateTimeStyles]::RoundtripKind, [ref]$time)
            }
            $records += [pscustomobject]@{ Time = $time.ToUniversalTime(); Line = $line }
        }
    }
    return @($records | Sort-Object Time)
}

# ffprobe livre avec l'application : le dossier de l'executable du serveur d'abord (ADR 0045 D-17), puis celui de l'application.
function Find-Ffprobe([string]$AppPath) {
    $candidates = @()
    $server = @(Get-Process -Name 'levelup-server' -ErrorAction SilentlyContinue | Select-Object -First 1)
    if ($server.Count -gt 0) {
        try { if ($server[0].Path) { $candidates += (Split-Path -Parent $server[0].Path) } } catch { Write-Verbose 'chemin du serveur illisible' }
    }
    $appDir = Split-Path -Parent $AppPath
    $candidates += $appDir
    $candidates += (Join-Path $appDir 'resources')
    $candidates += (Join-Path $appDir 'bin')
    foreach ($dir in $candidates) {
        $exe = Join-Path $dir 'ffprobe.exe'
        if (Test-Path $exe) { return $exe }
    }
    return ''
}

function Get-Preconditions {
    $problems = @()
    if (-not (Test-Path $App)) { $problems += "application introuvable : $App (voir -App)" }
    $running = @(Get-Process -Name 'levelup-desktop', 'levelup-server' -ErrorAction SilentlyContinue)
    if ($running.Count -gt 0) {
        $problems += 'LevelUp est deja lance (pid ' + (($running | ForEach-Object Id) -join ', ') + ') : fermez l''application (zone de notification comprise), puis relancez la mesure'
    }
    if (-not (Test-Path $Probe)) { $problems += "$Probe absent" }
    if ($DurationSec -le 0) { $problems += '-DurationSec doit etre positif' }
    if ($StartSec -lt 0) { $problems += '-StartSec doit etre positif ou nul' }
    if ($Ffprobe -and -not (Test-Path $Ffprobe)) { $problems += "ffprobe introuvable : $Ffprobe" }
    $node = Get-Command node -ErrorAction SilentlyContinue
    if (-not $node) { $problems += 'node est introuvable dans le PATH (Node 22 ou plus requis)' }
    else {
        $major = 0
        if ((& node --version) -match '^v(\d+)') { $major = [int]$Matches[1] }
        if ($major -lt 22) { $problems += "Node 22 ou plus requis (WebSocket natif), trouve : $(& node --version)" }
    }
    $listener = $null
    try { $listener = @(Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue) } catch { $listener = @() }
    if ($listener.Count -gt 0) { $problems += "le port de debogage $Port est deja ecoute (processus $($listener[0].OwningProcess)) : choisissez un autre -Port" }
    foreach ($pair in @(@('Player', $Player), @('MatchId', $MatchId), @('Title', $Title), @('Lang', $Lang))) {
        if ($pair[1] -notmatch '^[A-Za-z0-9_.-]+$') { $problems += "-$($pair[0]) '$($pair[1])' : caracteres admis A-Z a-z 0-9 _ . -" }
    }
    if ($Pov -and $Pov -notmatch '^[0-9]+$') { $problems += '-Pov doit etre un xuid (chiffres)' }
    if ($Acts -and $Acts -notmatch '^[0-9.,]+$') { $problems += '-Acts : secondes separees par des virgules' }
    return $problems
}

$problems = @(Get-Preconditions)
if ($problems.Count -gt 0) {
    foreach ($problem in $problems) { Write-Host "[measure-clip] REFUS : $problem" }
    Write-Host '[measure-clip] rien n''a ete lance'
    exit 1
}

$dataRoot = Get-DataRoot
$failures = @()
$shell = $null
$startedAt = [datetime]::UtcNow
$stopsBefore = @(Get-StopRecords $dataRoot).Count

try {
    # La variable n'est posee que dans l'environnement du processus fils (jamais dans celui de ce shell).
    $info = New-Object System.Diagnostics.ProcessStartInfo
    $info.FileName = $App
    $info.WorkingDirectory = Split-Path -Parent $App
    $info.UseShellExecute = $false
    $existing = $info.EnvironmentVariables['WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS']
    $debugArg = "--remote-debugging-port=$Port"
    $info.EnvironmentVariables['WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS'] = if ($existing) { "$existing $debugArg" } else { $debugArg }

    Step "lancement de $App (port de debogage $Port, donnees : $dataRoot)"
    $shell = [System.Diagnostics.Process]::Start($info)
    $startedAt = [datetime]::UtcNow

    # Le serveur demarre peu apres la coquille : on lui laisse le temps d'exister pour lire le dossier de son executable.
    $ffprobePath = $Ffprobe
    if (-not $ffprobePath) {
        $wait = (Get-Date).AddSeconds(30)
        while ((Get-Date) -lt $wait -and @(Get-Process -Name 'levelup-server' -ErrorAction SilentlyContinue).Count -eq 0) { Start-Sleep -Milliseconds 250 }
        $ffprobePath = Find-Ffprobe $App
    }
    if ($ffprobePath) { Step "ffprobe : $ffprobePath" } else { Step 'ffprobe livre introuvable : le fichier ne sera pas verifie (duree, cadence, pistes)' }

    $inv = [Globalization.CultureInfo]::InvariantCulture
    $probeArgs = @($Probe, '--port', $Port, '--player', $Player, '--match', $MatchId, '--title', $Title, '--lang', $Lang,
        '--start-sec', $StartSec.ToString($inv), '--duration-sec', $DurationSec.ToString($inv),
        '--fps', $Fps, '--res', $Res, '--rules', $Rules, '--window', $Window,
        '--timeout', $TimeoutSec, '--page-timeout', $StartupTimeoutSec, '--app-pid', $shell.Id, '--out-dir', $OutDir)
    if ($Pov) { $probeArgs += @('--pov', $Pov) }
    if ($Acts) { $probeArgs += @('--acts', $Acts) }
    if ($ffprobePath) { $probeArgs += @('--ffprobe', $ffprobePath) }
    & node @probeArgs
    if ($LASTEXITCODE -ne 0) { $failures += "la mesure du clip est en echec (code $LASTEXITCODE, voir le rapport ci-dessus)" }
}
catch {
    $failures += $_.Exception.Message
}
finally {
    # Fermeture dans tous les cas : arreter la coquille ; le serveur s'arrete sur la fin de son entree standard.
    if ($shell) {
        Step 'fermeture : arret de la coquille (le serveur s''arrete sur la fin de son entree standard)'
        try { if (-not $shell.HasExited) { $shell.Kill() } } catch { $failures += "arret de la coquille impossible : $($_.Exception.Message)" }
        $deadline = (Get-Date).AddSeconds($ServerStopBudgetSec)
        while ((Get-Date) -lt $deadline -and @(Get-Process -Name 'levelup-server' -ErrorAction SilentlyContinue).Count -gt 0) {
            Start-Sleep -Milliseconds 250
        }
        $left = @(Get-Process -Name 'levelup-server' -ErrorAction SilentlyContinue)
        if ($left.Count -gt 0) {
            $failures += "le serveur ne s'est pas arrete dans les $ServerStopBudgetSec s (pid $(($left | ForEach-Object Id) -join ', ')) : arret force"
            $left | Stop-Process -Force -ErrorAction SilentlyContinue
        }
        else {
            $stops = @(Get-StopRecords $dataRoot)
            $fresh = @($stops | Where-Object { $_.Time -ge $startedAt.AddSeconds(-2) })
            if ($fresh.Count -eq 0 -and $stops.Count -gt $stopsBefore) { $fresh = @($stops | Select-Object -Last ($stops.Count - $stopsBefore)) }
            if ($fresh.Count -eq 0) { $failures += "aucune ligne '$StopMessage' nouvelle dans les journaux de $dataRoot\logs : arret non confirme" }
            elseif ($fresh[-1].Line -notmatch '"clean"\s*:\s*true') { $failures += "arret non propre : $($fresh[-1].Line)" }
            else { Step "arret propre ($StopMessage, clean=true)" }
            $wal = @(Get-ChildItem -Path (Join-Path $dataRoot 'titles') -Recurse -File -Filter '*.wal' -ErrorAction SilentlyContinue)
            if ($wal.Count -gt 0) { $failures += 'fichier WAL residuel apres l''arret : ' + (($wal | ForEach-Object FullName) -join ', ') }
            else { Step 'aucun fichier *.wal sous titles' }
        }
    }
}

if (Test-Path $OutDir) { Write-Host "[measure-clip] MP4 et rapport : $OutDir" }
if ($failures.Count -gt 0) {
    foreach ($failure in $failures) { Write-Host "[measure-clip] ECHEC : $failure" }
    exit 1
}
Write-Host '[measure-clip] REUSSI : clip rendu et conforme, arret propre'
exit 0

<#
.SYNOPSIS
    Essai de la vue 3D dans la fenetre de l'application de bureau : ouvre VRAIMENT un rejeu en 3D et echoue
    si la scene ne se charge pas.

.DESCRIPTION
    A jouer avant de remettre un installeur de test. L'application doit etre FERMEE : le script refuse (code 1)
    de partir si levelup-desktop ou levelup-server tourne deja.

    Sequence :

      1. lancement de l'application installee avec WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=<Port>
         pour CE processus seulement (l'environnement du shell appelant n'est pas modifie) ;
      2. smoke-3d.mjs (Node) attend la page de l'application sur le port de debogage, en deduit l'origine
         (http://127.0.0.1:<port de l'application>), navigue vers
         <origine>/<Lang>/t/<Title>/players/<Player>/matches/<MatchId>/replay?view=3d et suit l'attribut
         data-it3d-scene-load de la racine du document jusqu'a `ready`, `error*` ou le delai ;
      3. une fois la scene `ready`, la sonde REGARDE la lecture avant tout verdict : clic CDP sur le bouton de
         lecture du lecteur (trouve par son nom accessible, comme le ferait l'utilisateur ; pas de clic si la lecture
         automatique l'a deja lancee), a la vitesse courante, pendant -PlaySec secondes. Capture de la fenetre
         (Page.captureScreenshot, PNG) au depart puis toutes les -ShotEverySec secondes, ecrites dans -OutDir
         (t00.png, t03.png...) ; le dossier est affiche a la fin. L'horloge du lecteur ("0:03 / 7:44") doit avancer ;
         une image de la scene identique a l'octet pres sur toutes les captures la dit figee ;
      4. verdict. ECHEC si l'etat final n'est pas `ready`, si l'horloge du rejeu n'avance pas ou si la scene est
         figee, ou si une exception (Runtime.exceptionThrown) ou un console.error est survenu (au chargement ou a la
         lecture). Les reponses HTTP >= 400 et les echecs reseau sont listes en AVERTISSEMENT
         (il y en a de connus : polices du HUD absentes), bloquants avec -StrictNetwork ;
      5. fermeture de l'application dans tous les cas : le processus de la coquille levelup-desktop est arrete
         (fermer la fenetre la cacherait seulement : reglage "fermer dans la zone de notification"), le serveur
         s'arrete alors sur la fin de son entree standard. Le script attend la fin du serveur (60 s), puis exige,
         dans les journaux du serveur sous <donnees>\logs, une ligne `arret: termine` NOUVELLE avec clean=true
         et aucun fichier *.wal sous <donnees>\titles. Un arret non propre fait echouer l'essai.

    Le dossier de donnees est LEVELUP_DATA_DIR s'il est pose, sinon %LOCALAPPDATA%\LevelUp (regle de la coquille,
    src-tauri/src/roots.rs). Le script n'ecrit rien dans ce dossier : seuls l'application et son serveur y
    ecrivent, comme a chaque lancement. Code de sortie 0 (reussi) ou 1.

.PARAMETER App
    levelup-desktop.exe (defaut : %LOCALAPPDATA%\Programs\LevelUp\levelup-desktop.exe, installation par utilisateur).

.PARAMETER Player
    Slug du joueur (le dossier sous titles\<titre>\players, le segment `players/<joueur>` de l'adresse).

.PARAMETER MatchId
    Identifiant du match dont le rejeu est ouvert.

.PARAMETER Title
    Slug du titre (defaut halo_infinite).

.PARAMETER TimeoutSec
    Delai pour que la scene atteigne `ready` apres la navigation (defaut 180).

.PARAMETER Port
    Port de debogage de WebView2 (defaut 9333).

.PARAMETER Lang
    Langue de l'adresse (defaut fr).

.PARAMETER PlaySec
    Duree de lecture regardee apres `ready`, en secondes (defaut 15 ; 0 = ne pas lancer la lecture).

.PARAMETER ShotEverySec
    Intervalle des captures pendant la lecture, en secondes (defaut 3).

.PARAMETER OutDir
    Dossier des captures (defaut : un dossier date sous %TEMP%\levelup-smoke-3d\).

.PARAMETER StrictNetwork
    Les reponses HTTP >= 400 et les echecs reseau font echouer l'essai.

.EXAMPLE
    powershell -NoProfile -File apps/desktop/scripts/smoke-3d.ps1 -Player <joueur> -MatchId <match>
#>
[CmdletBinding()]
param(
    [string]$App = '',
    [Parameter(Mandatory = $true)][string]$Player,
    [Parameter(Mandatory = $true)][string]$MatchId,
    [string]$Title = 'halo_infinite',
    [int]$TimeoutSec = 180,
    [int]$Port = 9333,
    [string]$Lang = 'fr',
    [int]$PlaySec = 15,
    [int]$ShotEverySec = 3,
    [string]$OutDir = '',
    [switch]$StrictNetwork
)

$ErrorActionPreference = 'Stop'
if (-not $App) { $App = Join-Path $env:LOCALAPPDATA 'Programs\LevelUp\levelup-desktop.exe' }
if (-not $OutDir) { $OutDir = Join-Path (Join-Path $env:TEMP 'levelup-smoke-3d') (Get-Date -Format 'yyyyMMdd-HHmmss') }
$Probe = Join-Path $PSScriptRoot 'smoke-3d.mjs'
# Delai pour que la fenetre apparaisse : le premier demarrage peut migrer des bases (meme budget que e2e-install.ps1).
$StartupTimeoutSec = 240
$ServerStopBudgetSec = 60
# Ligne de journal du serveur a l'arret, construite sans caracteres non ASCII dans ce fichier.
$StopMessage = 'arr' + [char]0xEA + 't: termin' + [char]0xE9

function Step([string]$text) { Write-Host ('[smoke-3d] ' + $text) }
function Fail([string]$text) { throw ('ECHEC : ' + $text) }

# Racine de donnees : meme regle que la coquille (LEVELUP_DATA_DIR non vide, sinon %LOCALAPPDATA%\LevelUp).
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

function Get-Preconditions {
    $problems = @()
    if (-not (Test-Path $App)) { $problems += "application introuvable : $App (voir -App)" }
    $running = @(Get-Process -Name 'levelup-desktop', 'levelup-server' -ErrorAction SilentlyContinue)
    if ($running.Count -gt 0) {
        $problems += 'LevelUp est deja lance (pid ' + (($running | ForEach-Object Id) -join ', ') + ') : fermez l''application (zone de notification comprise), puis relancez l''essai'
    }
    if (-not (Test-Path $Probe)) { $problems += "$Probe absent" }
    if ($PlaySec -lt 0) { $problems += '-PlaySec doit etre positif ou nul' }
    if ($ShotEverySec -lt 1) { $problems += '-ShotEverySec doit etre au moins 1' }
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
    return $problems
}

$problems = @(Get-Preconditions)
if ($problems.Count -gt 0) {
    foreach ($problem in $problems) { Write-Host "[smoke-3d] REFUS : $problem" }
    Write-Host '[smoke-3d] rien n''a ete lance'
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

    $probeArgs = @($Probe, '--port', $Port, '--player', $Player, '--match', $MatchId, '--title', $Title, '--lang', $Lang,
        '--timeout', $TimeoutSec, '--page-timeout', $StartupTimeoutSec, '--app-pid', $shell.Id,
        '--play-sec', $PlaySec, '--shot-every-sec', $ShotEverySec, '--out-dir', $OutDir)
    if ($StrictNetwork) { $probeArgs += '--strict-network' }
    & node @probeArgs
    if ($LASTEXITCODE -ne 0) { $failures += "la scene 3D n'est pas saine (code $LASTEXITCODE, voir le rapport ci-dessus)" }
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

if (Test-Path $OutDir) { Write-Host "[smoke-3d] captures : $OutDir" }
if ($failures.Count -gt 0) {
    foreach ($failure in $failures) { Write-Host "[smoke-3d] ECHEC : $failure" }
    exit 1
}
Write-Host '[smoke-3d] REUSSI : scene 3D chargee, arret propre'
exit 0

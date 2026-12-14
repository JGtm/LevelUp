<#
.SYNOPSIS
    Rafraichit une installation de LevelUp existante (serveur et front) sans passer par un installeur.

.DESCRIPTION
    Tester un changement sur l'application installee sans attendre une construction d'installeur. Remplace dans
    <InstallDir> :

      levelup-server.exe   recompile, avec la version de Cargo.toml et l'empreinte du paquet INSTALLE (lue dans
                           resources.manifest.json) : le serveur garde ainsi son lien avec le paquet en place
      web\                 le front recompile, sans toucher a web\titles (images du paquet) ; web\assets est vide
                           avant la pose, comme le fait l'installeur
      config\ et docs\     ceux du moteur, en miroir (un fichier disparu du moteur disparait de l'installation)
      LICENSE, NOTICE, THIRD_PARTY_*.md

    Ne touche ni a la coquille, ni au paquet de ressources, ni aux donnees. Refuse si l'installation est absente
    ou si l'application (coquille ou serveur) tourne depuis ce dossier : la fermer d'abord.

.PARAMETER InstallDir
    Dossier d'installation (defaut : %LOCALAPPDATA%\Programs\LevelUp).

.PARAMETER SkipWeb
    Reutilise apps/web/dist tel quel.

.EXAMPLE
    powershell -File apps/desktop/scripts/refresh-install.ps1
#>
[CmdletBinding()]
param(
    [string]$InstallDir = '',
    [switch]$SkipWeb
)

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$tauri = Join-Path $repo 'apps\desktop\src-tauri'
$scripts = Join-Path $repo 'apps\desktop\scripts'
if (-not $InstallDir) { $InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\LevelUp' }

function Invoke-Native {
    param([string]$What, [scriptblock]$Command)
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "$What a echoue (code $LASTEXITCODE)" }
}

$installedServer = Join-Path $InstallDir 'levelup-server.exe'
$manifest = Join-Path $InstallDir 'resources.manifest.json'
foreach ($required in $installedServer, $manifest) {
    if (-not (Test-Path $required)) { throw "Installation absente ou incomplete : $required est introuvable." }
}
$root = ((Resolve-Path $InstallDir).Path).TrimEnd('\') + '\'

$running = @(Get-Process -Name 'levelup-desktop', 'levelup-server' -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -and $_.Path.StartsWith($root, [System.StringComparison]::OrdinalIgnoreCase) })
if ($running.Count -gt 0) {
    throw ("LevelUp tourne depuis {0} ({1}) : fermer l'application avant de rafraichir." -f $root, (($running | ForEach-Object { $_.Name }) -join ', '))
}

$fingerprint = [string](Get-Content -Raw $manifest | ConvertFrom-Json).fingerprint
if ($fingerprint -notmatch '^[0-9a-f]{64}$') { throw "empreinte du paquet installe illisible dans $manifest : $fingerprint" }

# La version : celle de Cargo.toml (tauri.conf.json doit lui etre egale : check-version.sh).
$version = ((Select-String -Path (Join-Path $tauri 'Cargo.toml') -Pattern '^version\s*=\s*"([^"]+)"' | Select-Object -First 1).Matches[0].Groups[1].Value)
if (-not $version) { throw 'version introuvable dans Cargo.toml' }

if (-not $SkipWeb) {
    Push-Location (Join-Path $repo 'apps\web')
    try {
        if (-not (Test-Path 'node_modules')) { Invoke-Native 'npm ci' { npm ci --prefer-offline } }
        $env:LEVELUP_WEB_TARGET = 'desktop'  # la scene 3D n'est embarquee que dans le build du bureau
        Invoke-Native 'npm run build' { npm run build }
    }
    finally { Pop-Location }
}

$work = Join-Path $env:TEMP 'levelup-refresh'
if (Test-Path $work) { Remove-Item -Recurse -Force $work }
New-Item -ItemType Directory -Force -Path $work | Out-Null
try {
    $engine = Join-Path $work 'engine'
    & (Join-Path $scripts 'stage-bundle.ps1') -WebDist (Join-Path $repo 'apps\web\dist') -Out $engine -Version $version -EngineOnly
    $newServer = Join-Path $work 'levelup-server.exe'
    & (Join-Path $scripts 'build-server.ps1') -Out $newServer -Version $version -Fingerprint $fingerprint -Strip

    Copy-Item -Force -Path $newServer -Destination $installedServer

    # web\ : seul web\assets est vide (noms haches), web\titles appartient au paquet.
    $web = Join-Path $InstallDir 'web'
    $assets = Join-Path $web 'assets'
    if (Test-Path $assets) { Remove-Item -Recurse -Force $assets }
    New-Item -ItemType Directory -Force -Path $web | Out-Null
    Copy-Item -Path (Join-Path $engine 'web\*') -Destination $web -Recurse -Force

    foreach ($mirrored in 'config', 'docs') {
        $target = Join-Path $InstallDir $mirrored
        if (Test-Path $target) { Remove-Item -Recurse -Force $target }
        Copy-Item -Path (Join-Path $engine $mirrored) -Destination $target -Recurse -Force
    }
    Get-ChildItem -File -Path $engine | ForEach-Object { Copy-Item -Force -Path $_.FullName -Destination $InstallDir }
}
finally { Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue }

Write-Host "Installation rafraichie dans $InstallDir : serveur $version, empreinte du paquet $fingerprint conservee."

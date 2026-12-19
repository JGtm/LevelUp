<#
.SYNOPSIS
    Construit en local les installeurs NSIS de LevelUp et le paquet de ressources : les memes etapes que le job
    `desktop-build` de .github/workflows/release.yml, qui appelle ce script.

.DESCRIPTION
    Deux unites sont livrees a part (ADR 0045, amendement L24) : le MOTEUR (coquille, serveur, front compile,
    config) et le PAQUET DE RESSOURCES (images, sons, referentiel, ffmpeg). Trois fichiers en sortie :

      LevelUp_<version>_x64-setup.exe          installeur COMPLET : moteur + paquet, premiere installation
      LevelUp_<version>_x64-engine-setup.exe   installeur MOTEUR SEUL : celui de l'updater (latest.json)
      levelup-resources-<empreinte>.zip        le paquet, que l'application telecharge quand son empreinte change

    Etapes :
    1. front compile (apps/web, sauf -SkipWeb) ;
    2. ffmpeg et ffprobe LGPL (fetch-ffmpeg.ps1 : archive epinglee, somme de controle verifiee) ;
    3. moteur et paquet assembles (stage-bundle.ps1) : l'empreinte du paquet en sort ;
    4. serveur Go (build-server.ps1) pose sous le nom du sidecar, version ET empreinte du paquet dans -ldflags,
       sans symboles (-s -w : traces de panique intactes) ;
    5. coquille Rust compilee UNE fois (`npx tauri build --no-bundle`, configuration de base : a l'execution la
       coquille ne lit que la cle publique de l'updater, qui y est) ;
    6. un `npx tauri bundle --config ...` par installeur sur cet executable : tauri.bundle.conf.json (moteur +
       paquet), puis tauri.engine.conf.json (moteur seul).

    Signature de l'updater : active par -SigningKey (chemin du fichier de cle privee) OU par la variable
    d'environnement TAURI_SIGNING_PRIVATE_KEY deja posee (voie de la CI, sur un tag). Elle ajoute
    tauri.updater.conf.json a l'empaquetage du moteur seul seulement, produit le .sig de cet installeur et signe
    l'archive du paquet. -SigningPassword (ou TAURI_SIGNING_PRIVATE_KEY_PASSWORD) donne le mot de passe de la cle.
    Sans signature, aucune cle n'est necessaire.

    Avec -Quick, seul l'installeur moteur seul est construit, compresse en zlib (tauri.quick.conf.json : plus
    rapide a produire, plus gros), sans archive du paquet, dans target/release/installers-quick : un installeur de
    test, jamais livre. Le script affiche alors la commande qui l'installe par-dessus l'existant et avertit si le
    paquet installe n'est plus celui qu'il vient de construire (il faut alors l'installeur complet). Il
    n'installe rien. -Quick est incompatible avec la signature.

.PARAMETER SkipWeb
    Reutilise apps/web/dist tel quel.

.PARAMETER SigningKey
    Cle privee de l'updater : produit aussi les fichiers .sig.

.PARAMETER SigningPassword
    Mot de passe de la cle (defaut : aucun).

.PARAMETER OutDir
    Dossier des sorties, vide a chaque appel (defaut : apps/desktop/src-tauri/target/release/installers, ou
    installers-quick avec -Quick).

.PARAMETER Quick
    Seul l'installeur moteur seul, en zlib, sans archive du paquet ni signature.

.EXAMPLE
    powershell -File apps/desktop/scripts/build-installer.ps1

.EXAMPLE
    powershell -File apps/desktop/scripts/build-installer.ps1 -Quick -SkipWeb
#>
[CmdletBinding()]
param(
    [switch]$SkipWeb,
    [string]$SigningKey = '',
    [string]$SigningPassword = '',
    [string]$OutDir = '',
    [switch]$Quick
)

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$desktop = Join-Path $repo 'apps\desktop'
$tauri = Join-Path $desktop 'src-tauri'
$scripts = Join-Path $desktop 'scripts'
if (-not $OutDir) {
    $OutDir = Join-Path $tauri $(if ($Quick) { 'target\release\installers-quick' } else { 'target\release\installers' })
}

function Invoke-Native {
    param([string]$What, [scriptblock]$Command)
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "$What a echoue (code $LASTEXITCODE)" }
}

$signing = [bool]$SigningKey -or [bool]$env:TAURI_SIGNING_PRIVATE_KEY
if ($Quick -and $signing) { throw '-Quick ne se signe pas : retirer -SigningKey (et TAURI_SIGNING_PRIVATE_KEY) ou -Quick.' }

# La version : celle de Cargo.toml (tauri.conf.json doit lui etre egale : check-version.sh).
$version = ((Select-String -Path (Join-Path $tauri 'Cargo.toml') -Pattern '^version\s*=\s*"([^"]+)"' | Select-Object -First 1).Matches[0].Groups[1].Value)
if (-not $version) { throw 'version introuvable dans Cargo.toml' }

$triple = ((& rustc -vV) | Where-Object { $_ -like 'host:*' }) -replace '^host:\s*', ''
if (-not $triple) { throw 'rustc introuvable : le triple de la cible ne peut pas etre lu.' }

if (-not $SkipWeb) {
    Push-Location (Join-Path $repo 'apps\web')
    try {
        if (-not (Test-Path 'node_modules')) { Invoke-Native 'npm ci' { npm ci --prefer-offline } }
        $env:LEVELUP_WEB_TARGET = 'desktop'  # la scene 3D n'est embarquee que dans le build du bureau
        Invoke-Native 'npm run build' { npm run build }
    }
    finally { Pop-Location }
}

$ffmpeg = Join-Path $env:TEMP 'levelup-ffmpeg-out'
& (Join-Path $scripts 'fetch-ffmpeg.ps1') -OutDir $ffmpeg
if (Test-Path $OutDir) { Remove-Item -Recurse -Force $OutDir }
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$stageArgs = @{ WebDist = (Join-Path $repo 'apps\web\dist'); FfmpegDir = $ffmpeg; Version = $version }
if (-not $Quick) { $stageArgs.ArchiveDir = $OutDir }
& (Join-Path $scripts 'stage-bundle.ps1') @stageArgs
$fingerprint = (Get-Content -Raw (Join-Path $tauri 'pack-staging.fingerprint')).Trim()
if ($fingerprint -notmatch '^[0-9a-f]{64}$') { throw "empreinte du paquet illisible : $fingerprint" }

# Le serveur d'abord : build.rs de la coquille exige le sidecar present en release.
$server = Join-Path $tauri "binaries\levelup-server-$triple.exe"
& (Join-Path $scripts 'build-server.ps1') -Out $server -Version $version -Fingerprint $fingerprint -Strip

function Build-Installer {
    param([string]$Name, [string[]]$Configs, [string]$Target)
    $tauriArgs = @()
    foreach ($config in $Configs) { $tauriArgs += @('--config', "src-tauri/$config") }
    Remove-Item -Recurse -Force (Join-Path $tauri 'target\release\bundle') -ErrorAction SilentlyContinue
    Invoke-Native "tauri bundle ($Name)" { npx tauri bundle @tauriArgs }
    $built = Join-Path $tauri "target\release\bundle\nsis\LevelUp_${version}_x64-setup.exe"
    if (-not (Test-Path $built)) { throw "installeur absent : $built" }
    Move-Item -Force -Path $built -Destination (Join-Path $OutDir $Target)
    if (Test-Path "$built.sig") { Move-Item -Force -Path "$built.sig" -Destination (Join-Path $OutDir "$Target.sig") }
}

Push-Location $desktop
try {
    if (-not (Test-Path 'node_modules')) { Invoke-Native 'npm ci' { npm ci } }
    if ($SigningKey) {
        # UNE seule voie, celle de la CI : le CONTENU de la cle dans TAURI_SIGNING_PRIVATE_KEY, lu par
        # `tauri bundle` ET par `tauri signer sign`. Passer aussi `-f <chemin>` a `signer sign` est refuse (la variable
        # d'environnement est deja `--private-key` : "--private-key-path cannot be used with --private-key").
        $env:TAURI_SIGNING_PRIVATE_KEY = (Get-Content -Raw -Path (Resolve-Path $SigningKey).Path)
        $env:TAURI_SIGNING_PRIVATE_KEY_PASSWORD = $SigningPassword
    }
    # La coquille ne se compile qu'une fois : les installeurs ne different que par leurs ressources.
    Invoke-Native 'tauri build (coquille)' { npx tauri build --no-bundle }
    if ($Quick) {
        Build-Installer 'moteur seul rapide' @('tauri.engine.conf.json', 'tauri.quick.conf.json') "LevelUp_${version}_x64-engine-setup.exe"
    }
    else {
        Build-Installer 'complet' @('tauri.bundle.conf.json') "LevelUp_${version}_x64-setup.exe"
        $engineConfigs = @('tauri.engine.conf.json')
        if ($signing) { $engineConfigs += 'tauri.updater.conf.json' }
        Build-Installer 'moteur seul' $engineConfigs "LevelUp_${version}_x64-engine-setup.exe"
        if ($signing) {
            $pack = Join-Path $OutDir "levelup-resources-$fingerprint.zip"
            Invoke-Native 'signature du paquet' { npx tauri signer sign $pack }
        }
    }
}
finally { Pop-Location }

foreach ($file in Get-ChildItem -File $OutDir | Where-Object { $_.Extension -ne '.sig' }) {
    Write-Host ("{0} : {1:N1} Mo ({2} octets)" -f $file.Name, ($file.Length / 1MB), $file.Length)
}
Write-Host "Empreinte du paquet : $fingerprint ; sorties dans $OutDir"

if ($Quick) {
    $installer = Join-Path $OutDir "LevelUp_${version}_x64-engine-setup.exe"
    Write-Host "Pour l'installer par-dessus l'existant (application fermee) : & `"$installer`" /S /UPDATE"
    $manifest = Join-Path $env:LOCALAPPDATA 'Programs\LevelUp\resources.manifest.json'
    if (Test-Path $manifest) {
        $installed = (Get-Content -Raw $manifest | ConvertFrom-Json).fingerprint
        if ($installed -ne $fingerprint) {
            Write-Warning "Le paquet de ressources installe ($installed) n'est pas celui construit ($fingerprint) : cet installeur ne le met pas a jour, utiliser l'installeur complet."
        }
    }
}

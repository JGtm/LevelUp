<#
.SYNOPSIS
    Compile le serveur Go du bureau (CGO, DuckDB lie, etiquette `scene3d`) vers le chemin demande.

.DESCRIPTION
    Point unique de compilation du serveur du bureau : l'installeur (build-installer.ps1), le
    rafraichissement d'une installation (refresh-install.ps1) et le poste de developpement
    (scripts/desktop-dev.ps1) l'appellent tous. L'etiquette `scene3d` porte la scene du rejeu 3D
    (ADR 0051) : le serveur heberge ne la porte jamais. Un test d'archlint refuse `go build` avec
    cette etiquette dans un autre script.

    CGO est actif. Le gcc de msys64 n'est ajoute au PATH que s'il existe et qu'aucun gcc n'est
    deja visible : un poste ou la CI qui a son propre gcc garde le sien.

.PARAMETER Out
    Fichier executable a produire (obligatoire).

.PARAMETER Version
    Version inscrite au binaire (-X main.version ; defaut : dev).

.PARAMETER Fingerprint
    Empreinte du paquet de ressources (-X main.resourcesFingerprint) ; absente, rien n'est inscrit.

.PARAMETER Strip
    Sans symboles ni DWARF (-s -w) : les traces de panique restent lisibles.

.EXAMPLE
    powershell -File apps/desktop/scripts/build-server.ps1 -Out C:\temp\levelup-server.exe -Strip -Version 8.3.1
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Out,
    [string]$Version = 'dev',
    [string]$Fingerprint = '',
    [switch]$Strip
)

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path

$env:CGO_ENABLED = '1'
$gcc = 'C:\msys64\ucrt64\bin'
if ((Test-Path (Join-Path $gcc 'gcc.exe')) -and -not (Get-Command gcc -ErrorAction SilentlyContinue)) {
    $env:PATH = "$gcc;$env:PATH"
}

$flags = @()
if ($Strip) { $flags += '-s -w' }
$flags += "-X main.version=$Version"
if ($Fingerprint) { $flags += "-X main.resourcesFingerprint=$Fingerprint" }
$ldflags = $flags -join ' '

New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Out) | Out-Null
Write-Host "Compilation du serveur vers $Out"
Push-Location (Join-Path $repo 'apps\go-api')
try {
    & go build '-tags=scene3d' -ldflags $ldflags -o $Out ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw "go build du serveur a echoue (code $LASTEXITCODE)" }
}
finally { Pop-Location }

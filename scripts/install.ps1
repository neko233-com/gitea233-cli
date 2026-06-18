#Requires -Version 5.1
<#
.SYNOPSIS
    Install gitea233-cli on Windows
.DESCRIPTION
    Downloads and installs the latest gitea233-cli release.
.PARAMETER Version
    Specific version to install (e.g., v0.1.0). Default: latest.
.PARAMETER InstallDir
    Installation directory. Default: $env:LOCALAPPDATA\gitea233-cli
.EXAMPLE
    .\install.ps1
    .\install.ps1 -Version v0.1.0
    .\install.ps1 -InstallDir C:\Tools\gitea233-cli
#>
param(
    [string]$Version,
    [string]$InstallDir = "$env:LOCALAPPDATA\gitea233-cli"
)

$ErrorActionPreference = "Stop"

$Repo = "neko233-com/gitea233-cli"
$ApiBase = "https://api.github.com/repos/$Repo"

function Write-Status($msg) {
    Write-Host $msg -ForegroundColor Cyan
}

function Write-Success($msg) {
    Write-Host $msg -ForegroundColor Green
}

function Write-Error($msg) {
    Write-Host $msg -ForegroundColor Red
    exit 1
}

# Determine version
if (-not $Version) {
    Write-Status "Fetching latest release..."
    try {
        $release = Invoke-RestMethod -Uri "$ApiBase/releases/latest" -UseBasicParsing
        $Version = $release.tag_name
    } catch {
        Write-Error "Failed to fetch latest release: $_"
    }
}
Write-Status "Installing $Version"

# Determine asset name
$arch = if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { "32" }
$assetName = "gitea233-cli_${Version}_windows_${arch}.zip"
$downloadUrl = "https://github.com/$Repo/releases/download/$Version/$assetName"
$zipPath = Join-Path $env:TEMP "gitea233-cli.zip"

# Download
Write-Status "Downloading $assetName..."
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest -Uri $downloadUrl -OutFile $zipPath -UseBasicParsing
} catch {
    Write-Error "Download failed: $_"
}

# Extract
Write-Status "Extracting to $InstallDir..."
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}
Expand-Archive -Path $zipPath -DestinationPath $InstallDir -Force
Remove-Item $zipPath -Force

# Add to PATH if needed
$pathDirs = $env:PATH -split ";"
if ($pathDirs -notcontains $InstallDir) {
    Write-Status "Adding to PATH..."
    $env:PATH = "$InstallDir;$env:PATH"

    # Persist to user PATH
    $userPath = [Environment]::GetEnvironmentVariable("PATH", "User")
    if ($userPath -notlike "*$InstallDir*") {
        [Environment]::SetEnvironmentVariable("PATH", "$InstallDir;$userPath", "User")
        Write-Success "Added to user PATH (restart terminal to take effect)"
    }
}

# Verify
$exe = Join-Path $InstallDir "gitea233-cli.exe"
if (Test-Path $exe) {
    Write-Success "Installed: $exe"
    & $exe system version
} else {
    Write-Error "Installation failed: binary not found"
}

# Setup config
Write-Status ""
Write-Status "Quick setup:"
Write-Status '  $env:GITEA_SERVER = "https://gitea.neko233.com"'
Write-Status '  $env:GITEA_TOKEN = "your-token-here"'
Write-Status '  $env:JENKINS_URL = "http://192.168.110.42:8080"'
Write-Status '  $env:JENKINS_USER = "root"'
Write-Status '  $env:JENKINS_PASS = "your-password"'
Write-Status ""
Write-Status "Usage: gitea233-cli --help"

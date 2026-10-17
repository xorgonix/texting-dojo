#
# scripts/backup.ps1 — zip the live pb_data database into backups/.
#
# pb_data/ is the ENTIRE database for this app (SQLite + uploaded files). This
# script stops nothing and copies nothing while the server runs on the same
# data: it refuses to run while an instance is listening, because copying a
# live SQLite file mid-write produces a backup that may not restore.
#
# Stop the server, run this, start the server back up. Or schedule it around
# server downtime, e.g. nightly at 03:00 from an elevated prompt:
#
#   schtasks /Create /TN "texting-dojo backup" /SC DAILY /ST 03:00 `
#     /TR "pwsh -NoProfile -File D:\Dev\texting-dojo\scripts\backup.ps1"
#
param(
    [int]$Keep = 7,
    [string]$Destination = (Join-Path (Split-Path -Parent $PSScriptRoot) 'backups')
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$pbData = Join-Path $root 'pb_data'

if (-not (Test-Path -LiteralPath $pbData)) {
    Write-Output "FAIL  pb_data not found at $pbData — nothing to back up."
    exit 1
}

# Refuse to snapshot a live server: read the listen port from config.json and
# check for a listener, exactly like scripts/verify.ps1 does.
$port = $null
try {
    $configPath = Join-Path $root 'config.json'
    $cfg = (Get-Content -LiteralPath $configPath -Raw | ConvertFrom-Json)
    $port = ($cfg.server.http_address.Split(':')[-1])
} catch {
    # config.json missing/unreadable — default port 8090 check still applies.
    $port = 8090
}
if ($port -and (Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue)) {
    Write-Output "FAIL  an instance is listening on port $port — stop the server before backing up (sqlite must be quiescent)."
    exit 2
}

New-Item -ItemType Directory -Force -Path $Destination | Out-Null
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$zip = Join-Path $Destination "pb_data-$stamp.zip"

# Compress-Archive handles open -wal/-shm files fine once nobody is writing.
Compress-Archive -Path (Join-Path $pbData '*') -DestinationPath $zip -CompressionLevel Optimal
$size = '{0:N0}' -f ((Get-Item $zip).Length)
Write-Output "PASS  backup written: $zip ($size bytes)"

# Rotate: delete the oldest backups beyond $Keep.
$backups = Get-ChildItem -LiteralPath $Destination -Filter 'pb_data-*.zip' | Sort-Object Name -Descending
if ($backups.Count -gt $Keep) {
    foreach ($old in ($backups | Select-Object -Skip $Keep)) {
        Remove-Item -LiteralPath $old.FullName -Force
        Write-Output "PRUNE removed $($old.Name) (keeping $Keep)"
    }
}
exit 0

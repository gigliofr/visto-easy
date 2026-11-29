# Aggiorna la copia di riserva dei testi gestiti su content-hub (internal/content/snapshot.json).
# Va lanciato prima di un rilascio, dopo aver pubblicato modifiche ai testi:
# l'app la usa solo se content-hub non risponde.
#
#   powershell -File scripts/update-content-snapshot.ps1
param(
    [string]$Url = $(if ($env:CONTENT_HUB_URL) { $env:CONTENT_HUB_URL } else { "https://content-hub.geniuscrafters.it" }),
    [string]$Space = "visto-easy"
)
$ErrorActionPreference = "Stop"
$headers = @{}
if ($env:CONTENT_HUB_KEY) { $headers["Authorization"] = "Bearer $($env:CONTENT_HUB_KEY)" }
$out = Join-Path $PSScriptRoot "..\internal/content/snapshot.json"
Invoke-WebRequest -Uri "$Url/v1/spaces/$Space/export" -Headers $headers -OutFile $out -UseBasicParsing
$n = ((Get-Content $out -Raw | ConvertFrom-Json).entries).Count
Write-Host "Snapshot aggiornato: $n contenuti in $out"

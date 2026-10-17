#
# scripts/verify.ps1 — smoke-test harness for Texting with Intention.
#
# Start the server from config.json, wait for it to answer, hit the routes a
# visitor hits, optionally fire one demo turn, then tear everything down —
# including the child server process that `go run` leaves behind (stopping
# `go` alone is NOT enough and leaves a stale instance bound to the port).
#
# Usage (from anywhere):
#   pwsh -NoProfile -File scripts/verify.ps1 [-TimeoutSeconds 90] [-SkipDemo]
#

param(
    [int]$TimeoutSeconds = 90,
    [switch]$SkipDemo
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot

function Step($msg) { Write-Output ("- " + $msg) }
function Pass($msg) { Write-Output ("PASS  " + $msg) }
function Fail($msg) { Write-Output ("FAIL  " + $msg) }

# 1. config.json must exist (the app refuses to start without it).
$configPath = Join-Path $root 'config.json'
if (-not (Test-Path -LiteralPath $configPath)) {
    Write-Output "FAIL  config.json not found — copy config.example.json to config.json first."
    exit 1
}
Step "config.json found"

# 2. Resolve the HTTP address from config (listen address, tested over loopback).
$address = $null
try {
    $cfgRaw = Get-Content -LiteralPath $configPath -Raw
    $cfg = $cfgRaw | ConvertFrom-Json
    $address = $cfg.server.http_address
} catch {
    Write-Output "FAIL  config.json is not valid JSON: $($_.Exception.Message)"
    exit 1
}
if ([string]::IsNullOrWhiteSpace($address)) {
    Write-Output "FAIL  server.http_address is empty in config.json."
    exit 1
}
$port = ($address.Split(':')[-1])
$base = "http://127.0.0.1:$port"

# 3. Bail out early if something already owns the port (stale instance risk).
$busy = Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue
if ($busy) {
    $pids = ($busy | Select-Object -Unique -ExpandProperty OwningProcess) -join ','
    Write-Output "FAIL  port $port is already listening (PID $pids). Stop that instance first, then re-run."
    exit 2
}
Step "port $port free"

# Recursively stop a process tree (go run -> build cache binary).
function Stop-Tree([int]$ParentId) {
    $children = Get-CimInstance Win32_Process -Filter "ParentProcessId=$ParentId" -ErrorAction SilentlyContinue
    foreach ($child in $children) {
        Stop-Tree ([int]$child.ProcessId)
    }
    Stop-Process -Id $ParentId -Force -ErrorAction SilentlyContinue
}

$goProc = $null
$failures = 0

try {
    # 4. Start the server.
    $goProc = Start-Process -FilePath 'go' -ArgumentList @('run', '.', 'serve') `
        -WorkingDirectory $root -PassThru -WindowStyle Hidden
    Step "server starting (go run . serve, port $port)"

    # 5. Wait for the landing page to answer.
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    $ready = $false
    while (-not $ready -and (Get-Date) -lt $deadline) {
        Start-Sleep -Milliseconds 700
        try {
            $resp = Invoke-WebRequest -UseBasicParsing -Uri "$base/" -TimeoutSec 5
            if ($resp.StatusCode -eq 200) { $ready = $true }
        } catch { }
    }
    if (-not $ready) {
        Fail "server did not answer within ${TimeoutSeconds}s"
        $failures++
        return
    }
    Pass "server up at $base"

    # 6. Route checks a visitor performs.
    foreach ($path in @('/', '/login', '/register', '/help')) {
        try {
            $r = Invoke-WebRequest -UseBasicParsing -Uri "$base$path" -TimeoutSec 10
            if ($r.StatusCode -eq 200) { Pass "GET $path -> 200" }
            else { Fail "GET $path -> $($r.StatusCode)"; $failures++ }
        } catch {
            Fail "GET $path -> $($_.Exception.Message)"
            $failures++
        }
    }

    # The redesigned hero contains the live demo phone; make sure it rendered.
    try {
        $landing = Invoke-WebRequest -UseBasicParsing -Uri "$base/" -TimeoutSec 10
        if ($landing.Content -match 'mockup-phone') { Pass "landing renders the demo phone mockup" }
        else { Fail "landing page is missing the mockup-phone hero"; $failures++ }
    } catch { Fail "landing re-fetch failed: $($_.Exception.Message)"; $failures++ }

    # 7. One demo turn. 200 = live LLM replied; 502 = graceful degradation when
    #    no LLM is running. Anything else is a regression.
    if (-not $SkipDemo) {
        try {
            $r = Invoke-WebRequest -UseBasicParsing -Uri "$base/demo/turn" -Method Post `
                -Body 'message=hey' -ContentType 'application/x-www-form-urlencoded' -TimeoutSec 75
            Pass "POST /demo/turn -> 200 (live reply)"
        } catch {
            $code = 0
            if ($_.Exception.Response -and $_.Exception.Response.StatusCode) {
                $code = [int]$_.Exception.Response.StatusCode.value__
            }
            if ($code -eq 502) { Pass "POST /demo/turn -> 502 (LLM down, graceful fallback)" }
            else { Fail "POST /demo/turn -> unexpected ${code}: $($_.Exception.Message)"; $failures++ }
        }
    }

    # 8. Summary.
    if ($failures -eq 0) { Write-Output "ALL CHECKS PASSED"; exit 0 }
    Write-Output "$failures check(s) FAILED"
    exit 1
} finally {
    if ($goProc) {
        Step "tearing down server process tree"
        Stop-Tree ([int]$goProc.Id)
    }
}

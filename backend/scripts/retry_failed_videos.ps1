param(
    [string]$Status = "3",
    [int]$Limit = 0,
    [string]$MySQLPassword = $env:MYSQL_ROOT_PASSWORD,
    [switch]$IncludeDeleted,
    [switch]$DryRun
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($MySQLPassword)) {
    $MySQLPassword = "change_me"
}

function Test-StatusList([string]$raw) {
    $parts = $raw.Split(",") | ForEach-Object { $_.Trim() } | Where-Object { $_ -ne "" }
    if ($parts.Count -eq 0) {
        throw "Status cannot be empty."
    }

    $valid = @()
    foreach ($p in $parts) {
        if ($p -notmatch '^[0-3]$') {
            throw "Invalid status value: $p (allowed: 0,1,2,3)"
        }
        if ($valid -notcontains $p) {
            $valid += $p
        }
    }
    return ($valid -join ",")
}

$statusCsv = Test-StatusList $Status
$whereDeleted = ""
if (-not $IncludeDeleted) {
    $whereDeleted = " AND status = 1"
}

$limitSql = ""
if ($Limit -gt 0) {
    $limitSql = " LIMIT $Limit"
}

$sql = "SELECT id,video_url FROM videos WHERE transcode_status IN ($statusCsv)$whereDeleted ORDER BY id ASC$limitSql;"
$rows = docker compose exec mysql mysql -N -uroot -p$MySQLPassword -D petplanet -e $sql

if (-not $rows -or $rows.Count -eq 0) {
    Write-Host "No matched videos. status=[$statusCsv]"
    exit 0
}

Write-Host "Matched videos: $($rows.Count)"
$queued = 0

foreach ($line in $rows) {
    $parts = $line -split "`t", 2
    if ($parts.Length -ne 2) {
        Write-Warning "Skip malformed row: $line"
        continue
    }

    $id = [int64]$parts[0]
    $url = $parts[1]
    Write-Host "video_id=$id url=$url"

    if ($DryRun) {
        continue
    }

    $json = ([ordered]@{video_id=$id;video_url=$url} | ConvertTo-Json -Compress)
    $json | docker compose exec -T redis redis-cli -x LPUSH video:transcode:queue | Out-Null
    $queued++
}

if ($DryRun) {
    Write-Host "DryRun: no task enqueued."
    exit 0
}

$queueLen = docker compose exec redis redis-cli LLEN video:transcode:queue
Write-Host "Enqueued: $queued"
Write-Host "Queue length now: $queueLen"

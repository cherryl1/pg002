# Start the current API and Vite against the project's local MySQL container.
# Keep this terminal open. Ctrl+C stops the local processes, not MySQL.
$ErrorActionPreference = 'Stop'

function Test-Pg002Port([int]$Port) {
    $client = [Net.Sockets.TcpClient]::new()
    try {
        return $client.ConnectAsync('127.0.0.1', $Port).Wait(300) -and $client.Connected
    } catch {
        return $false
    } finally {
        $client.Dispose()
    }
}

Push-Location $PSScriptRoot
$api = $null
$binary = Join-Path $env:TEMP ("pg002-" + [guid]::NewGuid().ToString('N') + ".exe")
$oldDsn = $env:MYSQL_DSN
$oldAddress = $env:PG002_ADDR
$oldTarget = $env:PG002_API_TARGET
try {
    if (!(Test-Pg002Port 3307)) {
        throw 'MySQL is offline. Run: docker compose up -d --wait db'
    }
    foreach ($port in 5173, 8081) {
        if (Test-Pg002Port $port) { throw "Port $port is already in use. Check the existing server first." }
    }
    $node = (Get-Command node.exe -ErrorAction SilentlyContinue).Source
    $framework = Join-Path $env:USERPROFILE '.cache\codex-runtimes\codex-primary-runtime\selected-framework'
    if (!$node -and (Test-Path -LiteralPath $framework)) {
        $node = Join-Path (Get-Content -LiteralPath $framework -First 1) 'dependencies\node\bin\node.exe'
    }
    if (!$node -or !(Test-Path -LiteralPath $node)) { throw 'Install Node.js 22.12+ or 24.' }
    if (!(Test-Path 'web/node_modules/vite/bin/vite.js')) { throw 'Run: pnpm --dir web install --frozen-lockfile' }
    $password = (Get-Content .env | Where-Object { $_ -match '^PG002_DB_PASSWORD=' }) -replace '^PG002_DB_PASSWORD=', ''
    if (!$password) { throw 'Check PG002_DB_PASSWORD in .env.' }

    Write-Host 'Building pg002...'
    go build -o $binary .
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
    $env:PG002_ADDR = '127.0.0.1:8081'
    $env:MYSQL_DSN = "pg002:${password}@tcp(127.0.0.1:3307)/pg002?charset=utf8mb4&parseTime=true&loc=Local"
    $api = Start-Process -FilePath $binary -WindowStyle Hidden -PassThru
    $env:MYSQL_DSN = $oldDsn
    $env:PG002_ADDR = $oldAddress
    for ($i = 0; $i -lt 60; $i++) {
        if ($api.HasExited) { throw 'API stopped. Check MySQL, .env and port 8081.' }
        if (Test-Pg002Port 8081) { break }
        Start-Sleep -Milliseconds 250
    }
    $env:PG002_API_TARGET = 'http://127.0.0.1:8081'
    $health = Invoke-RestMethod "$env:PG002_API_TARGET/healthz" -TimeoutSec 5
    if ($health.status -ne 'ok') { throw 'API health check failed.' }
    Set-Location web
    Write-Host 'Keep this terminal open. Press Ctrl+C to stop.'
    & $node node_modules/vite/bin/vite.js --host 127.0.0.1 --port 5173 --strictPort
} finally {
    $env:MYSQL_DSN = $oldDsn
    $env:PG002_ADDR = $oldAddress
    $env:PG002_API_TARGET = $oldTarget
    Pop-Location
    if ($api -and !$api.HasExited) {
        $api.Kill()
        $api.WaitForExit()
    }
    if (Test-Path -LiteralPath $binary) { Remove-Item -LiteralPath $binary }
}

param([string]$PostgresBin)

$ErrorActionPreference = 'Stop'

if (-not (Test-Path -LiteralPath (Join-Path $PSScriptRoot 'accounts_integration_test.go') -PathType Leaf)) {
    throw 'Открой папку DevTree, в которой применён патч с тестами аккаунтов.'
}
$go = Get-Command 'go.exe' -CommandType Application

if (-not $PostgresBin) {
    $initdbCommand = Get-Command 'initdb.exe' -CommandType Application -ErrorAction SilentlyContinue
    if ($initdbCommand) {
        $PostgresBin = Split-Path -Parent $initdbCommand.Source
    } else {
        $installRoot = Join-Path $env:ProgramFiles 'PostgreSQL'
        $installation = Get-ChildItem -LiteralPath $installRoot -Directory -ErrorAction SilentlyContinue |
            Where-Object { $_.Name -match '^\d+$' -and (Test-Path -LiteralPath (Join-Path $_.FullName 'bin\initdb.exe')) } |
            Sort-Object -Property { [int]$_.Name } -Descending |
            Select-Object -First 1
        if ($installation) {
            $PostgresBin = Join-Path $installation.FullName 'bin'
        }
    }
}
if (-not $PostgresBin) {
    throw 'Укажи папку bin установленной PostgreSQL через параметр -PostgresBin.'
}

$initdb = Join-Path $PostgresBin 'initdb.exe'
$pgCtl = Join-Path $PostgresBin 'pg_ctl.exe'
$psql = Join-Path $PostgresBin 'psql.exe'
foreach ($program in @($initdb, $pgCtl, $psql)) {
    if (-not (Test-Path -LiteralPath $program -PathType Leaf)) {
        throw "Файл $program не найден. Проверь путь в -PostgresBin."
    }
}

# Адрес и учётная запись совпадают с настройками Go-тестов.
$testHost = '127.0.0.1'
$testPort = 55432
$testName = 'devtree_test'
$tempRoot = Join-Path ([System.IO.Path]::GetTempPath()) ("devtree-test-" + [guid]::NewGuid().ToString('N'))
$dataDir = Join-Path $tempRoot 'data'
$passwordFile = Join-Path $tempRoot 'password.txt'
$serverLog = Join-Path $tempRoot 'postgres.log'
$pidFile = Join-Path $dataDir 'postmaster.pid'

New-Item -ItemType Directory -Path $tempRoot | Out-Null
try {
    Set-Content -LiteralPath $passwordFile -Value $testName -Encoding Ascii
    & $initdb -D $dataDir -U $testName -A scram-sha-256 --encoding=UTF8 --locale=C "--pwfile=$passwordFile"
    if ($LASTEXITCODE -ne 0) {
        throw 'Не удалось создать временную PostgreSQL.'
    }
    Remove-Item -LiteralPath $passwordFile

    Add-Content -LiteralPath (Join-Path $dataDir 'postgresql.conf') -Encoding Ascii -Value @(
        "listen_addresses = '$testHost'"
        "port = $testPort"
    )
    & $pgCtl start -D $dataDir -l $serverLog -w -t 45
    if ($LASTEXITCODE -ne 0) {
        if (Test-Path -LiteralPath $serverLog) {
            Get-Content -LiteralPath $serverLog -Tail 20
        }
        throw "Не удалось запустить тестовую PostgreSQL на порту $testPort."
    }

    $connection = "host=$testHost hostaddr=$testHost port=$testPort dbname=postgres user=$testName password=$testName sslmode=disable connect_timeout=5"
    & $psql -X -w -d $connection -v ON_ERROR_STOP=1 -c "CREATE DATABASE $testName"
    if ($LASTEXITCODE -ne 0) {
        throw 'Не удалось создать тестовую базу devtree_test.'
    }

    & $go.Source test -C $PSScriptRoot -tags=integration -coverpkg=devtree/internal/app -count=1 -v ./...
    $testResult = $LASTEXITCODE
} finally {
    $stopped = $true
    if (Test-Path -LiteralPath $pidFile) {
        & $pgCtl stop -D $dataDir -m fast -w -t 45
        $stopped = $LASTEXITCODE -eq 0
    }
    if ($stopped) {
        Remove-Item -LiteralPath $tempRoot -Recurse -Force
    } else {
        Write-Warning "Не удалось остановить тестовую PostgreSQL. Временная папка осталась в $tempRoot."
        $testResult = 1
    }
}

exit $testResult

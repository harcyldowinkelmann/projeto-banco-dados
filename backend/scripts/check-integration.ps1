$ErrorActionPreference = 'Stop'
$OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$taskProjectRoot = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$taskOriginalDirectory = (Get-Location).Path
$taskVariables = @('DB_HOST', 'DB_PORT', 'DB_USER', 'DB_PASSWORD', 'TEST_DB_NAME', 'GOCACHE', 'GOMODCACHE')
$taskOriginalEnvironment = @{}
foreach ($taskVariable in $taskVariables) {
    $taskOriginalEnvironment[$taskVariable] = [Environment]::GetEnvironmentVariable($taskVariable, 'Process')
}
$taskDatabaseName = 'ubs_aulas11_check_' + [guid]::NewGuid().ToString('N')
$taskCreated = $false
try {
    Set-Location -LiteralPath $taskProjectRoot
    $taskPassword = docker compose exec -T mysql printenv MYSQL_ROOT_PASSWORD
    if ($LASTEXITCODE -ne 0 -or !$taskPassword) { throw 'Não foi possível obter a configuração do contêiner MySQL.' }
    $taskPort = docker compose port mysql 3306
    if ($LASTEXITCODE -ne 0 -or $taskPort -notmatch ':(\d+)$') { throw 'Não foi possível identificar a porta do MySQL.' }
    $env:DB_HOST = '127.0.0.1'
    $env:DB_PORT = $Matches[1]
    $env:DB_USER = 'root'
    $env:DB_PASSWORD = $taskPassword.Trim()
    $env:TEST_DB_NAME = $taskDatabaseName
    $env:GOCACHE = Join-Path $taskProjectRoot '.cache/go-build'
    $env:GOMODCACHE = Join-Path $taskProjectRoot '.cache/go-mod'

    "CREATE DATABASE ``$taskDatabaseName``;" | docker compose exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql --user=root --batch'
    if ($LASTEXITCODE -ne 0) { throw 'Não foi possível criar o banco isolado.' }
    $taskCreated = $true
    $taskScript = Get-Content -Raw -Encoding UTF8 -LiteralPath 'database/init/001-schema-and-data.sql'
    $taskScript.Replace('`mydb`', ('`' + $taskDatabaseName + '`')) | docker compose exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql --user=root --default-character-set=utf8mb4 --batch' | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'Não foi possível preparar a carga de teste.' }
    Set-Location -LiteralPath (Join-Path $taskProjectRoot 'backend')
    go test -count=1 -run TestMySQLRegistrations -v ./internal/httpapi
    if ($LASTEXITCODE -ne 0) { throw 'A verificação de integração falhou.' }
} finally {
    Set-Location -LiteralPath $taskProjectRoot
    if ($taskCreated) {
        if ($taskDatabaseName -notmatch '^ubs_aulas11_check_[a-f0-9]{32}$') { throw 'Nome inesperado para o banco temporário; limpeza interrompida.' }
        "DROP DATABASE ``$taskDatabaseName``;" | docker compose exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql --user=root --batch'
        if ($LASTEXITCODE -ne 0) { Write-Warning "A limpeza do banco temporário $taskDatabaseName falhou." }
    }
    foreach ($taskVariable in $taskVariables) {
        [Environment]::SetEnvironmentVariable($taskVariable, $taskOriginalEnvironment[$taskVariable], 'Process')
    }
    Set-Location -LiteralPath $taskOriginalDirectory
}

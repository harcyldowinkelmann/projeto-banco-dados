#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
$taskProjectRoot = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$taskOriginalDirectory = (Get-Location).Path
$taskOriginalEncoding = $OutputEncoding
try {
    Set-Location -LiteralPath $taskProjectRoot
    $OutputEncoding = [System.Text.UTF8Encoding]::new($false)
    $taskBackupDirectory = Join-Path $taskProjectRoot '.cache/backups'
    [IO.Directory]::CreateDirectory($taskBackupDirectory) | Out-Null
    $taskBackupPath = Join-Path $taskBackupDirectory ('mydb-before-encoding-' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '-' + [guid]::NewGuid().ToString('N') + '.sql')

    # Capture the dump bytes directly, including accents, without shell transcoding.
    $taskStartInfo = [Diagnostics.ProcessStartInfo]::new()
    $taskStartInfo.FileName = 'docker'
    $taskStartInfo.WorkingDirectory = $taskProjectRoot
    $taskStartInfo.UseShellExecute = $false
    $taskStartInfo.CreateNoWindow = $true
    $taskStartInfo.RedirectStandardOutput = $true
    $taskStartInfo.RedirectStandardError = $true
    foreach ($taskArgument in @('compose', 'exec', '-T', 'mysql', 'sh', '-c', 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysqldump --user=root --single-transaction --routines --triggers --events --no-tablespaces --set-gtid-purged=OFF --default-character-set=utf8mb4 mydb')) {
        $taskStartInfo.ArgumentList.Add($taskArgument)
    }
    $taskProcess = [Diagnostics.Process]::new()
    $taskProcess.StartInfo = $taskStartInfo
    $taskStream = $null
    try {
        if (!$taskProcess.Start()) { throw 'Não foi possível iniciar o backup.' }
        $taskErrorOutput = $taskProcess.StandardError.ReadToEndAsync()
        $taskStream = [IO.File]::Open($taskBackupPath, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write)
        $taskProcess.StandardOutput.BaseStream.CopyTo($taskStream)
        $taskProcess.WaitForExit()
        if ($taskProcess.ExitCode -ne 0) { throw ('O backup falhou. Nenhum reparo foi executado. ' + $taskErrorOutput.GetAwaiter().GetResult()) }
    } finally {
        if ($null -ne $taskStream) { $taskStream.Dispose() }
        $taskProcess.Dispose()
    }
    if ((Get-Item -LiteralPath $taskBackupPath).Length -eq 0) { throw 'O backup está vazio. Nenhum reparo foi executado.' }
    Write-Output "Backup preservado em: $taskBackupPath"

    $taskRepair = Get-Content -Raw -Encoding UTF8 -LiteralPath 'database/maintenance/repair-seed-encoding.sql'
    $taskRepair | docker compose exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql --user=root --default-character-set=utf8mb4 --batch --raw mydb'
    if ($LASTEXITCODE -ne 0) { throw 'A correção falhou. O backup anterior foi preservado.' }
} finally {
    $OutputEncoding = $taskOriginalEncoding
    Set-Location -LiteralPath $taskOriginalDirectory
}

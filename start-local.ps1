# Windows development only. Run in its own PowerShell process.
param([string]$MySqlHome, [switch]$DownloadMySQL, [switch]$Check, [switch]$Hot)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
$local = Join-Path $PSScriptRoot '.local'
$data = Join-Path $local 'data'
$port = 13388
$version = 'mysql-8.4.13.1-winx64'
if ($Hot -and !$Check) {
    $cli = Get-Command tz-gin.exe -CommandType Application -ErrorAction SilentlyContinue
    if ($cli) { $tz = $cli.Source }
    else { $tz = Join-Path $PSScriptRoot '..\..\work\cli\tz-gin.exe' }
    if (!(Test-Path $tz)) { throw 'Install tz-gin or omit -Hot. See README.' }
    if ((Test-Path '.\tmp') -and (Get-ChildItem -Force -LiteralPath '.\tmp' | Where-Object Name -ne 'main.exe')) {
        throw 'tz-gin cleans tmp on exit. Preserve your existing tmp files first or omit -Hot.'
    }
}
New-Item -ItemType Directory -Force -Path $local | Out-Null
if (!$MySqlHome) {
    $MySqlHome = Join-Path $local $version
    $shared = Join-Path $PSScriptRoot "..\..\work\$version"
    if (!(Test-Path $MySqlHome) -and (Test-Path "$shared\bin\mysqld.exe")) {
        $MySqlHome = (Resolve-Path $shared).Path
    }
}
if (!(Test-Path "$MySqlHome\bin\mysqld.exe") -and $DownloadMySQL) {
    $archive = Join-Path $local 'mysql.zip'
    curl.exe -fSL "https://cdn.mysql.com/Downloads/MySQL-8.4/$version.zip" -o $archive
    if ($LASTEXITCODE -ne 0 -or (Get-FileHash $archive -Algorithm MD5).Hash -ne 'd05e97a33b1bb0f49d88f09447bc3f9c') {
        throw 'MySQL download failed or checksum mismatch.'
    }
    tar.exe -xf $archive -C $local "$version/bin" "$version/share" "$version/lib/plugin"
    if ($LASTEXITCODE -ne 0) { throw 'MySQL extraction failed.' }
    $MySqlHome = Join-Path $local $version
}
foreach ($name in 'mysqld','mysqladmin','mysql') {
    $tool = Join-Path $MySqlHome "bin\$name.exe"
    if (!(Test-Path $tool)) { throw 'MySQL 8.4 missing. See README or use -DownloadMySQL.' }
    $signature = Get-AuthenticodeSignature $tool
    if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch 'Oracle America') {
        throw "Check Oracle signature on $tool"
    }
}
function New-RandomHex {
    $bytes = New-Object byte[] 32
    $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
    try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
    return [BitConverter]::ToString($bytes).Replace('-','')
}
function Assert-FreePort([int]$number) {
    $listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, $number)
    try { $listener.Start() } catch { throw "Local port $number is busy. Close the earlier instance first." }
    finally { $listener.Stop() }
}
Assert-FreePort $port
Assert-FreePort 8088
$server = Join-Path $MySqlHome 'bin\mysqld.exe'
$admin = Join-Path $MySqlHome 'bin\mysqladmin.exe'
$client = Join-Path $MySqlHome 'bin\mysql.exe'
$settings = Join-Path $local 'dev.json'
$initFile = Join-Path $local 'bootstrap.sql'
$clientFile = Join-Path $local 'admin.cnf'
if (!(Test-Path $settings)) {
    if (Test-Path $data) { throw 'Existing database has no dev.json. Refusing to change it.' }
    @{ root = New-RandomHex; app = New-RandomHex; secret = New-RandomHex } |
        ConvertTo-Json | Set-Content $settings -Encoding ASCII
}
$keys = Get-Content -LiteralPath $settings -Raw | ConvertFrom-Json
foreach ($key in @($keys.root, $keys.app, $keys.secret)) {
    if ($key -notmatch '^[A-F0-9]{64}$') { throw 'Invalid .local/dev.json' }
}
@('[client]','user=root',"password=$($keys.root)",'host=127.0.0.1',"port=$port",'protocol=TCP') |
    Set-Content $clientFile -Encoding ASCII
if (!(Test-Path $data)) {
    Write-Host 'Initializing an isolated MySQL database...'
    @("ALTER USER 'root'@'localhost' IDENTIFIED BY '$($keys.root)';",
      'CREATE DATABASE IF NOT EXISTS tenzor_forum CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;',
      "CREATE USER IF NOT EXISTS 'forum_dev'@'127.0.0.1' IDENTIFIED BY '$($keys.app)';",
      "GRANT ALL PRIVILEGES ON tenzor_forum.* TO 'forum_dev'@'127.0.0.1';") |
        Set-Content $initFile -Encoding ASCII
    & $server --no-defaults "--basedir=$MySqlHome" "--datadir=$data" --initialize-insecure --console
    if ($LASTEXITCODE -ne 0) { throw 'MySQL initialization failed.' }
}
$options = @('--no-defaults', "--basedir=""$MySqlHome""", "--datadir=""$data""",
    '--bind-address=127.0.0.1', "--port=$port", '--mysqlx=OFF', '--secure-file-priv=NULL',
    "--log-error=""$local\mysql.err""")
if (Test-Path $initFile) { $options += "--init-file=""$initFile""" }
$db = Start-Process -FilePath $server -ArgumentList $options -PassThru -WindowStyle Hidden
try {
    $ready = $false
    for ($i=0; $i -lt 100; $i++) {
        Start-Sleep -Milliseconds 300
        if ($db.HasExited) { break }
        & $client "--defaults-file=$clientFile" --connect-timeout=1 -e 'SELECT 1' tenzor_forum *> $null
        if ($LASTEXITCODE -eq 0) { $ready = $true; break }
    }
    if (!$ready) { throw "MySQL startup failed. See $local\mysql.err" }
    if (Test-Path $initFile) { Remove-Item -LiteralPath $initFile }
    $env:APP_MYSQL_HOST='127.0.0.1'
    $env:APP_MYSQL_PORT="$port"
    $env:APP_MYSQL_NAME='tenzor_forum'
    $env:APP_MYSQL_USER='forum_dev'
    $env:APP_MYSQL_PASS=$keys.app
    $env:APP_SECRET=$keys.secret
    $adminFile = Join-Path $local 'forum-admin.json'
    if (!(Test-Path $adminFile)) {
        @{ studentNo = '90000000001'; password = (New-RandomHex).Substring(0,24) } |
            ConvertTo-Json | Set-Content $adminFile -Encoding ASCII
    }
    $account = Get-Content -LiteralPath $adminFile -Raw | ConvertFrom-Json
    $env:APP_ADMIN_STUDENT_NO=$account.studentNo
    $env:APP_ADMIN_PASSWORD=$account.password
    Write-Host "Forum admin credentials: $adminFile"
    $env:APP_LANGUAGE='zh'
    $env:APP_LOG_LEVEL='info'
    $env:APP_PROD=''
    if (Test-Path -LiteralPath '.env') {
        Write-Host 'Using the isolated database. Run go run . directly if you want your .env settings.'
    }
    if ($Check) {
        # Concurrency checks need independent committed transactions.
        & $client "--defaults-file=$clientFile" -e "CREATE DATABASE IF NOT EXISTS tenzor_forum_check CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci; GRANT ALL PRIVILEGES ON tenzor_forum_check.* TO 'forum_dev'@'127.0.0.1';"
        if ($LASTEXITCODE -ne 0) { throw 'Could not initialize the isolated test database.' }
        $env:APP_MYSQL_NAME='tenzor_forum_check'
        go test -p 1 -count=1 ./...
        if ($LASTEXITCODE -ne 0) { throw 'Go tests failed.' }
        go vet ./...
        if ($LASTEXITCODE -ne 0) { throw 'Go vet failed.' }
    } else {
        Write-Host 'Starting http://127.0.0.1:8088/api (Ctrl+C to stop)'
        if ($Hot) { & $tz run } else { go run . }
        if ($LASTEXITCODE -ne 0) { throw 'Go server stopped.' }
    }
} finally {
    if (!$db.HasExited) {
        & $admin "--defaults-file=$clientFile" --connect-timeout=3 shutdown
        $null = $db.WaitForExit(10000)
    }
}

param([Parameter(Mandatory=$true)][string]$Release)
$ErrorActionPreference='Stop'
$base=$env:RUNNER_TEMP
$pkg=Join-Path $base 'native75-signed-package'
Expand-Archive (Join-Path $Release 'HOJA-NativeOnly-1.66.75.zip') $pkg
$old=Join-Path $base 'native74-source-package'
Expand-Archive 'stable/native-v1/HOJA-NativeOnly-1.66.74.zip' $old
$relative='TeacherToolsWebView2OnlinePilotNative\hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
function Invoke-Setup([string]$exe,[string[]]$argv) {
  $proc=Start-Process -FilePath $exe -ArgumentList $argv -PassThru
  if(-not $proc.WaitForExit(120000)){try{$proc.Kill()}catch{};throw "setup timeout $exe"}
  if($proc.ExitCode -ne 0){throw "setup failed $($proc.ExitCode) $exe"}
}
function Test-Installed([string]$root) {
  $v=Get-Content -Raw (Join-Path $root 'local\TeacherToolsLocal\release.json')|ConvertFrom-Json
  if($v.version -cne '1.66.75'){throw 'installed version'}
  foreach($n in @('HOJA-Start.exe','Setup.exe','native-migration-origin.json','manifest.json')){if(-not (Test-Path (Join-Path $root $n))){throw "missing $n"}}
  $h=(Get-FileHash (Join-Path $pkg 'Setup.exe')).Hash
  if((Get-FileHash (Join-Path $root 'Setup.exe')).Hash -cne $h -or (Get-FileHash (Join-Path $root 'HOJA-Start.exe')).Hash -cne $h){throw 'launcher identity'}
}
function Test-RealStartup([string]$root) {
  # Exact publisher-signed binary, real external process and worker; no external feed download yet.
  [IO.File]::WriteAllText((Join-Path $root 'native-auto-update.txt'),'off')
  $ready=Join-Path $root 'native-launch.ready';$stop=Join-Path $root 'native-launch.stop'
  Remove-Item $ready,$stop -Force -ErrorAction SilentlyContinue
  $boot=Start-Process (Join-Path $root 'HOJA-Start.exe') -ArgumentList '--start' -PassThru
  try{
    $deadline=[DateTime]::UtcNow.AddSeconds(90)
    while(-not (Test-Path $ready) -and [DateTime]::UtcNow -lt $deadline -and -not $boot.HasExited){Start-Sleep -Milliseconds 200}
    if(-not (Test-Path $ready) -or $boot.HasExited){throw 'real startup readiness'}
    $res=Invoke-WebRequest 'http://127.0.0.1:17439/' -TimeoutSec 10
    if($res.StatusCode -ne 200 -or -not $res.Content.Contains('hoja-multigame-board-foundation') -or -not $res.Content.Contains('1.66.75')){throw 'release dashboard identity'}
    [IO.File]::WriteAllText($stop,'stop')
    if(-not $boot.WaitForExit(30000) -or $boot.ExitCode -ne 0){throw 'real startup close'}
    Write-Output 'SIGNED75_REAL_BOOTSTRAP_WORKER_PASS'
  }finally{if(-not $boot.HasExited){try{$boot.Kill()}catch{}}}
}
$env:LOCALAPPDATA=Join-Path $base 'native75-signed-ci-fresh'
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
Invoke-Setup (Join-Path $pkg 'Setup.exe') @('--ci-smoke','window')
$root=Join-Path $env:LOCALAPPDATA $relative
Test-Installed $root
Test-RealStartup $root
Write-Output 'SIGNED75_FRESH_INSTALL_PASS'
$env:LOCALAPPDATA=Join-Path $base 'native75-signed-ci-existing'
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
Invoke-Setup (Join-Path $old 'Setup.exe') @('--ci-smoke','window')
$root=Join-Path $env:LOCALAPPDATA $relative
$sentinel=Join-Path $root 'local\TeacherToolsLocal\migration-test-data.keep'
[IO.File]::WriteAllText($sentinel,'synthetic classroom data')
$probe=Join-Path $root 'update-profile-probe'
[IO.File]::WriteAllText($probe,'seed')
Invoke-Setup (Join-Path $root 'Setup.exe') @('--ci-installed','window')
[IO.File]::WriteAllText($probe,'verify')
[IO.File]::WriteAllText((Join-Path $root 'native-auto-update.txt'),'off')
Copy-Item 'stable/native-v1/latest.json' (Join-Path $root 'native-current-signed.json')
Invoke-Setup (Join-Path $pkg 'Setup.exe') @('--ci-smoke','window')
Test-Installed $root
if((Get-Content -Raw $sentinel) -cne 'synthetic classroom data' -or (Get-Content -Raw (Join-Path $root 'native-auto-update.txt')) -cne 'off'){throw 'migration data preservation'}
$backup=Join-Path (Split-Path $root) 'native-migration-74-backup'
if(-not (Test-Path $backup) -or (Get-Content -Raw (Join-Path $backup 'local\TeacherToolsLocal\release.json')|ConvertFrom-Json).version -cne '1.66.74'){throw '74 backup'}
Test-RealStartup $root
Write-Output 'SIGNED74_TO_75_ACTUAL_SETUP_MIGRATION_PASS'

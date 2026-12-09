param([Parameter(Mandatory=$true)][ValidateSet('chrome','msedge')][string]$Channel)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true'){throw 'Disposable CI only'}
$root=Join-Path $env:RUNNER_TEMP ('hoja-webview-lab-'+[guid]::NewGuid().ToString('N'))
$archive='stable/native-v1/HOJA-NativeOnly-1.66.67.zip'
if((Get-FileHash $archive).Hash.ToLowerInvariant() -cne '94bb841191960632797c89490c4c6298ec93abfdd6806264bd654358f902e2a4'){throw 'Unexpected installer'}
if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'Port occupied; refusing to reuse'}
$package=Join-Path $env:RUNNER_TEMP 'manager-package'
Expand-Archive -LiteralPath $archive -DestinationPath $package
$m=Get-Content "$package/manifest.json" -Raw|ConvertFrom-Json
foreach($f in $m.files){$p=Join-Path "$package/payload" $f.path;if((Get-FileHash -LiteralPath $p).Hash.ToLowerInvariant() -cne $f.sha256 -or (Get-Item -LiteralPath $p).Length -ne $f.bytes){throw 'Manifest mismatch'}}
New-Item -ItemType Directory -Path $root|Out-Null
Copy-Item "$package/payload/*" $root -Recurse
# Simulate completed initial school setup in the disposable test profile only.
$school=@{office="B10";code="0000000";name="FIELD TEST SCHOOL";kind="초등학교";address="";grade="";cls="";sheet=""}|ConvertTo-Json -Compress
[IO.File]::WriteAllText("$root/local/TeacherToolsLocal/school.json",$school,[Text.UTF8Encoding]::new($false))
Write-Host "TEST FIXTURE: initial school setup completed with synthetic school; no production data"
$env:HOJA_LAB_ROOT=$root
$env:LOCALAPPDATA=Join-Path $root 'local'
$env:HOJA_FIELD_ONLINE='1'
$env:HOJA_BROWSER_DEPS=Join-Path $env:RUNNER_TEMP 'browser-deps'
npm install --prefix "$env:HOJA_BROWSER_DEPS" --no-save --ignore-scripts playwright-core@1.51.1
if($LASTEXITCODE -ne 0){throw 'Browser dependency failed'}
foreach($flag in @('field-pilot.flag','field-online.flag','coin-write-fixture.flag','media-read-fixture.flag','media-write-fixture.flag','field-smoke.flag')){Set-Content -LiteralPath (Join-Path $root $flag) 'test'}
$server=$null;$board=$null
function Wait-Ready($proc,[string]$file,[int]$seconds){
 $end=(Get-Date).AddSeconds($seconds)
 while(!(Test-Path -LiteralPath $file)){
  if($proc.HasExited){throw "Process exited: $($proc.Id) $($proc.ExitCode)"}
  if((Get-Date) -gt $end){throw "Readiness timeout: $file"}
  Start-Sleep -Milliseconds 200
 }
}
try{
 $server=Start-Process -FilePath "$root/bin/HOJA-Native-Server.exe" -ArgumentList '--lab-coin-server' -WorkingDirectory $root -PassThru -RedirectStandardOutput "$root/server.stdout" -RedirectStandardError "$root/server.stderr"
 Wait-Ready $server "$root/native-read-server.ready" 30
 if([int](Get-Content "$root/native-read-server.ready" -Raw) -ne $server.Id -or (Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 17439 -State Listen).OwningProcess -ne $server.Id){throw 'Wrong server ownership'}
 $board=Start-Process -FilePath "$root/bin/HOJA-Native-Launch-Lab.exe" -ArgumentList '--lab-launch window' -WorkingDirectory $root -PassThru
 Wait-Ready $board "$root/native-launch.ready" 60
 $ready=(Get-Content "$root/native-launch.ready" -Raw).Trim().Split(' ')
 if([int]$ready[1] -ne $board.Id){throw 'Wrong WebView2 process'}
 Write-Host "PASS signed release package inventory, isolated actual WebView2 and server ($Channel)"
 node tools/browser-manager-16667/manager.cjs $Channel
 if($LASTEXITCODE -ne 0){throw "Manager browser test failed: $Channel"}
}finally{
 if($board -and !$board.HasExited){
  Set-Content -LiteralPath "$root/field-presentation-smoke.trigger" 'trace'
  for($i=0;$i -lt 40 -and !(Test-Path "$root/field-presentation-smoke.result");$i++){Start-Sleep -Milliseconds 150}
  Write-Host 'WEBVIEW2 PRESENTATION DIAGNOSTIC'
  Get-Content "$root/field-presentation-smoke.result" -Raw -ErrorAction SilentlyContinue
 }
 foreach($name in @('native-launch.stop','native-read-server.stop')){Set-Content -LiteralPath (Join-Path $root $name) 'stop'}
 foreach($p in @($board,$server)){if($p){if(!$p.WaitForExit(10000)){$p.Kill();$p.WaitForExit()};$p.Dispose()}}
 Get-Content "$root/native-launch.result","$root/server.stderr" -ErrorAction SilentlyContinue
}

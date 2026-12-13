# Hockey copy of multigame76/native-overlay-smoke.ps1.
param([Parameter(Mandatory=$true)][string]$Base,[Parameter(Mandatory=$true)][string]$Overlay,[string]$FixtureExe,[switch]$DefaultOff)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true'){throw 'CI isolation only'}
$root=Join-Path $env:RUNNER_TEMP ('hoja-webview-lab-'+[Guid]::NewGuid().ToString('N'))
$null=New-Item -ItemType Directory -Path $root
$server=$null;$board=$null;$fixture=$null
$priorLocal=$env:LOCALAPPDATA;$priorRoot=$env:HOJA_LAB_ROOT
function Wait-Ready($p,[string]$file,[int]$seconds){
 $deadline=[Diagnostics.Stopwatch]::StartNew()
 while(!(Test-Path -LiteralPath $file)){if($p.HasExited){throw ('process exited: '+$p.ExitCode)};if($deadline.Elapsed.TotalSeconds -gt $seconds){throw 'readiness timeout'};Start-Sleep -Milliseconds 200}
}
try{
 if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'port occupied; no process stopped'}
 Copy-Item -LiteralPath (Join-Path $Base 'bin'),(Join-Path $Base 'local') -Destination $root -Recurse
 $meta=Get-Content -LiteralPath (Join-Path $Overlay 'overlay-NOT-RELEASE.json') -Raw|ConvertFrom-Json
 foreach($f in $meta.files){
  $from=Join-Path $Overlay $f.path;$to=Join-Path $root $f.path
  if((Get-FileHash -LiteralPath $from -Algorithm SHA256).Hash.ToLowerInvariant() -cne $f.sha256){throw 'overlay hash mismatch'}
  if($f.baselineSha256 -and (Get-FileHash -LiteralPath $to -Algorithm SHA256).Hash.ToLowerInvariant() -cne $f.baselineSha256){throw 'baseline hash mismatch'}
  Copy-Item -LiteralPath $from -Destination $to -Force
 }
 foreach($name in @('field-pilot.flag','field-online.flag','coin-write-fixture.flag','media-read-fixture.flag','media-write-fixture.flag','hockey-candidate.flag','hockey-ci-smoke.flag')){Set-Content -LiteralPath (Join-Path $root $name) 'candidate-ci'}
 if($DefaultOff){Remove-Item -LiteralPath (Join-Path $root 'hockey-candidate.flag'),(Join-Path $root 'hockey-ci-smoke.flag');foreach($n in @('multigame-release-off.flag','hockey-release-off.flag')){Set-Content -LiteralPath (Join-Path $root $n) 'ci-only'}}
 $env:LOCALAPPDATA=Join-Path $root 'local';$env:HOJA_LAB_ROOT=$root
 $server=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Server.exe') -ArgumentList '--lab-coin-server' -WorkingDirectory $root -PassThru -NoNewWindow
 Wait-Ready $server (Join-Path $root 'native-read-server.ready') 30
 if((Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw).Trim() -ne "$($server.Id)"){throw 'server identity'}
 $owner=@(Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 17439 -State Listen)
 if($owner.Count -ne 1 -or $owner[0].OwningProcess -ne $server.Id){throw 'server ownership'}
 if($FixtureExe){
  $info=Join-Path $root 'multigame-ci-fixture.json'
  $fixture=Start-Process -FilePath $FixtureExe -ArgumentList @("`"$info`"") -PassThru -NoNewWindow
  Wait-Ready $fixture $info 10
  Set-Content -LiteralPath (Join-Path $root 'multigame-ci-paired.flag') 'candidate-ci'
 }
 foreach($mode in @('window','wallpaper')){
  Remove-Item -LiteralPath (Join-Path $root 'native-launch.ready'),(Join-Path $root 'native-launch.stop'),(Join-Path $root 'multigame-ci-smoke.result'),(Join-Path $root 'hockey-ci-smoke.result'),(Join-Path $root 'native-launch.result') -Force -ErrorAction SilentlyContinue
  $board=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList "--lab-launch $mode" -WorkingDirectory $root -PassThru
  Wait-Ready $board (Join-Path $root 'native-launch.ready') 60
  $proof=(Get-Content -LiteralPath (Join-Path $root 'hockey-ci-smoke.result') -Raw).Trim()
  $expected=if($DefaultOff){'PASS hockey default off, legacy dashboard intact'}else{'PASS actual 75 native server + dashboard + rebuilt launcher + unpaired hockey broker on separate channel'}
  if($proof -cne $expected){throw 'hockey bridge proof missing'}
  if($DefaultOff){$bubble=(Get-Content -LiteralPath (Join-Path $root 'multigame-ci-smoke.result') -Raw).Trim();if($bubble -cne 'PASS release default off, legacy dashboard intact'){throw 'bubble default-off proof missing'};Write-Host "$mode : $bubble"}
  Write-Host "$mode : $proof"
  Set-Content -LiteralPath (Join-Path $root 'native-launch.stop') 'stop'
  if(!$board.WaitForExit(20000) -or $board.ExitCode -ne 0){throw 'board shutdown'}
  $board.Dispose();$board=$null
 }
 Set-Content -LiteralPath (Join-Path $root 'native-read-server.stop') 'stop'
 if(!$server.WaitForExit(20000) -or $server.ExitCode -ne 0){throw 'server shutdown'}
 Write-Host 'PASS isolated hockey native launcher smoke; both display modes'
}finally{
 foreach($file in @('native-launch.result','native-multigame.log','native-hockey.log','multigame-ci-smoke.result','hockey-ci-smoke.result')){Get-Content -LiteralPath (Join-Path $root $file) -ErrorAction SilentlyContinue}
 foreach($p in @($board,$server,$fixture)){if($p){try{if(!$p.HasExited){$p.Kill();$p.WaitForExit(5000)|Out-Null}}finally{$p.Dispose()}}}
 $env:LOCALAPPDATA=$priorLocal;$env:HOJA_LAB_ROOT=$priorRoot
 Remove-Item -LiteralPath $root -Recurse -Force -ErrorAction SilentlyContinue
}

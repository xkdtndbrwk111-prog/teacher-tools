param([Parameter(Mandatory=$true)][string]$Root,[Parameter(Mandatory=$true)][string]$Mode,[Parameter(Mandatory=$true)][string]$Proof)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true'){throw 'CI only'}
if($Mode -notin @('base','updated','broken')){throw 'mode'}
$root=[IO.Path]::GetFullPath($Root)
if(!$root.StartsWith([IO.Path]::GetFullPath($env:RUNNER_TEMP)+'\',[StringComparison]::OrdinalIgnoreCase)){throw 'isolated CI root required'}
$oldLocal=$env:LOCALAPPDATA;$oldRoot=$env:HOJA_LAB_ROOT
$server=$null;$board=$null
function Wait-Ready($p,[string]$f,[int]$sec){
 $t=[Diagnostics.Stopwatch]::StartNew()
 while(!(Test-Path -LiteralPath $f)){if($p.HasExited){throw ('process exited '+$p.ExitCode)};if($t.Elapsed.TotalSeconds -gt $sec){throw 'readiness timeout'};Start-Sleep -Milliseconds 200}
}
function Stop-Owned($p,$flag){
 if($p){try{if(!$p.HasExited){[IO.File]::WriteAllText((Join-Path $root $flag),'stop');if(!$p.WaitForExit(20000)){$p.Kill();$p.WaitForExit(5000)|Out-Null;throw 'shutdown timeout'}}}finally{$p.Dispose()}}
}
try{
 if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'port occupied'}
 foreach($name in @('native-launch.ready','native-launch.stop','native-read-server.ready','native-read-server.stop')){Remove-Item -LiteralPath (Join-Path $root $name) -Force -ErrorAction SilentlyContinue}
 foreach($name in @('multigame-candidate.flag','multigame-ci-paired.flag','multigame-ci-smoke.flag','multigame-release-off.flag')){if(Test-Path (Join-Path $root $name)){throw 'unexpected multigame test flag'}}
 $env:LOCALAPPDATA=Join-Path $root 'local';$env:HOJA_LAB_ROOT=$root
 $server=Start-Process (Join-Path $root 'bin/HOJA-Native-Server.exe') -ArgumentList '--lab-coin-server' -WorkingDirectory $root -PassThru -NoNewWindow
 Wait-Ready $server (Join-Path $root 'native-read-server.ready') 30
 $owner=@(Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 17439 -State Listen)
 if($owner.Count -ne 1 -or $owner[0].OwningProcess -ne $server.Id){throw 'server owner'}
 [IO.File]::WriteAllText($Proof,'server-ready')
 $board=Start-Process (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList '--lab-launch window' -WorkingDirectory $root -PassThru
 Wait-Ready $board (Join-Path $root 'native-launch.ready') 45
 if($board.HasExited -or $server.HasExited){throw 'early exit'}
 if($Mode -eq 'updated'){
  $t=[Diagnostics.Stopwatch]::StartNew()
  while(!(Test-Path (Join-Path $root 'multigame-native-profile/native-owner.lock'))){if($t.Elapsed.TotalSeconds -gt 15 -or $board.HasExited){throw 'broker did not start'};Start-Sleep -Milliseconds 200}
  $exes=@(Get-ChildItem -LiteralPath (Join-Path $root 'multigame-native-broker') -Recurse -File -Filter 'hoja-board-native-candidate.exe')
  if($exes.Count -ne 1){throw 'embedded broker inventory'}
  $sha=[Security.Cryptography.SHA256]::Create()
  $stream=[IO.File]::OpenRead($exes[0].FullName)
  try{$hash=[BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-','').ToLowerInvariant()}finally{$stream.Dispose();$sha.Dispose()}
  if($hash -cne $exes[0].Directory.Name){throw 'embedded broker identity'}
 }
 [IO.File]::WriteAllText($Proof,'board-ready')
}finally{
 try{Stop-Owned $board 'native-launch.stop'}finally{try{Stop-Owned $server 'native-read-server.stop'}finally{$env:LOCALAPPDATA=$oldLocal;$env:HOJA_LAB_ROOT=$oldRoot}}
}

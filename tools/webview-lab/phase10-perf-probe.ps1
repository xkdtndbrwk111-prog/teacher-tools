param([Parameter(Mandatory=$true)][string]$Baseline,[Parameter(Mandatory=$true)][string]$Candidate,[Parameter(Mandatory=$true)][string]$Output)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true'){throw 'Disposable CI only'}
$oldLocal=$env:LOCALAPPDATA
$rows=New-Object 'System.Collections.Generic.List[object]'
function Snapshot([int]$Owner){
 $table=@(Get-CimInstance Win32_Process)
 $ids=New-Object 'System.Collections.Generic.HashSet[int]'
 [void]$ids.Add($Owner)
 do{$changed=$false;foreach($entry in $table){if($ids.Contains([int]$entry.ParentProcessId) -and $ids.Add([int]$entry.ProcessId)){$changed=$true}}}while($changed)
 $result=@{}
 foreach($id in $ids){
  $p=Get-Process -Id $id -ErrorAction SilentlyContinue
  if(!$p){continue}
  try{$key=('{0}:{1}' -f $p.Id,$p.StartTime.ToUniversalTime().Ticks);$result[$key]=[pscustomobject]@{cpu=$p.TotalProcessorTime.TotalSeconds;privateBytes=$p.PrivateMemorySize64;workingBytes=$p.WorkingSet64;name=$p.ProcessName}}
  catch [System.InvalidOperationException]{}finally{$p.Dispose()}
 }
 return ,$result
}
function Run-Probe([string]$Package,[string]$Label,[int]$Round){
 $env:LOCALAPPDATA=Join-Path $env:RUNNER_TEMP ('native-start-'+[guid]::NewGuid().ToString('N'))
 $root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
 $p=$null
 try{
  if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'Occupied port before probe'}
  $clock=[Diagnostics.Stopwatch]::StartNew()
  $p=Start-Process -FilePath (Join-Path $Package 'Setup.exe') -ArgumentList '--ci-smoke window' -PassThru
  if(!$p.WaitForExit(120000) -or $p.ExitCode -ne 0){throw 'Fresh isolated setup failed'}
  $freshMs=$clock.ElapsedMilliseconds;$p.Dispose();$p=$null
  $ready=Join-Path $root 'native-launch.ready'
  Remove-Item -LiteralPath $ready -Force -ErrorAction SilentlyContinue
  $env:HOJA_CI_BROWSER_CRASH='true'
  $clock.Restart()
  $p=Start-Process -FilePath (Join-Path $root 'Setup.exe') -ArgumentList '--ci-installed window' -PassThru
  $null=$p.Handle
  while(!(Test-Path -LiteralPath $ready)){
   if($p.HasExited -or $clock.ElapsedMilliseconds -gt 60000){throw 'Warm board readiness failed'}
   Start-Sleep -Milliseconds 100
  }
  $warmMs=$clock.ElapsedMilliseconds
  $tokens=(Get-Content -LiteralPath $ready -Raw).Trim().Split(' ')
  $boardPid=[int]$tokens[1]
  $serverPid=[int](Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw)
  $bounds=[Windows.Forms.Screen]::PrimaryScreen.Bounds
  Start-Sleep -Seconds 2
  $first=Snapshot $p.Id
  $watch=[Diagnostics.Stopwatch]::StartNew()
  Start-Sleep -Seconds 18
  $last=Snapshot $p.Id
  $elapsed=$watch.Elapsed.TotalSeconds
  $shared=@($first.Keys|Where-Object {$last.ContainsKey($_)})
  $cpu=0.0; $deltas=@();foreach($key in $shared){$delta=$last[$key].cpu-$first[$key].cpu;$cpu+=$delta;$deltas+=[pscustomobject]@{name=$last[$key].name;cpuSeconds=$delta;cpuOneCorePct=[Math]::Round(100*$delta/$elapsed,2);privateBytes=$last[$key].privateBytes;workingBytes=$last[$key].workingBytes}}
  $stable=$shared.Count -eq $first.Count -and $shared.Count -eq $last.Count
  $row=[pscustomobject]@{variant=$Label;round=$Round;freshInstallAndCloseMs=$freshMs;warmReadyMs=$warmMs;sampleSeconds=$elapsed;stableProcessSet=$stable;processCount=$last.Count;logicalProcessors=[Environment]::ProcessorCount;cpuOneCorePct=[Math]::Round(100*$cpu/$elapsed,2);privateBytes=($last.Values|Measure-Object privateBytes -Sum).Sum;workingBytes=($last.Values|Measure-Object workingBytes -Sum).Sum;width=$bounds.Width;height=$bounds.Height;processes=@($last.Values);processDeltas=$deltas;scope='isolated default board; 18-second idle sample; counterbalanced ABBA/BAAB; not classroom soak'}
  if($first.Count -lt 3 -or $last.Count -lt 3){throw 'Owned process tree missing'}
  $rows.Add($row)
  Write-Host ('PHASE10 PERF '+($row|ConvertTo-Json -Depth 6 -Compress))
  # Finish the already-supported browser crash/recovery fixture, not a new production lifecycle.
  $profile=Join-Path $root 'native-profile'
  $escaped='(?:'+[regex]::Escape($profile)+'|'+[regex]::Escape((Join-Path $profile 'EBWebView'))+')'
  $matches=@(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe' AND ParentProcessId=$boardPid"|Where-Object {$_.CommandLine -match ('(?i)--user-data-dir=(?:"'+$escaped+'"|'+$escaped+')(?=\s|$)') -and $_.CommandLine -notmatch '(?:^|\s)--type='})
  if($matches.Count -ne 1){throw 'Unique owned WebView2 main process not verified'}
  $victim=[Diagnostics.Process]::GetProcessById([int]$matches[0].ProcessId)
  try{
   $null=$victim.Handle
   $again=Get-CimInstance Win32_Process -Filter "ProcessId=$($victim.Id)"
   if($victim.HasExited -or !$again -or $again.ParentProcessId -ne $boardPid -or $again.CommandLine -cne $matches[0].CommandLine){throw 'Browser identity changed'}
   $victim.Kill();if(!$victim.WaitForExit(10000)){throw 'Browser crash fixture timeout'}
  }finally{$victim.Dispose()}
  if(!$p.WaitForExit(90000) -or $p.ExitCode -ne 0){throw 'Post-sample browser recovery failed'}
  $receipt=(Get-Content -LiteralPath (Join-Path $root 'native-browser-recovery-test.result') -Raw).Trim()
  if($receipt -notmatch ('^PASS restarted board '+$boardPid+' -> [0-9]+; same server '+$serverPid+'$')){throw 'Wrong recovery receipt'}
 }finally{
  Remove-Item Env:HOJA_CI_BROWSER_CRASH -ErrorAction SilentlyContinue
  if($p){if(!$p.HasExited){$p.Kill();$p.WaitForExit()};$p.Dispose()}
  $env:LOCALAPPDATA=$oldLocal
 }
 if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'Listener survived probe'}
}
try{
 Add-Type -AssemblyName System.Windows.Forms
 # Two counterbalanced ABBA/BAAB blocks; four trials per variant.
 $sequence=@('baseline','candidate','candidate','baseline','candidate','baseline','baseline','candidate')
 for($i=0;$i -lt $sequence.Count;$i++){
  $label=$sequence[$i];$pkg=if($label -eq 'baseline'){$Baseline}else{$Candidate}
  Run-Probe $pkg $label ($i+1)
 }
}finally{
 $env:LOCALAPPDATA=$oldLocal
 [IO.File]::WriteAllText($Output,(ConvertTo-Json -InputObject @($rows.ToArray()) -Depth 8),[Text.UTF8Encoding]::new($false))
}
if($rows.Count -ne 8){throw 'Incomplete counterbalanced sample'}
Write-Host 'PASS Phase10 eight counterbalanced process-tree trials; not a long-duration or GPU benchmark'

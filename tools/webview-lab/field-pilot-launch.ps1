param([ValidateSet('window','wallpaper')][string]$Mode='window',[switch]$LiveBook,[switch]$LiveDownload,[switch]$LiveProviders,[switch]$LiveAudio,[switch]$LiveSystem,[switch]$LocalManager,[switch]$Transfer,[string]$Display='', [switch]$Smoke)
$ErrorActionPreference='Stop'
if(![Environment]::Is64BitOperatingSystem){throw 'Windows x64 required'}
if($Smoke -and ($LiveBook -or $LiveDownload -or $LiveProviders -or $LiveAudio -or $LiveSystem -or $LocalManager -or $Transfer)){throw 'Offline smoke only'}
$package=$PSScriptRoot
$manifest=Get-Content -LiteralPath (Join-Path $package 'manifest.json') -Raw -Encoding UTF8|ConvertFrom-Json
if($manifest.schema -cne 'HOJA-FIELD-PILOT-1' -or $manifest.version -cne '1.66.43-field-a1'){throw 'Unexpected package manifest'}
$online=$manifest.profile -ceq 'online'
if($manifest.profile -and $manifest.profile -cnotin @('online','isolated')){throw 'Unexpected pilot profile'}
if($online -and $Smoke -and $env:GITHUB_ACTIONS -ne 'true'){throw 'Online smoke requires isolated CI'}
$boardPort=if($online){17439}else{17451}
$boardOrigin="http://127.0.0.1:$boardPort"
function Plain([string]$p){
 if((Get-Item -LiteralPath $p -ErrorAction Stop).Attributes -band [IO.FileAttributes]::ReparsePoint){throw "Linked path rejected: $p"}
}
function Verify-Payload([string]$base){
 $seen=@{}
 foreach($entry in @($manifest.files)){
  $rel=[string]$entry.path
  if($rel -cnotmatch '^(bin|local/TeacherToolsLocal)/[A-Za-z0-9_.-]+$' -or $rel.Contains('..') -or $entry.sha256 -cnotmatch '^[0-9a-f]{64}$' -or $seen.ContainsKey($rel)){throw 'Invalid package entry'}
  $seen[$rel]=$true
  $p=Join-Path $base $rel
  Plain (Split-Path $p -Parent);Plain $p
  if((Get-Item -LiteralPath $p).Length -ne $entry.bytes -or (Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash.ToLowerInvariant() -cne $entry.sha256){throw "Package file mismatch: $rel"}
 }
 $requiredFiles=@('bin/HOJA-Native-Launch-Lab.exe','bin/HOJA-Native-Server.exe','local/TeacherToolsLocal/dashboard.html','local/TeacherToolsLocal/asset-book-reader-host.zip')
 if($online){$requiredFiles+=@('bin/HOJA-Migration.exe','bin/HOJA-Legacy-Export.exe','bin/migration-transfer.js')}else{$requiredFiles+='local/TeacherToolsLocal/server.ps1'}
 $staticFiles=@('bin/HOJA-Field-Static.exe','bin/field-manager.zip','bin/field-game.zip')
 if($online){foreach($p in $staticFiles){if($seen.ContainsKey($p) -or (Test-Path -LiteralPath (Join-Path $base $p))){throw 'Online package includes static service'}}}else{$requiredFiles+=$staticFiles}
 foreach($required in $requiredFiles){if(!$seen.ContainsKey($required)){throw 'Package incomplete'}}
}
$payload=Join-Path $package 'payload';Plain $payload;Plain (Join-Path $payload 'local');Verify-Payload $payload
$realLocal=$env:LOCALAPPDATA;$oldLab=$env:HOJA_LAB_ROOT
$parent=Join-Path $realLocal 'TeacherToolsWebView2Pilot'
[void][IO.Directory]::CreateDirectory($parent);Plain $parent
if($manifest.source -cnotmatch '^[a-f0-9]{40}$'){throw 'Invalid build source'}
if($online){$parent=Join-Path $realLocal 'TeacherToolsWebView2OnlinePilot';[void][IO.Directory]::CreateDirectory($parent);Plain $parent}
$root=Join-Path $parent ('hoja-webview-lab-'+$manifest.source.Substring(0,32))
$lock=[IO.File]::Open((Join-Path $parent 'pilot.lock'),[IO.FileMode]::OpenOrCreate,[IO.FileAccess]::ReadWrite,[IO.FileShare]::None)
$server=$null;$board=$null;$static=@{}
try{
 $ports=if($online){@(17439)}else{@(17451,4188,4189)}
 foreach($port in $ports){
  if(Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue){throw "Pilot port $port already in use. No process was stopped."}
 }
 if(!(Test-Path -LiteralPath $root)){
  $stage=Join-Path $parent ('stage-'+[guid]::NewGuid().ToString('N'))
  [void][IO.Directory]::CreateDirectory($stage)
  foreach($entry in $manifest.files){
   $dest=Join-Path $stage $entry.path
   [void][IO.Directory]::CreateDirectory((Split-Path $dest -Parent))
   Copy-Item -LiteralPath (Join-Path $payload $entry.path) -Destination $dest
  }
  Verify-Payload $stage
  [IO.File]::WriteAllText((Join-Path $stage 'field-pilot.flag'),'1.66.43-field-a1')
  [IO.Directory]::Move($stage,$root)
 }
 Plain $root;Plain (Join-Path $root 'local');Plain (Join-Path $root 'field-pilot.flag')
 if((Get-Content -LiteralPath (Join-Path $root 'field-pilot.flag') -Raw) -cne '1.66.43-field-a1'){throw 'Pilot identity mismatch'}
 Verify-Payload $root
 $env:HOJA_LAB_ROOT=$root;$env:LOCALAPPDATA=Join-Path $root 'local'
 foreach($name in @('native-launch.ready','native-launch.stop','native-launch.result','native-browser-shutdown.result','native-read-server.ready','native-read-server.stop','field-book-live.flag','media-download-live.flag','field-provider-live.flag','field-audio-live.flag','field-system-live.flag','system-open-live.flag','field-transfer-live.flag','photo-picker-live.flag','neis-live.flag','field-manager-live.flag','manager.static.ready','manager.static.stop','game.static.ready','game.static.stop','field-smoke.flag','field-game-smoke.result','field-background-timer.result','field-8a-api.result','field-coin-smoke.trigger','field-coin-smoke.result','field-manager-roster.pass','field-presentation-smoke.trigger','field-presentation-smoke.result')){Remove-Item -LiteralPath (Join-Path $root $name) -Force -ErrorAction SilentlyContinue}
 if($online){Set-Content -LiteralPath (Join-Path $root 'field-online.flag') 'explicit-online-pilot' -Encoding ASCII}
 foreach($name in @('coin-write-fixture.flag','media-read-fixture.flag','media-write-fixture.flag')){Set-Content -LiteralPath (Join-Path $root $name) 'isolated-field-data' -Encoding ASCII}
 if($LiveBook){Set-Content -LiteralPath (Join-Path $root 'field-book-live.flag') 'explicit' -Encoding ASCII}
 if($LiveDownload){Set-Content -LiteralPath (Join-Path $root 'media-download-live.flag') 'explicit' -Encoding ASCII}
 if($LiveProviders){foreach($name in @('field-provider-live.flag','neis-live.flag')){Set-Content -LiteralPath (Join-Path $root $name) 'explicit' -Encoding ASCII}}
 if($LiveAudio){Set-Content -LiteralPath (Join-Path $root 'field-audio-live.flag') 'explicit' -Encoding ASCII}
 if($LiveSystem){foreach($name in @('field-system-live.flag','system-open-live.flag','photo-picker-live.flag')){Set-Content -LiteralPath (Join-Path $root $name) 'explicit' -Encoding ASCII}}
 if($Transfer){Set-Content -LiteralPath (Join-Path $root 'field-transfer-live.flag') 'explicit' -Encoding ASCII}
 if($LocalManager){Set-Content -LiteralPath (Join-Path $root 'field-manager-live.flag') 'explicit' -Encoding ASCII}
 if($Smoke){Set-Content -LiteralPath (Join-Path $root 'field-smoke.flag') 'offline-smoke-only' -Encoding ASCII}
 if(!$online){
 foreach($kind in @('manager','game')){
  $port=if($kind -eq 'manager'){4188}else{4189}
  $proc=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Field-Static.exe') -ArgumentList "$kind $PID" -PassThru -WindowStyle Hidden
  $null=$proc.Handle;$static[$kind]=$proc
  $readyStatic=Join-Path $root "$kind.static.ready"
  for($i=0;$i -lt 100 -and !(Test-Path -LiteralPath $readyStatic);$i++){if($proc.HasExited){throw "$kind static server exited"};Start-Sleep -Milliseconds 200}
  if(!(Test-Path -LiteralPath $readyStatic) -or [int](Get-Content -LiteralPath $readyStatic -Raw) -ne $proc.Id){throw "$kind static readiness mismatch"}
  $listener=Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort $port -State Listen
  if($listener.OwningProcess -ne $proc.Id){throw "$kind listener ownership mismatch"}
 }
 }
 if($Display){
  Add-Type -AssemblyName System.Windows.Forms
  if($Display -cnotin @([Windows.Forms.Screen]::AllScreens|ForEach-Object {$_.DeviceName})){throw 'Unknown display device'}
  [IO.File]::WriteAllText((Join-Path $env:LOCALAPPDATA 'TeacherToolsLocal/display.txt'),$Display)
 }
 Add-Type -AssemblyName System.Windows.Forms
 $screens=@([Windows.Forms.Screen]::AllScreens|ForEach-Object {@{device=$_.DeviceName;primary=$_.Primary;x=$_.Bounds.X;y=$_.Bounds.Y;width=$_.Bounds.Width;height=$_.Bounds.Height}})
 @{schema='HOJA-FIELD-DEVICE-1';mode=$Mode;screens=$screens;providerOptIn=[bool]$LiveProviders;audioOptIn=[bool]$LiveAudio}|ConvertTo-Json -Depth 4|Set-Content -LiteralPath (Join-Path $root 'field-device-report.json') -Encoding UTF8
 $server=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Server.exe') -ArgumentList '--lab-coin-server' -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $root 'server-out.log') -RedirectStandardError (Join-Path $root 'server-err.log')
 $null=$server.Handle
 $ready=Join-Path $root 'native-read-server.ready'
 for($i=0;$i -lt 120 -and !(Test-Path -LiteralPath $ready);$i++){if($server.HasExited){throw 'Pilot server failed to start'};Start-Sleep -Milliseconds 250}
 if(!(Test-Path -LiteralPath $ready) -or [int](Get-Content -LiteralPath $ready -Raw) -ne $server.Id){throw 'Pilot server readiness mismatch'}
 $listener=Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort $boardPort -State Listen
 if($listener.OwningProcess -ne $server.Id){throw 'Pilot listener ownership mismatch'}
 # An integrated classroom smoke represents a configured board, not first-run setup.
 # Seed via the real school API, only in the disposable CI profile. Never close
 # the mandatory onboarding dialog programmatically or alter a real school's data.
 if($Smoke -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MANAGER_SMOKE){
  $headers=@{'Sec-Fetch-Site'='same-origin';'Origin'=$boardOrigin}
  $url=($boardOrigin+'/api/school')
  $configured=Invoke-RestMethod -Uri $url -Headers $headers -TimeoutSec 3
  $fixture=@{office='B10';code='1234567';name='FIELD TEST SCHOOL';kind='초등학교';address='';grade='';cls='';sheet=''}
  if(!$configured.school){
   $body=[Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes(($fixture|ConvertTo-Json -Compress)))
   $saved=Invoke-RestMethod -Method Post -Uri $url -Headers $headers -ContentType 'text/plain' -Body $body -TimeoutSec 3
   if(!$saved.ok){throw 'Synthetic school setup failed'}
  }
  $configured=Invoke-RestMethod -Uri $url -Headers $headers -TimeoutSec 3
  foreach($key in $fixture.Keys){if([string]$configured.school.$key -cne [string]$fixture[$key]){throw "Non-fixture school configuration: $key"}}
  Write-Host 'PASS isolated synthetic school setup via real API; first-run modal protection unchanged'
 }
 $board=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList "--lab-launch $Mode" -PassThru
 $null=$board.Handle
 $boardReady=Join-Path $root 'native-launch.ready'
 for($i=0;$i -lt 240 -and !(Test-Path -LiteralPath $boardReady);$i++){if($board.HasExited -or $server.HasExited){throw ('Pilot launch failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-launch.result') -ErrorAction SilentlyContinue))};Start-Sleep -Milliseconds 250}
 if(!(Test-Path -LiteralPath $boardReady)){throw 'Pilot dashboard readiness timeout'}
 if($Smoke){
  foreach($name in @('field-book-live.flag','media-download-live.flag','field-provider-live.flag','field-audio-live.flag','field-system-live.flag','system-open-live.flag','field-transfer-live.flag','neis-live.flag','book-state-fixture.flag','media-download-fixture.flag','audio-fixture.flag')){
   if(Test-Path -LiteralPath (Join-Path $root $name)){throw ('Unexpected field activation: '+$name)}
  }
  if(!$online -and $Mode -eq 'window' -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MANAGER_SMOKE){
   # Actual Windows sharing violation: lock only the isolated board mode file.
   $modePath=Join-Path $root 'local/TeacherToolsLocal/board-mode.json'
   $heartbeatLog=Join-Path $root 'native-heartbeat.log'
   Remove-Item -LiteralPath $heartbeatLog -Force -ErrorAction SilentlyContinue
   $locked=[IO.File]::Open($modePath,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::None)
   try{
    for($i=0;$i -lt 30;$i++){
     if($board.HasExited -or $server.HasExited){throw 'Board/server exited during heartbeat lock'}
     if((Test-Path -LiteralPath $heartbeatLog) -and (Get-Content -LiteralPath $heartbeatLog -Raw) -match 'RETRY mode publish'){break}
     Start-Sleep -Milliseconds 200
    }
    if(!(Test-Path -LiteralPath $heartbeatLog) -or (Get-Content -LiteralPath $heartbeatLog -Raw) -notmatch 'RETRY mode publish'){throw 'Heartbeat sharing violation not observed'}
   }finally{$locked.Dispose()}
   for($i=0;$i -lt 30;$i++){
    if($board.HasExited -or $server.HasExited){throw 'Board/server exited after heartbeat unlock'}
    if((Get-Content -LiteralPath $heartbeatLog -Raw) -match 'RECOVERED mode publish'){break}
    Start-Sleep -Milliseconds 200
   }
   if((Get-Content -LiteralPath $heartbeatLog -Raw) -notmatch 'RECOVERED mode publish'){throw 'Heartbeat recovery not observed'}
   $modeRecord=Get-Content -LiteralPath $modePath -Raw|ConvertFrom-Json
   if($modeRecord.pid -ne $board.Id -or $modeRecord.mode -cne 'window'){throw 'Heartbeat ownership changed'}
   Write-Host 'PASS Phase 8B actual locked mode file, board/server survive and heartbeat recovers'
  }
  if(!$online -and $Mode -eq 'wallpaper' -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MANAGER_SMOKE){
   # Isolated display preference: unavailable device, then a real sharing violation.
   # This is not a physical multi-monitor hot-plug test.
   $displayPath=Join-Path $root 'local/TeacherToolsLocal/display.txt'
   $displayLog=Join-Path $root 'native-display.log'
   $hadDisplay=Test-Path -LiteralPath $displayPath
   $oldDisplay=if($hadDisplay){[IO.File]::ReadAllBytes($displayPath)}else{$null}
   $missing='HOJA-CI-MISSING-DISPLAY'
   try{
    Remove-Item -LiteralPath $displayLog -Force -ErrorAction SilentlyContinue
    [IO.File]::WriteAllText($displayPath,$missing)
    Start-Sleep -Milliseconds 1500
    if($board.HasExited -or $server.HasExited){throw 'Board/server exited with unavailable display'}
    $locked=[IO.File]::Open($displayPath,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::None)
    try{
     for($i=0;$i -lt 30;$i++){
      if($board.HasExited -or $server.HasExited){throw 'Board/server exited during display file lock'}
      if((Test-Path -LiteralPath $displayLog) -and (Get-Content -LiteralPath $displayLog -Raw) -match 'RETRY display refresh'){break}
      Start-Sleep -Milliseconds 200
     }
     if(!(Test-Path -LiteralPath $displayLog) -or (Get-Content -LiteralPath $displayLog -Raw) -notmatch 'RETRY display refresh'){throw 'Display sharing violation not observed'}
    }finally{$locked.Dispose()}
    for($i=0;$i -lt 30;$i++){
     if($board.HasExited -or $server.HasExited){throw 'Board/server exited after display unlock'}
     if((Get-Content -LiteralPath $displayLog -Raw) -match 'RECOVERED display refresh'){break}
     Start-Sleep -Milliseconds 200
    }
    if((Get-Content -LiteralPath $displayLog -Raw) -notmatch 'RECOVERED display refresh'){throw 'Display recovery not observed'}
    if([IO.File]::ReadAllText($displayPath) -cne $missing){throw 'Display preference overwritten'}
    Write-Host 'PASS Phase 8B unavailable display preference retained, locked display file recovery'
   }finally{
    if($hadDisplay){[IO.File]::WriteAllBytes($displayPath,$oldDisplay)}else{Remove-Item -LiteralPath $displayPath -Force -ErrorAction SilentlyContinue}
   }
  }
  $headers=@{'Sec-Fetch-Site'='same-origin';'Origin'=$boardOrigin}
  $health=Invoke-RestMethod -Uri ($boardOrigin+'/health') -TimeoutSec 3
  if($health.service -cne 'teacher-tools-local'){throw 'Field service identity'}
  $media=Invoke-RestMethod -Uri ($boardOrigin+'/api/youtube/status') -Headers $headers -TimeoutSec 3
  if(!$media.ok -or $media.job.state -ne 'idle' -or $media.token -cnotmatch '^[a-f0-9]{32}$'){throw 'Field default media state'}
  try{
   Invoke-RestMethod -Method Post -Uri ($boardOrigin+'/api/open-manager') -Headers $headers -ContentType 'text/plain' -TimeoutSec 3|Out-Null
   throw 'Published manager unexpectedly accepted'
  }catch{if(!$_.Exception.Response -or [int]$_.Exception.Response.StatusCode -ne 409){throw}}
  if((Get-Content -LiteralPath (Join-Path $root 'field-game-smoke.result') -Raw) -notmatch $(if($online){'^PASS real online mini-game'}else{'^PASS real packaged mini-game'})){throw 'Field game handshake not verified'}
  Write-Host (Get-Content -LiteralPath (Join-Path $root 'field-game-smoke.result') -Raw)
  # Phase 8A: require a fresh result from the real WebView2 request path.
  $api8A=Join-Path $root 'field-8a-api.result'
  if(!(Test-Path -LiteralPath $api8A -PathType Leaf)){throw 'Phase 8A actual WebView2 API evidence missing'}
  $api8AText=(Get-Content -LiteralPath $api8A -Raw -Encoding UTF8).Trim()
  if($api8AText -cne 'PASS actual WebView fonts, server URL rejection, wrong method rejection'){throw 'Phase 8A actual WebView2 API evidence invalid'}
  Write-Host ('Phase 8A: '+$api8AText)
  if(!$online){
  $managerPage=Invoke-WebRequest -UseBasicParsing 'http://127.0.0.1:4188/seating/' -TimeoutSec 3
  $link=Invoke-WebRequest -UseBasicParsing 'http://127.0.0.1:4188/classroom/host/dashboard-link.js' -TimeoutSec 3
  $game=Invoke-WebRequest -UseBasicParsing 'http://127.0.0.1:4189/hoja-minigames/?mode=board&embed=dashboard&coin=4&fresh=1-1' -TimeoutSec 20
  # Read raw response bytes rather than PowerShell's inferred Content encoding.
  function Response-Text($response){
   $response.RawContentStream.Position=0
   $r=[IO.StreamReader]::new($response.RawContentStream,[Text.UTF8Encoding]::new($false,$true),$true,4096,$true)
   try{return $r.ReadToEnd()}finally{$r.Dispose()}
  }
  $managerText=Response-Text $managerPage;$linkText=Response-Text $link;$gameText=Response-Text $game
  if(!$managerText.Contains('id="teacherScreen"')){throw 'Packaged manager HTML identity mismatch'}
  if(!$linkText.Contains('http://127.0.0.1:17451') -or $linkText.Contains('http://127.0.0.1:17439')){throw 'Packaged manager sender origin mismatch'}
  if(!$gameText.Contains("DASHBOARD_ORIGIN='http://127.0.0.1:17451'") -or $gameText.Contains('http://127.0.0.1:17439')){throw 'Packaged game origin mismatch'}
  if($managerPage.Headers['Content-Security-Policy'] -notmatch 'connect-src.*127\.0\.0\.1:17451' -or $game.Headers['Content-Security-Policy'] -notmatch 'frame-ancestors http://127\.0\.0\.1:17451'){throw 'Static origin isolation policy missing'}
  Write-Host 'PASS packaged local manager/game origins and production manager isolation'
  }
  if($env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MANAGER_SMOKE){
   $oldOnline=$env:HOJA_FIELD_ONLINE
   try{if($online){$env:HOJA_FIELD_ONLINE='1'}else{$env:HOJA_FIELD_ONLINE=$null}; & node $env:HOJA_FIELD_MANAGER_SMOKE}finally{$env:HOJA_FIELD_ONLINE=$oldOnline}
   $managerFailed=$LASTEXITCODE -ne 0
   if($managerFailed){
    $probe=Join-Path $root 'field-presentation-smoke.trigger';$trace=Join-Path $root 'field-presentation-smoke.result'
    Set-Content -LiteralPath $probe 'offline-only' -Encoding ASCII
    for($i=0;$i -lt 50 -and !(Test-Path -LiteralPath $trace) -and !$board.HasExited;$i++){Start-Sleep -Milliseconds 200}
    if(Test-Path -LiteralPath $trace){Write-Host ('PRESENTATION TRACE: '+(Get-Content -LiteralPath $trace -Raw -Encoding UTF8))}
    else{Write-Host 'PRESENTATION TRACE unavailable'}
   }
   if($Mode -eq 'window' -and (Test-Path -LiteralPath (Join-Path $root 'field-manager-roster.pass'))){
    $coinTrigger=Join-Path $root 'field-coin-smoke.trigger';$coinResult=Join-Path $root 'field-coin-smoke.result'
    Remove-Item -LiteralPath $coinResult -Force -ErrorAction SilentlyContinue
    Set-Content -LiteralPath $coinTrigger 'offline-only' -Encoding ASCII
    for($i=0;$i -lt 400 -and !(Test-Path -LiteralPath $coinResult);$i++){if($board.HasExited){throw 'Field coin board exited'};Start-Sleep -Milliseconds 200}
    if(!(Test-Path -LiteralPath $coinResult)){throw 'Field coin test timeout'}
    $coinText=Get-Content -LiteralPath $coinResult -Raw -Encoding UTF8
    Write-Host $coinText
    if(!$coinText.StartsWith('PASS ')){throw 'Field coin regression failed'}
   $timerReceipt=Join-Path $root 'field-background-timer.result'
   if(!(Test-Path -LiteralPath $timerReceipt -PathType Leaf) -or (Get-Content -LiteralPath $timerReceipt -Raw).Trim() -cne 'PASS minimized WebView2 alarm timer within five seconds'){throw 'Minimized timer verification missing'}
   Write-Host (Get-Content -LiteralPath $timerReceipt -Raw)
   }
   if($managerFailed){throw 'Packaged manager browser smoke failed'}
  }
  if(!$online -and $Mode -eq 'window' -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MANAGER_SMOKE){
   $trigger=Join-Path $root 'field-renderer-crash.trigger'
   $verify=Join-Path $root 'field-renderer-crash.verify'
   $result=Join-Path $root 'field-renderer-crash.result'
   $log=Join-Path $root 'native-renderer.log'
   Remove-Item -LiteralPath $trigger,$verify,$result,$log -Force -ErrorAction SilentlyContinue
   $beforeBoard=$board.Id;$beforeServer=$server.Id
   try{
    Set-Content -LiteralPath $verify 'verify' -Encoding ASCII
    Set-Content -LiteralPath $trigger 'crash' -Encoding ASCII
    for($i=0;$i -lt 200 -and !(Test-Path -LiteralPath $result);$i++){
     if($board.HasExited -or $server.HasExited){break}
     Start-Sleep -Milliseconds 200
    }
    if(Test-Path -LiteralPath $log){Write-Host (Get-Content -LiteralPath $log -Raw -Encoding UTF8)}
    if($board.HasExited -or $server.HasExited -or $board.Id -ne $beforeBoard -or $server.Id -ne $beforeServer){throw 'Renderer recovery lost board or server'}
    if(!(Test-Path -LiteralPath $result) -or (Get-Content -LiteralPath $result -Raw).Trim() -cne 'PASS real renderer crash, dashboard reload and memo readback'){throw 'Actual renderer recovery not verified'}
    if((Get-Content -LiteralPath $log -Raw) -notmatch 'RenderProcessExited'){throw 'Actual renderer exit event missing'}
    Write-Host 'PASS Phase 8B actual renderer crash, same board/server, dashboard and memo restored'
   }finally{Remove-Item -LiteralPath $trigger,$verify -Force -ErrorAction SilentlyContinue}
  }
  if(!$online -and $Mode -eq 'window' -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MANAGER_SMOKE){
   # Phase 8E: bounded installed-board soak after renderer recovery, using
   # actual UI-thread ownership heartbeat and HTTP server, not a mock.
   # This 180s test is not a multi-hour classroom endurance certificate.
   $modePath=Join-Path $root 'local/TeacherToolsLocal/board-mode.json'
   $previousWrite=(Get-Item -LiteralPath $modePath).LastWriteTimeUtc
   $board.Refresh();$server.Refresh()
   $boardStartCpu=$board.TotalProcessorTime.TotalSeconds;$serverStartCpu=$server.TotalProcessorTime.TotalSeconds
   $boardStartBytes=$board.PrivateMemorySize64;$serverStartBytes=$server.PrivateMemorySize64
   # Snapshot only WebView2 processes descended from this board. A renderer
   # can legitimately exit between enumeration and measurement, so never
   # attribute unrelated browser instances or a reused PID to this board.
   function Get-OwnedWebViewSample([int]$owner){
    $all=@(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" -ErrorAction Stop)
    $owned=@{};$front=@($owner)
    while($front.Count -gt 0){
     $next=@()
     foreach($child in $all){
      $childId=[int]$child.ProcessId
      if(!$owned.ContainsKey($childId) -and $front -contains [int]$child.ParentProcessId){
       $owned[$childId]=$child;$next+=$childId
      }
     }
     $front=$next
    }
    [long]$bytes=0;$count=0
    foreach($id in $owned.Keys){
     $proc=Get-Process -Id $id -ErrorAction SilentlyContinue
     if(!$proc){continue}
     try{
      $proc.Refresh()
      if($proc.HasExited -or $proc.ProcessName -ne 'msedgewebview2'){continue}
      $delta=[Math]::Abs(($proc.StartTime.ToUniversalTime()-([datetime]$owned[$id].CreationDate).ToUniversalTime()).TotalSeconds)
      if($delta -gt 2){continue}
      $bytes+=$proc.PrivateMemorySize64;$count++
     }catch [System.InvalidOperationException]{}catch [System.ComponentModel.Win32Exception]{}finally{$proc.Dispose()}
    }
    return @{bytes=$bytes;count=$count}
   }
   $webStart=Get-OwnedWebViewSample $board.Id
   if($webStart.count -lt 1){throw 'Phase 8E owned WebView2 processes missing'}
   $webPeak=$webStart.bytes;$webLast=$webStart
   for($sample=1;$sample -le 36;$sample++){
    Start-Sleep -Seconds 5
    if($board.HasExited -or $server.HasExited){throw 'Phase 8E soak process exited'}
    foreach($proc in $static.Values){if($proc.HasExited){throw 'Phase 8E soak static server exited'}}
    $health=Invoke-RestMethod -Uri ($boardOrigin+'/health') -Headers $headers -TimeoutSec 3
    if($health.service -cne 'teacher-tools-local'){throw 'Phase 8E soak health identity'}
    $record=$null
    for($attempt=0;$attempt -lt 10;$attempt++){
     try{$record=Get-Content -LiteralPath $modePath -Raw -ErrorAction Stop|ConvertFrom-Json -ErrorAction Stop;break}catch{Start-Sleep -Milliseconds 100}
    }
    if(!$record -or $record.pid -ne $board.Id -or $record.mode -cne 'window'){throw 'Phase 8E soak heartbeat ownership'}
    $write=(Get-Item -LiteralPath $modePath).LastWriteTimeUtc
    if($write -le $previousWrite -or ([DateTime]::UtcNow-$write).TotalSeconds -gt 8){throw 'Phase 8E soak heartbeat stalled'}
    $previousWrite=$write
    if($sample%6 -eq 0){
     $webLast=Get-OwnedWebViewSample $board.Id
     if($webLast.count -lt 1){throw 'Phase 8E owned WebView2 sample empty'}
     $webPeak=[Math]::Max($webPeak,$webLast.bytes)
     Write-Host ("Phase 8E sample {0}s ownedWebViewCount={1} privateBytes={2}" -f ($sample*5),$webLast.count,$webLast.bytes)
    }
   }
   $board.Refresh();$server.Refresh()
   Write-Host ("PASS Phase 8E 180s installed board soak; boardCpuSec={0:F2}; serverCpuSec={1:F2}; boardPrivateDelta={2}; serverPrivateDelta={3}; ownedWebViewStart={4}; ownedWebViewEnd={5}; ownedWebViewPeak={6}" -f ($board.TotalProcessorTime.TotalSeconds-$boardStartCpu),($server.TotalProcessorTime.TotalSeconds-$serverStartCpu),($board.PrivateMemorySize64-$boardStartBytes),($server.PrivateMemorySize64-$serverStartBytes),$webStart.bytes,$webLast.bytes,$webPeak)
  }
  Set-Content -LiteralPath (Join-Path $root 'native-launch.stop') 'stop' -Encoding ASCII
 }
 while(!$board.WaitForExit(500)){if($server.HasExited){throw 'Pilot server exited'};foreach($proc in $static.Values){if($proc.HasExited){throw 'Static pilot server exited'}}}
 if($board.ExitCode -ne 0){throw "Pilot launcher exit: $($board.ExitCode)"}
 if($Smoke){
  $shutdownResult=Join-Path $root 'native-browser-shutdown.result'
  if(!(Test-Path -LiteralPath $shutdownResult -PathType Leaf)){throw 'Phase 8B browser shutdown evidence missing'}
  $shutdownText=(Get-Content -LiteralPath $shutdownResult -Raw -Encoding UTF8).Trim()
  if($shutdownText -cne 'PASS owned WebView2 browser exited'){throw ('Phase 8B browser shutdown: '+$shutdownText)}
  Write-Host ('Phase 8B: '+$shutdownText)
 }
 if($Smoke -and !$online -and $Mode -eq 'window' -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MANAGER_SMOKE){
  # Same isolated WebView2 profile, actual dashboard memo, 20 writes followed by
  # immediate normal exit and independent process restart. The 21st launch
  # verifies the final write without changing it.
  $probe=Join-Path $root 'field-shutdown-cycle.fixture'
  $cycleResult=Join-Path $root 'field-shutdown-cycle.result'
  $shutdownResult=Join-Path $root 'native-browser-shutdown.result'
  $board.Dispose();$board=$null
  Remove-Item -LiteralPath (Join-Path $root 'field-smoke.flag') -Force
  try{
   foreach($cycle in 1..21){
    foreach($name in @('native-launch.ready','native-launch.stop','native-launch.result','native-browser-shutdown.result','field-shutdown-cycle.result')){
     Remove-Item -LiteralPath (Join-Path $root $name) -Force -ErrorAction SilentlyContinue
    }
    Set-Content -LiteralPath $probe $cycle -Encoding ASCII
    $board=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList '--lab-launch window' -PassThru
    $null=$board.Handle
    if(!$board.WaitForExit(45000)){throw "Shutdown cycle $cycle timeout"}
    if($board.ExitCode -ne 0){throw "Shutdown cycle $cycle exit $($board.ExitCode): $(Get-Content -LiteralPath (Join-Path $root 'native-launch.result') -ErrorAction SilentlyContinue)"}
    if(!(Test-Path -LiteralPath $cycleResult -PathType Leaf) -or (Get-Content -LiteralPath $cycleResult -Raw -Encoding UTF8).Trim() -cne "PASS memo cycle $cycle"){throw "Shutdown cycle $cycle memo persistence evidence missing"}
    if(!(Test-Path -LiteralPath $shutdownResult -PathType Leaf) -or (Get-Content -LiteralPath $shutdownResult -Raw -Encoding UTF8).Trim() -cne 'PASS owned WebView2 browser exited'){throw "Shutdown cycle $cycle browser exit unconfirmed"}
    if($server.HasExited){throw 'Server exited during shutdown cycle'}
    Write-Host "Phase 8B shutdown cycle $cycle PASS"
    $board.Dispose();$board=$null
   }
   Write-Host 'PASS Phase 8B 20 immediate memo write/exit/relaunch cycles and final readback'
  }finally{Remove-Item -LiteralPath $probe -Force -ErrorAction SilentlyContinue}
 }
 if($Smoke -and $online -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_FIELD_MIGRATION_TEST_HOST){
  $migrationHost=$env:HOJA_FIELD_MIGRATION_TEST_HOST
  Plain $migrationHost
  # The reference migration host remains independent, while the real native
  # export and generic importer come from the verified installed inventory.
  $env:HOJA_CI_NATIVE_EXPORT=Join-Path $root 'bin/HOJA-Legacy-Export.exe'
  Plain $env:HOJA_CI_NATIVE_EXPORT
  $board.Dispose();$board=$null
  Remove-Item -LiteralPath (Join-Path $root 'field-smoke.flag') -Force
  foreach($source in @('chrome','edge')){
   & node (Join-Path $env:GITHUB_WORKSPACE 'tools/webview-lab/migration-source.cjs') $root $source
   if($LASTEXITCODE -ne 0){throw "Browser migration export failed: $source"}
   $snapshot=Join-Path $root "migration-$source.json"
   $snapshotHash=(Get-FileHash -LiteralPath $snapshot).Hash
   $marker=Join-Path $root "migration-$source.done"
   # First prove generic import-only against the same exact export, without
   # opening a dashboard or writing the test-specific memo.
   foreach($name in @('native-launch.ready','native-launch.stop','native-launch.result','native-browser-shutdown.result',"migration-$source.result")){Remove-Item -LiteralPath (Join-Path $root $name) -Force -ErrorAction SilentlyContinue}
   $setupHost=$env:HOJA_CI_NATIVE_SETUP
   Plain $setupHost
   $controllerReceipt=Join-Path $root "ci-installer-import-$source.result"
   if(Test-Path -LiteralPath $controllerReceipt){throw 'Stale installer import receipt'}
   # Preserve the disposable smoke profile. Setup must promote to an empty path.
   $normal=Join-Path $root 'native-profile'
   $preserved=Join-Path $root ('p-'+[guid]::NewGuid().ToString('N'))
   Plain $normal
   if(!(Test-Path -LiteralPath $normal -PathType Container) -or (Test-Path -LiteralPath $preserved)){throw 'Generic promotion precondition'}
   [IO.Directory]::Move($normal,$preserved)
   $controller=Start-Process -FilePath $setupHost -ArgumentList "--ci-import-browser $source" -PassThru
   try{
    if(!$controller.WaitForExit(200000)){throw "Installer import-only $source timeout"}
    if($controller.ExitCode -ne 0 -or !(Test-Path -LiteralPath $marker)){throw "Installer import-only $source failed: $(Get-Content -LiteralPath (Join-Path $root 'native-launch.result') -Raw -ErrorAction SilentlyContinue)"}
   }finally{if(!$controller.HasExited){$controller.Kill();$controller.WaitForExit()};$controller.Dispose()}
   if((Get-Content -LiteralPath $controllerReceipt -Raw).Trim() -cne "PASS installer-controlled import and promotion $source"){throw 'Installer import controller evidence missing'}
   if((Get-Content -LiteralPath (Join-Path $root 'native-launch.result') -Raw).Trim() -cne 'PASS promoted profile exact storage readback'){throw 'Promoted profile evidence missing'}
   if((Get-Content -LiteralPath (Join-Path $root 'native-browser-shutdown.result') -Raw).Trim() -cne 'PASS owned WebView2 browser exited'){throw 'Generic import-only browser exit unconfirmed'}
   if(Test-Path -LiteralPath $boardReady){throw 'Generic importer published dashboard readiness'}
   if($server.HasExited -or (Get-FileHash -LiteralPath $snapshot).Hash -cne $snapshotHash){throw 'Generic import affected server or export'}
   $imported=(Get-Content -LiteralPath $marker -Raw).Trim()
   $prefix=if($source -eq 'chrome'){'mc-'}else{'me-'}
   if($imported -cnotmatch ('^'+$prefix+'[a-f0-9]{32}$')){throw 'Generic import-only profile identity'}
   $importedDir=Join-Path $root $imported
   Plain $normal
   if(Test-Path -LiteralPath $importedDir){throw 'Promoted staging path still exists'}
   [IO.Directory]::Move($normal,$importedDir)
   [IO.Directory]::Move($preserved,$normal)
   Plain $importedDir
   # Keep the import-only profile intact; remove only its marker from this
   # disposable lab so the existing independent dashboard tests can run.
   $importReceipt=Join-Path $root "migration-$source.import-only.done"
   if(Test-Path -LiteralPath $importReceipt){throw 'Generic import receipt collision'}
   [IO.File]::Move($marker,$importReceipt)
   Write-Host "PASS Phase 8B installer-controlled $source import, promotion, exact reopened storage and graceful close"
   $chosen=$null
   foreach($round in 1..3){
    foreach($name in @('native-launch.ready','native-launch.stop','native-launch.result','native-browser-shutdown.result','native-migration-trace.log',"migration-$source.result")){
     Remove-Item -LiteralPath (Join-Path $root $name) -Force -ErrorAction SilentlyContinue
    }
    $board=Start-Process -FilePath $migrationHost -ArgumentList "--lab-launch-migrate window $source" -PassThru
    $null=$board.Handle
    for($i=0;$i -lt 720 -and !(Test-Path -LiteralPath $boardReady);$i++){
     if($board.HasExited -or $server.HasExited){
      foreach($name in @('native-launch.result','native-browser-shutdown.result','native-renderer.log','native-migration-trace.log',"migration-$source.attempt","migration-$source.chunks","migration-$source.binary-count","migration-$source.result")){
       $diagnostic=Join-Path $root $name
       if(Test-Path -LiteralPath $diagnostic -PathType Leaf){Write-Host ("MIGRATION TRACE "+$name+": "+(Get-Content -LiteralPath $diagnostic -Raw -Encoding UTF8))}
      }
      $boardExit=if($board.HasExited){$board.ExitCode}else{'running'}
      $serverExit=if($server.HasExited){$server.ExitCode}else{'running'}
      throw "Online migration $source round $round exited before readiness (board=$boardExit server=$serverExit)"
     }
     Start-Sleep -Milliseconds 250
    }
    if(!(Test-Path -LiteralPath $boardReady) -or !(Test-Path -LiteralPath $marker)){throw "Online migration $source round $round not committed"}
    $profileName=(Get-Content -LiteralPath $marker -Raw).Trim()
    $prefix=if($source -eq 'chrome'){'mc-'}else{'me-'}
    if($profileName -cnotmatch ('^'+$prefix+'[a-f0-9]{32}$')){throw 'Invalid migration profile marker'}
    if($round -eq 1){$chosen=$profileName}else{if($profileName -cne $chosen){throw 'Migration changed committed profile'}}
    $expected=if($round -eq 1){'PASS exact import and readback'}else{'PASS repeated launch preserves user edit and IndexedDB blobs'}
    if((Get-Content -LiteralPath (Join-Path $root "migration-$source.result") -Raw).Trim() -cne $expected){throw "Online migration result mismatch: $source $round"}
    Set-Content -LiteralPath (Join-Path $root 'native-launch.stop') 'stop' -Encoding ASCII
    if(!$board.WaitForExit(15000) -or $board.ExitCode -ne 0){throw "Online migration $source close failed"}
    if((Get-Content -LiteralPath (Join-Path $root 'native-browser-shutdown.result') -Raw).Trim() -cne 'PASS owned WebView2 browser exited'){throw 'Migration browser shutdown unconfirmed'}
    if((Get-FileHash -LiteralPath $snapshot).Hash -cne $snapshotHash){throw 'Migration export changed'}
    if($server.HasExited){throw 'Server exited during migration'}
    $board.Dispose();$board=$null
    Write-Host "PASS Phase 8B online browser migration $source round $round"
    if($round -eq 2){
     # Disposable CI only. Preserve the normal profile and never overwrite it.
     $normal=Join-Path $root 'native-profile'
     $staged=Join-Path $root $chosen
     $saved=Join-Path $root ('p-'+[guid]::NewGuid().ToString('N'))
     Plain $normal;Plain $staged
     if(!(Test-Path -LiteralPath $normal -PathType Container) -or !(Test-Path -LiteralPath $staged -PathType Container) -or (Test-Path -LiteralPath $saved)){throw 'Promotion path precondition'}
     $probe=Join-Path $root 'field-promoted-profile.verify'
     $receipt=Join-Path $root 'field-promoted-profile.result'
     foreach($name in @('native-launch.ready','native-launch.stop','native-launch.result','native-browser-shutdown.result','field-promoted-profile.verify','field-promoted-profile.result')){Remove-Item -LiteralPath (Join-Path $root $name) -Force -ErrorAction SilentlyContinue}
     [IO.Directory]::Move($normal,$saved)
     $promoted=$false;$closed=$true
     try{
      [IO.Directory]::Move($staged,$normal);$promoted=$true
      Set-Content -LiteralPath $probe $source -Encoding ASCII
      $board=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList '--lab-launch window' -PassThru
      $closed=$false;$null=$board.Handle
      for($i=0;$i -lt 240 -and !(Test-Path -LiteralPath $boardReady);$i++){if($board.HasExited -or $server.HasExited){break};Start-Sleep -Milliseconds 250}
      if($board.HasExited -or !(Test-Path -LiteralPath $boardReady) -or !(Test-Path -LiteralPath $receipt)){throw "Promoted profile startup failed: $source"}
      if((Get-Content -LiteralPath $receipt -Raw).Trim() -cne "PASS ordinary board reads promoted $source profile"){throw 'Ordinary board profile readback mismatch'}
      Set-Content -LiteralPath (Join-Path $root 'native-launch.stop') 'stop' -Encoding ASCII
      if(!$board.WaitForExit(15000) -or $board.ExitCode -ne 0){throw 'Promoted profile close failed'}
      if((Get-Content -LiteralPath (Join-Path $root 'native-browser-shutdown.result') -Raw).Trim() -cne 'PASS owned WebView2 browser exited'){throw 'Promoted browser exit unconfirmed'}
      $closed=$true;$board.Dispose();$board=$null
      Write-Host "PASS Phase 8B ordinary board uses promoted $source profile"
     }finally{
      Remove-Item -LiteralPath $probe -Force -ErrorAction SilentlyContinue
      if($closed){
       if($promoted){[IO.Directory]::Move($normal,$staged)}
       [IO.Directory]::Move($saved,$normal)
      }
      # On uncertain shutdown leave both profiles untouched for diagnosis.
     }
     # Round 3 reopens staged data and rechecks every IndexedDB record/blob
     # after the ordinary launcher has used that profile.
    }
   }
  }
 }
 Write-Host 'PASS isolated field pilot dashboard launch and close'
}finally{
 if($board -and !$board.HasExited){Set-Content -LiteralPath (Join-Path $root 'native-launch.stop') 'stop' -Encoding ASCII;if(!$board.WaitForExit(15000)){$board.Kill();$board.WaitForExit()}}
 if($server -and !$server.HasExited){Set-Content -LiteralPath (Join-Path $root 'native-read-server.stop') 'stop' -Encoding ASCII;if(!$server.WaitForExit(15000)){$server.Kill();$server.WaitForExit()}}
 foreach($kind in $static.Keys){$proc=$static[$kind];if(!$proc.HasExited){Set-Content -LiteralPath (Join-Path $root "$kind.static.stop") 'stop' -Encoding ASCII;if(!$proc.WaitForExit(5000)){$proc.Kill();$proc.WaitForExit()}};$proc.Dispose()}
 if($board){$board.Dispose()};if($server){$server.Dispose()}
 Remove-Item -LiteralPath (Join-Path $root 'field-smoke.flag') -Force -ErrorAction SilentlyContinue
 $env:LOCALAPPDATA=$realLocal;$env:HOJA_LAB_ROOT=$oldLab
 $lock.Dispose()
}


# End-to-end actual Setup double-click migration using real closed Chrome and Edge
# fixtures produced by the preceding browser tests. Separate disposable local
# directory; never reuse the field smoke installation or a teacher's profile.
if($Smoke -and $online -and $env:GITHUB_ACTIONS -eq 'true' -and $env:HOJA_CI_NATIVE_SETUP){
 foreach($migrationSource in @('edge','chrome')){
 $profileName=if($migrationSource -eq 'chrome'){'ChromeProfile'}else{'EdgeProfile'}
 $sourceProfile=Join-Path (Join-Path $root 'migration-legacy') $profileName
 $reference=Join-Path $root "migration-$migrationSource.json"
 Plain $sourceProfile;Plain $reference
 $fullLocal=Join-Path $env:RUNNER_TEMP ('fm-'+[guid]::NewGuid().ToString('N'))
 $legacy=Join-Path $fullLocal 'TeacherToolsLocal'
 $fullParent=Join-Path $fullLocal 'TeacherToolsWebView2OnlinePilotNative'
 $fullRoot=Join-Path $fullParent 'hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
 New-Item -ItemType Directory -Path $legacy -Force|Out-Null
 Copy-Item -LiteralPath $sourceProfile -Destination (Join-Path $legacy $profileName) -Recurse
 Set-Content -LiteralPath (Join-Path $legacy 'browser.txt') $migrationSource -Encoding ASCII
 $legacyRuntime=Join-Path $env:GITHUB_WORKSPACE 'runtime-src/system'
 foreach($name in @('server.ps1','runtime.ps1','presentation-server.ps1','speaker.ps1','release.json','dashboard.html')){
  Copy-Item -LiteralPath (Join-Path $legacyRuntime $name) -Destination (Join-Path $legacy $name)
 }
 $utf8=[Text.UTF8Encoding]::new($false)
 $fixtures=@{
  'school.json'='{"office":"B10","code":"1234567","name":"LAB SCHOOL","kind":"초등학교","address":"","grade":"","cls":"","sheet":""}'
  'weather-place.json'='{"name":"서울","lat":37.5665,"lon":126.9780}'
  'seating.json'='{"classId":"LAB_CLASS","className":"LAB_CLASS","students":[{"id":"lab1","name":"LAB_STUDENT"}],"assignments":[{"studentId":"lab1","seatId":"s1"}],"layout":{"rows":1,"cols":1}}'
  'coins.log'='{"type":"grant","id":"lab1","amount":10,"op":"legacy-fixture"}'
  'notice.log'='{"id":"legacy-notice","text":"LAB migration notice"}'
 }
 foreach($name in $fixtures.Keys){[IO.File]::WriteAllText((Join-Path $legacy $name),$fixtures[$name],$utf8)}
 $profileHashes=@{}
 $profileBase=Join-Path $legacy $profileName
 foreach($file in Get-ChildItem -LiteralPath $profileBase -File -Recurse -Force){Plain $file.FullName;$profileHashes[$file.FullName.Substring($profileBase.Length+1)]=(Get-FileHash -LiteralPath $file.FullName).Hash}
 $legacyServer=$null;$migrationSetup=$null
 $env:LOCALAPPDATA=$fullLocal
 $env:HOJA_CI_SETUP_DOUBLECLICK='true';$env:HOJA_CI_FULL_MIGRATION='true'
 try{
  $ps=Join-Path $env:SystemRoot 'System32/WindowsPowerShell/v1.0/powershell.exe'
  $legacyServer=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+(Join-Path $legacy 'server.ps1')+'"') -PassThru
  $null=$legacyServer.Handle
  for($i=0;$i -lt 80 -and !(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue);$i++){if($legacyServer.HasExited){throw 'Full migration source server exited'};Start-Sleep -Milliseconds 200}
  $health=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/health' -TimeoutSec 5
  if($health.service -cne 'teacher-tools-local'){throw 'Full migration source identity'}
  $migrationSetup=Start-Process -FilePath $env:HOJA_CI_NATIVE_SETUP -PassThru
  if(!$migrationSetup.WaitForExit(420000)){throw 'Full migration setup timeout'}
  if($migrationSetup.ExitCode -ne 0){throw "Full migration Setup failed: $(Get-Content -LiteralPath (Join-Path $fullRoot 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue)"}
  if(Test-Path -LiteralPath $legacy){throw 'Legacy installation not retired'}
  if(Test-Path -LiteralPath (Join-Path $fullParent 'legacy-retirement.pending.json')){throw 'Migration journal not committed'}
  $retired=@(Get-ChildItem -LiteralPath $fullParent -Directory -Filter 'legacy-retired-*')
  if($retired.Count -ne 1){throw 'Full migration original backup missing'}
  $backup=Join-Path $retired[0].FullName 'TeacherToolsLocal'
  foreach($name in $fixtures.Keys){
   if((Get-FileHash -LiteralPath (Join-Path $backup $name)).Hash -cne (Get-FileHash -LiteralPath (Join-Path $fullRoot ('local/TeacherToolsLocal/'+$name))).Hash){throw "Full migration server data mismatch: $name"}
  }
  foreach($name in $profileHashes.Keys){if((Get-FileHash -LiteralPath (Join-Path (Join-Path $backup $profileName) $name)).Hash -cne $profileHashes[$name]){throw 'Full migration source profile altered'}}
  if((Get-FileHash -LiteralPath $reference).Hash -cne (Get-FileHash -LiteralPath (Join-Path $fullRoot "migration-$migrationSource.json")).Hash){throw 'Full migration browser export differs from independent reference'}
  if((Get-Content -LiteralPath (Join-Path $fullRoot "ci-installer-import-$migrationSource.result") -Raw).Trim() -cne "PASS installer-controlled import and promotion $migrationSource"){throw 'Full migration promotion receipt missing'}
  if(!(Test-Path -LiteralPath (Join-Path $fullRoot 'native-profile') -PathType Container) -or !(Test-Path -LiteralPath (Join-Path $fullRoot 'native-replace-smoke.result'))){throw 'Full migration ordinary board startup missing'}
  if((Get-Content -LiteralPath (Join-Path $fullRoot 'field-promoted-profile.result') -Raw).Trim() -cne "PASS ordinary board reads promoted $migrationSource profile"){throw 'Full migration ordinary dashboard values mismatch'}
  if(Test-Path -LiteralPath (Join-Path $fullRoot 'field-promoted-profile.verify')){throw 'Full migration test probe remains active'}
  if(Test-Path -LiteralPath (Join-Path $fullRoot 'migration-transaction.json')){throw 'Full migration authorization remains active'}
  # Installed helper must reject a stale/forged token outside the live Setup transaction.
  $savedActions=$env:GITHUB_ACTIONS;$savedLab=$env:HOJA_LAB_ROOT;$savedLocal=$env:LOCALAPPDATA
  try{
   Remove-Item Env:GITHUB_ACTIONS -ErrorAction SilentlyContinue
   $env:HOJA_LAB_ROOT=$fullRoot;$env:LOCALAPPDATA=Join-Path $fullRoot 'local'
   $env:HOJA_MIGRATION_TRANSACTION='00000000000000000000000000000000'
   $denied=Start-Process -FilePath (Join-Path $fullRoot 'bin/HOJA-Migration.exe') -ArgumentList "--lab-launch-verify-promoted window $migrationSource" -PassThru
   try{if(!$denied.WaitForExit(15000)){$denied.Kill();throw 'Unauthorized migration helper timeout'};if($denied.ExitCode -ne 2){throw 'Unauthorized migration helper not refused'}}finally{$denied.Dispose()}
  }finally{
   $env:GITHUB_ACTIONS=$savedActions;$env:HOJA_LAB_ROOT=$savedLab;$env:LOCALAPPDATA=$savedLocal
   Remove-Item Env:HOJA_MIGRATION_TRANSACTION -ErrorAction SilentlyContinue
  }
  Write-Host "PASS Phase 8B $migrationSource installed helper refused outside live migration transaction"
  Write-Host "PASS Phase 8B actual double-click Setup full server and $migrationSource browser migration, exact source hashes, ordinary board startup and commit"
 }finally{
  if($migrationSetup){if(!$migrationSetup.HasExited){$migrationSetup.Kill();$migrationSetup.WaitForExit()};$migrationSetup.Dispose()}
  if($legacyServer){if(!$legacyServer.HasExited){$legacyServer.Kill();$legacyServer.WaitForExit()};$legacyServer.Dispose()}
  Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK,Env:HOJA_CI_FULL_MIGRATION -ErrorAction SilentlyContinue
  $env:LOCALAPPDATA=$realLocal
 }
}
}

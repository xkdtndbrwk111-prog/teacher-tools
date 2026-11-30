param([Parameter(Mandatory=$true)][string]$Package)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true'){throw 'Disposable CI only'}
$env:LOCALAPPDATA=Join-Path $env:RUNNER_TEMP ('native-start-'+[guid]::NewGuid().ToString('N'))
$legacy=Join-Path $env:LOCALAPPDATA 'TeacherToolsLocal'
New-Item -ItemType Directory -Path $legacy -Force|Out-Null
Set-Content -LiteralPath (Join-Path $legacy 'keep.txt') 'untouched'
$manifest=Get-Content -LiteralPath (Join-Path $Package 'manifest.json') -Raw|ConvertFrom-Json
$root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
$setup=Join-Path $Package 'Setup.exe'
function Invoke-Setup([string]$mode,[int]$expected){
 $p=Start-Process -FilePath $setup -ArgumentList "--ci-smoke $mode" -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Native setup timed out'}
 if($p.ExitCode -ne $expected){$log=Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue;throw "Native setup exit $($p.ExitCode) expected $expected; $log"}
 $p.Dispose()
}
# Simulate occupied port. The unrelated listener must remain alive.
$listener=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,17439)
$listener.Start()
try{Invoke-Setup window 1;if(!$listener.Server.IsBound){throw 'Existing listener stopped'}}finally{$listener.Stop()}
if(Test-Path $root){throw 'Installation created despite occupied port'}
$asset=Join-Path $Package 'payload/local/TeacherToolsLocal/release.json'
$bytes=[IO.File]::ReadAllBytes($asset)
try{[IO.File]::WriteAllText($asset,'tampered');Invoke-Setup window 1;if(Test-Path $root){throw 'Tampered installation created'}}finally{[IO.File]::WriteAllBytes($asset,$bytes)}
Invoke-Setup window 0
Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result')
Add-Type -AssemblyName System.Windows.Forms
$displayFile=Join-Path $root 'local/TeacherToolsLocal/display.txt'
$display=(Get-Content -LiteralPath $displayFile -Raw).Trim()
if($display -cne [Windows.Forms.Screen]::PrimaryScreen.DeviceName){throw 'Initial CI display choice incorrect'}
$displayHash=(Get-FileHash -LiteralPath $displayFile -Algorithm SHA256).Hash
$keep=Join-Path $root 'local/TeacherToolsLocal/native-test-data.keep'
Set-Content -LiteralPath $keep 'preserve'
Invoke-Setup wallpaper 0
Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result')
if((Get-FileHash -LiteralPath $displayFile -Algorithm SHA256).Hash -cne $displayHash){throw 'Saved monitor changed on restart'}
Write-Host 'PASS initial monitor preference and restart persistence (single CI display)'
if((Get-Content -LiteralPath $keep -Raw).Trim() -cne 'preserve'){throw 'Native data lost'}
if((Get-Content -LiteralPath (Join-Path $legacy 'keep.txt') -Raw).Trim() -cne 'untouched' -or @(Get-ChildItem -LiteralPath $legacy -Force).Count -ne 1){throw 'Legacy data changed'}
foreach($port in @(17439,4188,4189)){if(Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue){throw 'Listener survived'}}
# Start the installed launcher itself, not the extracted installer.
$installed=Join-Path $root 'Setup.exe'
$p=Start-Process -FilePath $installed -ArgumentList '--ci-installed window' -PassThru
if(!$p.WaitForExit(120000)){$p.Kill();throw 'Installed launcher timed out'}
if($p.ExitCode -ne 0){throw ('Installed launcher failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw))}
$p.Dispose()
# Kill only the verified main WebView2 process owned by the isolated board.
# The actual installed launcher must recover once with the same server.
$crashReady=Join-Path $root 'native-launch.ready'
$crashResult=Join-Path $root 'native-browser-recovery-test.result'
Remove-Item -LiteralPath $crashReady,$crashResult -Force -ErrorAction SilentlyContinue
$env:HOJA_CI_BROWSER_CRASH='true'
$crashSetup=$null
try{
 $crashSetup=Start-Process -FilePath $installed -ArgumentList '--ci-installed window' -PassThru
 $null=$crashSetup.Handle
 for($i=0;$i -lt 300 -and !(Test-Path -LiteralPath $crashReady);$i++){if($crashSetup.HasExited){throw 'Crash test setup exited before readiness'};Start-Sleep -Milliseconds 200}
 if(!(Test-Path -LiteralPath $crashReady)){throw 'Crash test readiness timeout'}
 $ready=(Get-Content -LiteralPath $crashReady -Raw).Trim().Split(' ')
 $boardPid=[int]$ready[1]
 $serverPid=[int](Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw)
 $profile=Join-Path $root 'native-profile'
 $escaped='(?:'+[regex]::Escape($profile)+'|'+[regex]::Escape((Join-Path $profile 'EBWebView'))+')'
 $browserFilter="Name='msedgewebview2.exe' AND ParentProcessId=$boardPid"
 $matches=@()
 for($i=0;$i -lt 30;$i++){
  $matches=@(Get-CimInstance Win32_Process -Filter $browserFilter|Where-Object {$_.CommandLine -match ('(?i)--user-data-dir=(?:"'+$escaped+'"|'+$escaped+')(?=\s|$)') -and $_.CommandLine -notmatch '(?:^|\s)--type='})
  if($matches.Count -eq 1){break}
  Start-Sleep -Milliseconds 200
 }
 if($matches.Count -ne 1){throw 'Unique owned WebView2 main process not verified'}
 $browserPid=[int]$matches[0].ProcessId
 $victim=[Diagnostics.Process]::GetProcessById($browserPid)
 try{
  $null=$victim.Handle
  $again=Get-CimInstance Win32_Process -Filter "ProcessId=$browserPid"
  if($victim.HasExited -or !$again -or $again.ParentProcessId -ne $boardPid -or $again.CommandLine -cne $matches[0].CommandLine){throw 'Browser process identity changed'}
  $victim.Kill()
  if(!$victim.WaitForExit(10000)){throw 'Owned browser crash injection timeout'}
 }finally{$victim.Dispose()}
 if(!$crashSetup.WaitForExit(90000)){throw 'Browser crash recovery timeout'}
 if($crashSetup.ExitCode -ne 0){throw ('Browser crash recovery failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue))}
 if(!(Test-Path -LiteralPath $crashResult)){throw 'Browser restart evidence missing'}
 $line=(Get-Content -LiteralPath $crashResult -Raw).Trim()
 if($line -notmatch ('^PASS restarted board '+$boardPid+' -> [0-9]+; same server '+$serverPid+'
$manifestFile=Join-Path $Package 'manifest.json'
$originalManifest=[IO.File]::ReadAllBytes($manifestFile)
try{
 $other=Get-Content -LiteralPath $manifestFile -Raw|ConvertFrom-Json
 $other.source=if($other.source -eq ('a'*40)){'b'*40}else{'a'*40}
 [IO.File]::WriteAllText($manifestFile,($other|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
 Invoke-Setup window 1
 if(@(Get-ChildItem -LiteralPath (Split-Path $root -Parent) -Directory).Count -ne 1){throw 'Build-specific second installation created'}
 if((Get-Content -LiteralPath $keep -Raw).Trim() -cne 'preserve'){throw 'Other installer changed data'}
 if((Get-Content -LiteralPath (Join-Path $root 'manifest.json') -Raw|ConvertFrom-Json).source -cne $manifest.source){throw 'Other installer changed installed identity'}
}finally{[IO.File]::WriteAllBytes($manifestFile,$originalManifest)}
# Explicit replacement of a different, verified baseline, preserving local data
# and the old installation. Simulate an older build with a changed dashboard.
$oldManifestPath=Join-Path $root 'manifest.json'
$oldDashboard=Join-Path $root 'local/TeacherToolsLocal/dashboard.html'
$prior=Get-Content -LiteralPath $oldManifestPath -Raw|ConvertFrom-Json
$prior.source=if($manifest.source -eq ('a'*40)){'b'*40}else{'a'*40}
[IO.File]::AppendAllText($oldDashboard,'<!-- previous beta fixture -->',[Text.UTF8Encoding]::new($false))
$entry=$prior.files|Where-Object {$_.path -ceq 'local/TeacherToolsLocal/dashboard.html'}
$entry.sha256=(Get-FileHash -LiteralPath $oldDashboard -Algorithm SHA256).Hash.ToLowerInvariant()
$entry.bytes=(Get-Item -LiteralPath $oldDashboard).Length
[IO.File]::WriteAllText($oldManifestPath,($prior|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
$oldHash=$entry.sha256
$sentinelHash=(Get-FileHash -LiteralPath $keep).Hash
# Construct an actual >260-character browser-like data path without relying
# on PowerShell 5.1 or machine-wide LongPathsEnabled.
Add-Type -TypeDefinition @'
using System;
using System.IO;
using System.Runtime.InteropServices;
using Microsoft.Win32.SafeHandles;
public static class LongBetaFixture {
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,ExactSpelling=true,SetLastError=true)]
 static extern bool CreateDirectoryW(string name,IntPtr security);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,ExactSpelling=true,SetLastError=true)]
 static extern SafeFileHandle CreateFileW(string name,uint access,uint share,IntPtr security,uint disposition,uint flags,IntPtr template);
 public static string Make(string root) {
  string rel="long-profile-fixture",p=@"\\?\"+root+@"\"+rel;
  Create(p);
  for(int i=0;i<5;i++){string n=new string((char)('a'+i),48);rel+=@"\"+n;p+=@"\"+n;Create(p);}
  rel+=@"\data.bin";p+=@"\data.bin";
  using(var h=CreateFileW(p,0x40000000,0,IntPtr.Zero,1,0,IntPtr.Zero)){
   if(h.IsInvalid)throw new System.ComponentModel.Win32Exception();
   using(var s=new FileStream(h,FileAccess.Write)){s.WriteByte(17);s.WriteByte(246);}
  }
  return rel;
 }
 static void Create(string path){if(!CreateDirectoryW(path,IntPtr.Zero))throw new System.ComponentModel.Win32Exception();}
 public static bool Check(string root,string rel){
  using(var h=CreateFileW(@"\\?\"+root+@"\"+rel,0x80000000,1,IntPtr.Zero,3,0,IntPtr.Zero)){
   if(h.IsInvalid)return false;
   using(var s=new FileStream(h,FileAccess.Read)){return s.ReadByte()==17&&s.ReadByte()==246&&s.ReadByte()==-1;}
  }
 }
}
'@
$longRelative=[LongBetaFixture]::Make($root)
if(($root+'\'+$longRelative).Length -le 260){throw 'Long path fixture not long enough'}
$p=Start-Process -FilePath $setup -ArgumentList '--ci-replace-beta' -PassThru
if(!$p.WaitForExit(120000)){$p.Kill();throw 'Beta replacement timed out'}
if($p.ExitCode -ne 0){throw ('Beta replacement failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue))}
$p.Dispose()
$backup=Join-Path (Split-Path $root -Parent) 'previous-beta-backup'
if(!(Test-Path -LiteralPath (Join-Path $root 'native-replace-smoke.result'))){throw 'Replacement startup not verified'}
if((Get-FileHash -LiteralPath (Join-Path $backup 'local/TeacherToolsLocal/dashboard.html')).Hash.ToLowerInvariant() -cne $oldHash){throw 'Previous baseline not retained'}
if((Get-FileHash -LiteralPath $oldDashboard).Hash -cne (Get-FileHash -LiteralPath (Join-Path $Package 'payload/local/TeacherToolsLocal/dashboard.html')).Hash){throw 'New baseline not installed'}
foreach($p in @($keep,(Join-Path $backup 'local/TeacherToolsLocal/native-test-data.keep'))){if((Get-FileHash -LiteralPath $p).Hash -cne $sentinelHash){throw 'Beta data not preserved'}}
if((Get-FileHash -LiteralPath $displayFile).Hash -cne $displayHash){throw 'Display lost in replacement'}
if((Get-Content -LiteralPath (Join-Path $legacy 'keep.txt') -Raw).Trim() -cne 'untouched'){throw 'Legacy data changed in replacement'}
if(![LongBetaFixture]::Check($root,$longRelative) -or ![LongBetaFixture]::Check($backup,$longRelative)){throw 'Long profile data lost in first replacement'}
Write-Host 'PASS explicit native beta replacement, old baseline backup, user data and monitor retained, extended-length profile data'
# Repeat with the actual no-argument entry point used by double-click.
# CI substitutes only the affirmative dialog response and exits after readiness.
$firstBackupHash=(Get-FileHash -LiteralPath (Join-Path $backup 'manifest.json')).Hash
$prior=Get-Content -LiteralPath $oldManifestPath -Raw|ConvertFrom-Json
$prior.source=if($manifest.source -eq ('c'*40)){'d'*40}else{'c'*40}
[IO.File]::AppendAllText($oldDashboard,'<!-- second previous beta fixture -->',[Text.UTF8Encoding]::new($false))
$entry=$prior.files|Where-Object {$_.path -ceq 'local/TeacherToolsLocal/dashboard.html'}
$entry.sha256=(Get-FileHash -LiteralPath $oldDashboard -Algorithm SHA256).Hash.ToLowerInvariant()
$entry.bytes=(Get-Item -LiteralPath $oldDashboard).Length
[IO.File]::WriteAllText($oldManifestPath,($prior|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
$secondBackupHash=(Get-FileHash -LiteralPath $oldManifestPath).Hash
$env:HOJA_CI_SETUP_DOUBLECLICK='true'
try{
 $p=Start-Process -FilePath $setup -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Double-click replacement timed out'}
 if($p.ExitCode -ne 0){throw ('Double-click replacement failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue))}
 $p.Dispose()
}finally{Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK -ErrorAction SilentlyContinue}
if((Get-Content -LiteralPath (Join-Path $root 'native-replace-smoke.result') -Raw) -cne 'PASS double-click replacement startup'){throw 'No-argument replacement not exercised'}
$archives=@(Get-ChildItem -LiteralPath (Split-Path $root -Parent) -Directory -Filter 'previous-beta-backup-*')
if($archives.Count -ne 1 -or (Get-FileHash -LiteralPath (Join-Path $archives[0].FullName 'manifest.json')).Hash -cne $firstBackupHash){throw 'First backup not retained'}
if((Get-FileHash -LiteralPath (Join-Path $backup 'manifest.json')).Hash -cne $secondBackupHash){throw 'Second backup not retained'}
if((Get-FileHash -LiteralPath $keep).Hash -cne $sentinelHash -or (Get-FileHash -LiteralPath $displayFile).Hash -cne $displayHash){throw 'Double-click update lost data'}
if(![LongBetaFixture]::Check($root,$longRelative) -or ![LongBetaFixture]::Check($backup,$longRelative) -or ![LongBetaFixture]::Check($archives[0].FullName,$longRelative)){throw 'Long profile data lost in repeated replacement'}
Write-Host 'PASS no-argument beta replacement with simulated consent, repeated backups, extended-length profile data and wallpaper startup'

$shortcutRoot=Join-Path $root 'shortcut-test'
$linkName=([string][char]0xD638)+([string][char]0xC790)+([string][char]0xBCF4)+([string][char]0xB4DC)+' WebView2.lnk'
$desktop=Join-Path $shortcutRoot "desktop/$linkName"
$startup=Join-Path $shortcutRoot "startup/$linkName"
function Verify-Link([string]$file){
 if(!(Test-Path -LiteralPath $file)){throw "Missing shortcut: $file"}
 # Verify independent file format and required flags, then ask a NEW installed
 # process to read the actual link with the Windows Shell Link API.
 $bytes=[IO.File]::ReadAllBytes([IO.Path]::GetFullPath($file))
 if($bytes.Length -lt 80 -or [BitConverter]::ToUInt32($bytes,0) -ne 76){throw 'Invalid shell link header'}
 $guid=[guid]::new([byte[]]($bytes[4..19]))
 if($guid -ne [guid]'00021401-0000-0000-C000-000000000046'){throw 'Invalid shell link class'}
 $flags=[BitConverter]::ToUInt32($bytes,20)
 if(($flags -band 0x30) -ne 0x30){throw 'Shortcut missing work directory or arguments'}
 $mode=if($file -eq $desktop){'verify-desktop'}elseif($file -eq $startup){'verify-startup'}else{throw 'Unexpected shortcut'}
 $p=Start-Process -FilePath $installed -ArgumentList "--ci-shortcuts $mode" -PassThru
 if(!$p.WaitForExit(30000)){$p.Kill();throw 'Shortcut verification timed out'}
 if($p.ExitCode -ne 0){throw ('Native shortcut verification failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw))}
 $p.Dispose()
}
function Toggle-Startup([string]$mode){
 $p=Start-Process -FilePath $installed -ArgumentList "--ci-shortcuts $mode" -PassThru
 if(!$p.WaitForExit(30000)){$p.Kill();throw 'Shortcut operation timed out'}
 if($p.ExitCode -ne 0){throw "Shortcut operation failed: $($p.ExitCode)"}
 $p.Dispose()
}
Verify-Link $desktop
if(Test-Path -LiteralPath $startup){throw 'Autostart enabled without consent'}
Toggle-Startup on
Verify-Link $startup
Toggle-Startup on
if(@(Get-ChildItem -LiteralPath (Split-Path $startup -Parent) -Filter '*.lnk').Count -ne 1){throw 'Duplicate startup shortcuts'}
Toggle-Startup off
if(Test-Path -LiteralPath $startup){throw 'Autostart not removed'}
Toggle-Startup on
Write-Host 'PASS desktop shortcut and opt-in startup toggle'
Write-Host 'PASS native startup, fixed installation identity, installed launcher, second build refusal and legacy data preservation'

# Exercise actual signed runtime replacement with a disposable test key. No release key/feed.
$p=Start-Process -FilePath $setup -ArgumentList '--ci-update-cycle' -PassThru
if(!$p.WaitForExit(180000)){$p.Kill();throw 'Native update cycle timed out'}
if($p.ExitCode -ne 0){$log=Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue;throw "Native update cycle failed: $log"}
$p.Dispose()
Get-Content -LiteralPath (Join-Path $root 'native-update-cycle.result')
if(Test-Path (Join-Path $root 'native-update-transaction')){throw 'Pending update survived successful test'}
Write-Host 'PASS actual signed update/rollback and WebView2 profile persistence in native setup'

# Fresh process from the actual installed executable must accept the authenticated
# new inventory instead of incorrectly comparing it against the initial package.
$p=Start-Process -FilePath $installed -ArgumentList '--ci-installed window' -PassThru
if(!$p.WaitForExit(120000)){$p.Kill();throw 'Updated installed launcher timed out'}
if($p.ExitCode -ne 0){throw ('Updated installed launcher failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw))}
$p.Dispose()
if((Get-Content -LiteralPath (Join-Path $root 'native-current-version.result') -Raw).Trim() -cne '1.66.44'){throw 'Wrong verified installed version'}
if((Get-Content -LiteralPath $keep -Raw).Trim() -cne 'classroom-sentinel'){throw 'Updated classroom data lost'}
$receipt=Join-Path $root 'native-current-signed.json'
$receiptBytes=[IO.File]::ReadAllBytes($receipt)
try{
 [IO.File]::WriteAllText($receipt,'{}')
 $p=Start-Process -FilePath $installed -ArgumentList '--ci-installed window' -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Receipt rejection timed out'}
 if($p.ExitCode -ne 1){throw 'Tampered signed installed inventory accepted'}
 $p.Dispose()
}finally{[IO.File]::WriteAllBytes($receipt,$receiptBytes)}
Write-Host 'PASS fresh installed launcher after signed update, persisted version and tampered receipt rejection'

if((Get-Content -LiteralPath (Join-Path $root 'native-update-cycle.result') -Raw) -notmatch 'PASS automatic startup update path and offline fallback'){throw 'Automatic update path missing'}

Verify-Link $desktop
Verify-Link $startup
Toggle-Startup off
if(Test-Path -LiteralPath $startup){throw 'Updated autostart removal failed'}
Write-Host 'PASS desktop/startup shortcut stable across signed update'


# Actual no-argument fresh migration, with disposable legacy installation.
$env:LOCALAPPDATA=Join-Path $env:RUNNER_TEMP ('native-retire-'+[guid]::NewGuid().ToString('N'))
$parent=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative'
$legacy=Join-Path $env:LOCALAPPDATA 'TeacherToolsLocal'
$root=Join-Path $parent 'hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
$oldDesktop=Join-Path $parent 'legacy-test-desktop'
$oldStartup=Join-Path $parent 'legacy-test-startup'
New-Item -ItemType Directory -Path $legacy,$oldDesktop,$oldStartup,(Join-Path $legacy 'ChromeProfile') -Force|Out-Null
foreach($name in @('runtime.ps1','dashboard.html','release.json','launch-hidden.vbs')){Set-Content -LiteralPath (Join-Path $legacy $name) 'disposable fixture'}
Set-Content -LiteralPath (Join-Path $legacy 'ChromeProfile/teacher-data.txt') 'classroom-retained'
# Disposable server-data migration fixture: all five allowlisted files.
$legacyUtf8=[Text.UTF8Encoding]::new($false)
$legacyFiles=@{
 'school.json'='{"office":"B10","code":"1234567","name":"LAB SCHOOL","kind":"초등학교","address":"","grade":"","cls":"","sheet":""}'
 'weather-place.json'='{"name":"서울","lat":37.5665,"lon":126.9780}'
 'seating.json'='{"classId":"LAB_CLASS","className":"LAB_CLASS","students":[{"id":"lab1","name":"LAB_STUDENT"}],"assignments":[{"studentId":"lab1","seatId":"s1"}],"layout":{"rows":1,"cols":1}}'
 'coins.log'='{"type":"grant","id":"lab1","amount":10,"op":"legacy-fixture"}'
 'notice.log'='{"id":"legacy-notice","text":"LAB migration notice"}'
}
foreach($name in $legacyFiles.Keys){[IO.File]::WriteAllText((Join-Path $legacy $name),$legacyFiles[$name],$legacyUtf8)}
$media=Join-Path $env:LOCALAPPDATA 'TeacherToolsMedia'
New-Item -ItemType Directory -Path $media|Out-Null
Set-Content -LiteralPath (Join-Path $media 'video.keep') 'media-retained'
$serverScript=Join-Path $legacy 'server.ps1'
$watchScript=Join-Path $legacy 'board-heartbeat.ps1'
$otherScript=Join-Path $env:LOCALAPPDATA 'unrelated.ps1'
# Real pinned PowerShell server in a disposable profile; no real user data.
$legacyRuntime=Join-Path $PSScriptRoot '../../runtime-src/system'
foreach($name in @('server.ps1','runtime.ps1','presentation-server.ps1','speaker.ps1','release.json','dashboard.html')){
 Copy-Item -LiteralPath (Join-Path $legacyRuntime $name) -Destination (Join-Path $legacy $name) -Force
}
Set-Content -LiteralPath $watchScript 'while($true){Start-Sleep -Milliseconds 200}'
Copy-Item -LiteralPath $watchScript -Destination $otherScript
$shell=New-Object -ComObject WScript.Shell
foreach($folder in @($oldDesktop,$oldStartup)){
 $link=$shell.CreateShortcut((Join-Path $folder 'old-hoja.lnk'))
 $link.TargetPath=Join-Path $env:SystemRoot 'System32/wscript.exe'
 $link.Arguments='"'+(Join-Path $legacy 'launch-hidden.vbs')+'"'
 $link.Save()
}
$link=$shell.CreateShortcut((Join-Path $oldDesktop 'unrelated.lnk'))
$link.TargetPath=Join-Path $env:SystemRoot 'System32/notepad.exe';$link.Save()
$ps=Join-Path $env:SystemRoot 'System32/WindowsPowerShell/v1.0/powershell.exe'
$server=$null;$watcher=$null;$unrelated=$null
$env:HOJA_CI_SETUP_DOUBLECLICK='true'
try{
 # First reject an unrelated listener without moving any legacy files.
 $listener=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,17439);$listener.Start()
 try{
  $p=Start-Process -FilePath $setup -PassThru
  if(!$p.WaitForExit(30000)){$p.Kill();throw 'Unrelated port rejection timed out'}
  if($p.ExitCode -ne 1 -or !(Test-Path $legacy) -or !(Test-Path (Join-Path $oldStartup 'old-hoja.lnk'))){throw 'Unsafe unrelated listener handling'}
 }finally{$listener.Stop()}
 $server=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+$serverScript+'"') -PassThru
 $watcher=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+$watchScript+'"') -PassThru
 $unrelated=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+$otherScript+'"') -PassThru
 foreach($proc in @($server,$watcher,$unrelated)){$null=$proc.Handle}
 for($i=0;$i -lt 80 -and !(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue);$i++){Start-Sleep -Milliseconds 200}
 if(!(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue)){throw 'Legacy fixture listener missing'}
 $legacyHealth=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/health' -TimeoutSec 5
 if($legacyHealth.service -cne 'teacher-tools-local'){throw 'Actual legacy health identity mismatch'}
 $p=Start-Process -FilePath $setup -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Legacy migration timed out'}
 if($p.ExitCode -ne 0){throw ('Legacy migration failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue))}
 if(!$server.HasExited -or !$watcher.HasExited -or $unrelated.HasExited){throw 'Wrong legacy process termination'}
 if(Test-Path $legacy){throw 'Legacy executable directory remains active'}
 $retired=@(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-retired-*')
 if($retired.Count -ne 1){throw 'Legacy backup missing or ambiguous'}
 if((Get-Content -LiteralPath (Join-Path $retired[0].FullName 'TeacherToolsLocal/ChromeProfile/teacher-data.txt') -Raw).Trim() -cne 'classroom-retained'){throw 'Legacy profile data lost'}
 if((Get-Content -LiteralPath (Join-Path $media 'video.keep') -Raw).Trim() -cne 'media-retained'){throw 'Media changed'}
 if((Test-Path (Join-Path $oldStartup 'old-hoja.lnk')) -or (Test-Path (Join-Path $oldDesktop 'old-hoja.lnk')) -or !(Test-Path (Join-Path $oldDesktop 'unrelated.lnk'))){throw 'Incorrect legacy shortcut retirement'}
 if(!(Test-Path (Join-Path $retired[0].FullName 'shortcuts-1/old-hoja.lnk'))){throw 'Legacy startup link not recoverable'}
 if(!(Test-Path (Join-Path $root 'native-replace-smoke.result'))){throw 'Native startup not confirmed'}
 $restoreResult=Join-Path $root 'native-legacy-server-restore.result'
 if(!(Test-Path -LiteralPath $restoreResult) -or (Get-Content -LiteralPath $restoreResult -Raw).Trim() -cne 'PASS five legacy server files exact restore and readback'){throw 'Legacy server restore evidence missing'}
 foreach($name in $legacyFiles.Keys){
  $src=Join-Path $retired[0].FullName ('TeacherToolsLocal/'+$name)
  $dst=Join-Path $root ('local/TeacherToolsLocal/'+$name)
  if(!(Test-Path -LiteralPath $dst) -or (Get-FileHash -LiteralPath $src).Hash -cne (Get-FileHash -LiteralPath $dst).Hash){throw "Legacy server file mismatch: $name"}
 }
 $exports=@(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-preflight-*')
 if($exports.Count -ne 1){throw 'Legacy API export evidence missing or ambiguous'}
 $export=Get-Content -LiteralPath (Join-Path $exports[0].FullName 'server-files.json') -Raw -Encoding UTF8|ConvertFrom-Json
 foreach($name in $legacyFiles.Keys){
  $src=Join-Path $retired[0].FullName ('TeacherToolsLocal/'+$name)
  if($export.files.$name -cne [Convert]::ToBase64String([IO.File]::ReadAllBytes($src))){throw "Legacy HTTP export mismatch: $name"}
 }
 Write-Host 'PASS Phase 8B actual legacy PowerShell API export, five-file native restore and exact hashes preserved after board startup'
 Write-Host 'PASS no-argument legacy retirement, verified process ownership, unrelated listener refusal, shortcut and profile backup, media preserved and native startup'
}finally{
 Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK -ErrorAction SilentlyContinue
 foreach($proc in @($server,$watcher,$unrelated)){if($proc){if(!$proc.HasExited){$proc.Kill();$proc.WaitForExit()};$proc.Dispose()}}
}
)){throw "Wrong browser restart evidence: $line"}
 Write-Host ('PASS Phase 8B actual owned WebView2 process crash and recovery: '+$line)
}finally{
 Remove-Item Env:HOJA_CI_BROWSER_CRASH -ErrorAction SilentlyContinue
 if($crashSetup){if(!$crashSetup.HasExited){$crashSetup.Kill();$crashSetup.WaitForExit()};$crashSetup.Dispose()}
}
# A different build identity must not create a second installation or replace data.
$manifestFile=Join-Path $Package 'manifest.json'
$originalManifest=[IO.File]::ReadAllBytes($manifestFile)
try{
 $other=Get-Content -LiteralPath $manifestFile -Raw|ConvertFrom-Json
 $other.source=if($other.source -eq ('a'*40)){'b'*40}else{'a'*40}
 [IO.File]::WriteAllText($manifestFile,($other|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
 Invoke-Setup window 1
 if(@(Get-ChildItem -LiteralPath (Split-Path $root -Parent) -Directory).Count -ne 1){throw 'Build-specific second installation created'}
 if((Get-Content -LiteralPath $keep -Raw).Trim() -cne 'preserve'){throw 'Other installer changed data'}
 if((Get-Content -LiteralPath (Join-Path $root 'manifest.json') -Raw|ConvertFrom-Json).source -cne $manifest.source){throw 'Other installer changed installed identity'}
}finally{[IO.File]::WriteAllBytes($manifestFile,$originalManifest)}
# Explicit replacement of a different, verified baseline, preserving local data
# and the old installation. Simulate an older build with a changed dashboard.
$oldManifestPath=Join-Path $root 'manifest.json'
$oldDashboard=Join-Path $root 'local/TeacherToolsLocal/dashboard.html'
$prior=Get-Content -LiteralPath $oldManifestPath -Raw|ConvertFrom-Json
$prior.source=if($manifest.source -eq ('a'*40)){'b'*40}else{'a'*40}
[IO.File]::AppendAllText($oldDashboard,'<!-- previous beta fixture -->',[Text.UTF8Encoding]::new($false))
$entry=$prior.files|Where-Object {$_.path -ceq 'local/TeacherToolsLocal/dashboard.html'}
$entry.sha256=(Get-FileHash -LiteralPath $oldDashboard -Algorithm SHA256).Hash.ToLowerInvariant()
$entry.bytes=(Get-Item -LiteralPath $oldDashboard).Length
[IO.File]::WriteAllText($oldManifestPath,($prior|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
$oldHash=$entry.sha256
$sentinelHash=(Get-FileHash -LiteralPath $keep).Hash
# Construct an actual >260-character browser-like data path without relying
# on PowerShell 5.1 or machine-wide LongPathsEnabled.
Add-Type -TypeDefinition @'
using System;
using System.IO;
using System.Runtime.InteropServices;
using Microsoft.Win32.SafeHandles;
public static class LongBetaFixture {
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,ExactSpelling=true,SetLastError=true)]
 static extern bool CreateDirectoryW(string name,IntPtr security);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,ExactSpelling=true,SetLastError=true)]
 static extern SafeFileHandle CreateFileW(string name,uint access,uint share,IntPtr security,uint disposition,uint flags,IntPtr template);
 public static string Make(string root) {
  string rel="long-profile-fixture",p=@"\\?\"+root+@"\"+rel;
  Create(p);
  for(int i=0;i<5;i++){string n=new string((char)('a'+i),48);rel+=@"\"+n;p+=@"\"+n;Create(p);}
  rel+=@"\data.bin";p+=@"\data.bin";
  using(var h=CreateFileW(p,0x40000000,0,IntPtr.Zero,1,0,IntPtr.Zero)){
   if(h.IsInvalid)throw new System.ComponentModel.Win32Exception();
   using(var s=new FileStream(h,FileAccess.Write)){s.WriteByte(17);s.WriteByte(246);}
  }
  return rel;
 }
 static void Create(string path){if(!CreateDirectoryW(path,IntPtr.Zero))throw new System.ComponentModel.Win32Exception();}
 public static bool Check(string root,string rel){
  using(var h=CreateFileW(@"\\?\"+root+@"\"+rel,0x80000000,1,IntPtr.Zero,3,0,IntPtr.Zero)){
   if(h.IsInvalid)return false;
   using(var s=new FileStream(h,FileAccess.Read)){return s.ReadByte()==17&&s.ReadByte()==246&&s.ReadByte()==-1;}
  }
 }
}
'@
$longRelative=[LongBetaFixture]::Make($root)
if(($root+'\'+$longRelative).Length -le 260){throw 'Long path fixture not long enough'}
$p=Start-Process -FilePath $setup -ArgumentList '--ci-replace-beta' -PassThru
if(!$p.WaitForExit(120000)){$p.Kill();throw 'Beta replacement timed out'}
if($p.ExitCode -ne 0){throw ('Beta replacement failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue))}
$p.Dispose()
$backup=Join-Path (Split-Path $root -Parent) 'previous-beta-backup'
if(!(Test-Path -LiteralPath (Join-Path $root 'native-replace-smoke.result'))){throw 'Replacement startup not verified'}
if((Get-FileHash -LiteralPath (Join-Path $backup 'local/TeacherToolsLocal/dashboard.html')).Hash.ToLowerInvariant() -cne $oldHash){throw 'Previous baseline not retained'}
if((Get-FileHash -LiteralPath $oldDashboard).Hash -cne (Get-FileHash -LiteralPath (Join-Path $Package 'payload/local/TeacherToolsLocal/dashboard.html')).Hash){throw 'New baseline not installed'}
foreach($p in @($keep,(Join-Path $backup 'local/TeacherToolsLocal/native-test-data.keep'))){if((Get-FileHash -LiteralPath $p).Hash -cne $sentinelHash){throw 'Beta data not preserved'}}
if((Get-FileHash -LiteralPath $displayFile).Hash -cne $displayHash){throw 'Display lost in replacement'}
if((Get-Content -LiteralPath (Join-Path $legacy 'keep.txt') -Raw).Trim() -cne 'untouched'){throw 'Legacy data changed in replacement'}
if(![LongBetaFixture]::Check($root,$longRelative) -or ![LongBetaFixture]::Check($backup,$longRelative)){throw 'Long profile data lost in first replacement'}
Write-Host 'PASS explicit native beta replacement, old baseline backup, user data and monitor retained, extended-length profile data'
# Repeat with the actual no-argument entry point used by double-click.
# CI substitutes only the affirmative dialog response and exits after readiness.
$firstBackupHash=(Get-FileHash -LiteralPath (Join-Path $backup 'manifest.json')).Hash
$prior=Get-Content -LiteralPath $oldManifestPath -Raw|ConvertFrom-Json
$prior.source=if($manifest.source -eq ('c'*40)){'d'*40}else{'c'*40}
[IO.File]::AppendAllText($oldDashboard,'<!-- second previous beta fixture -->',[Text.UTF8Encoding]::new($false))
$entry=$prior.files|Where-Object {$_.path -ceq 'local/TeacherToolsLocal/dashboard.html'}
$entry.sha256=(Get-FileHash -LiteralPath $oldDashboard -Algorithm SHA256).Hash.ToLowerInvariant()
$entry.bytes=(Get-Item -LiteralPath $oldDashboard).Length
[IO.File]::WriteAllText($oldManifestPath,($prior|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
$secondBackupHash=(Get-FileHash -LiteralPath $oldManifestPath).Hash
$env:HOJA_CI_SETUP_DOUBLECLICK='true'
try{
 $p=Start-Process -FilePath $setup -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Double-click replacement timed out'}
 if($p.ExitCode -ne 0){throw ('Double-click replacement failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue))}
 $p.Dispose()
}finally{Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK -ErrorAction SilentlyContinue}
if((Get-Content -LiteralPath (Join-Path $root 'native-replace-smoke.result') -Raw) -cne 'PASS double-click replacement startup'){throw 'No-argument replacement not exercised'}
$archives=@(Get-ChildItem -LiteralPath (Split-Path $root -Parent) -Directory -Filter 'previous-beta-backup-*')
if($archives.Count -ne 1 -or (Get-FileHash -LiteralPath (Join-Path $archives[0].FullName 'manifest.json')).Hash -cne $firstBackupHash){throw 'First backup not retained'}
if((Get-FileHash -LiteralPath (Join-Path $backup 'manifest.json')).Hash -cne $secondBackupHash){throw 'Second backup not retained'}
if((Get-FileHash -LiteralPath $keep).Hash -cne $sentinelHash -or (Get-FileHash -LiteralPath $displayFile).Hash -cne $displayHash){throw 'Double-click update lost data'}
if(![LongBetaFixture]::Check($root,$longRelative) -or ![LongBetaFixture]::Check($backup,$longRelative) -or ![LongBetaFixture]::Check($archives[0].FullName,$longRelative)){throw 'Long profile data lost in repeated replacement'}
Write-Host 'PASS no-argument beta replacement with simulated consent, repeated backups, extended-length profile data and wallpaper startup'

$shortcutRoot=Join-Path $root 'shortcut-test'
$linkName=([string][char]0xD638)+([string][char]0xC790)+([string][char]0xBCF4)+([string][char]0xB4DC)+' WebView2.lnk'
$desktop=Join-Path $shortcutRoot "desktop/$linkName"
$startup=Join-Path $shortcutRoot "startup/$linkName"
function Verify-Link([string]$file){
 if(!(Test-Path -LiteralPath $file)){throw "Missing shortcut: $file"}
 # Verify independent file format and required flags, then ask a NEW installed
 # process to read the actual link with the Windows Shell Link API.
 $bytes=[IO.File]::ReadAllBytes([IO.Path]::GetFullPath($file))
 if($bytes.Length -lt 80 -or [BitConverter]::ToUInt32($bytes,0) -ne 76){throw 'Invalid shell link header'}
 $guid=[guid]::new([byte[]]($bytes[4..19]))
 if($guid -ne [guid]'00021401-0000-0000-C000-000000000046'){throw 'Invalid shell link class'}
 $flags=[BitConverter]::ToUInt32($bytes,20)
 if(($flags -band 0x30) -ne 0x30){throw 'Shortcut missing work directory or arguments'}
 $mode=if($file -eq $desktop){'verify-desktop'}elseif($file -eq $startup){'verify-startup'}else{throw 'Unexpected shortcut'}
 $p=Start-Process -FilePath $installed -ArgumentList "--ci-shortcuts $mode" -PassThru
 if(!$p.WaitForExit(30000)){$p.Kill();throw 'Shortcut verification timed out'}
 if($p.ExitCode -ne 0){throw ('Native shortcut verification failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw))}
 $p.Dispose()
}
function Toggle-Startup([string]$mode){
 $p=Start-Process -FilePath $installed -ArgumentList "--ci-shortcuts $mode" -PassThru
 if(!$p.WaitForExit(30000)){$p.Kill();throw 'Shortcut operation timed out'}
 if($p.ExitCode -ne 0){throw "Shortcut operation failed: $($p.ExitCode)"}
 $p.Dispose()
}
Verify-Link $desktop
if(Test-Path -LiteralPath $startup){throw 'Autostart enabled without consent'}
Toggle-Startup on
Verify-Link $startup
Toggle-Startup on
if(@(Get-ChildItem -LiteralPath (Split-Path $startup -Parent) -Filter '*.lnk').Count -ne 1){throw 'Duplicate startup shortcuts'}
Toggle-Startup off
if(Test-Path -LiteralPath $startup){throw 'Autostart not removed'}
Toggle-Startup on
Write-Host 'PASS desktop shortcut and opt-in startup toggle'
Write-Host 'PASS native startup, fixed installation identity, installed launcher, second build refusal and legacy data preservation'

# Exercise actual signed runtime replacement with a disposable test key. No release key/feed.
$p=Start-Process -FilePath $setup -ArgumentList '--ci-update-cycle' -PassThru
if(!$p.WaitForExit(180000)){$p.Kill();throw 'Native update cycle timed out'}
if($p.ExitCode -ne 0){$log=Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue;throw "Native update cycle failed: $log"}
$p.Dispose()
Get-Content -LiteralPath (Join-Path $root 'native-update-cycle.result')
if(Test-Path (Join-Path $root 'native-update-transaction')){throw 'Pending update survived successful test'}
Write-Host 'PASS actual signed update/rollback and WebView2 profile persistence in native setup'

# Fresh process from the actual installed executable must accept the authenticated
# new inventory instead of incorrectly comparing it against the initial package.
$p=Start-Process -FilePath $installed -ArgumentList '--ci-installed window' -PassThru
if(!$p.WaitForExit(120000)){$p.Kill();throw 'Updated installed launcher timed out'}
if($p.ExitCode -ne 0){throw ('Updated installed launcher failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw))}
$p.Dispose()
if((Get-Content -LiteralPath (Join-Path $root 'native-current-version.result') -Raw).Trim() -cne '1.66.44'){throw 'Wrong verified installed version'}
if((Get-Content -LiteralPath $keep -Raw).Trim() -cne 'classroom-sentinel'){throw 'Updated classroom data lost'}
$receipt=Join-Path $root 'native-current-signed.json'
$receiptBytes=[IO.File]::ReadAllBytes($receipt)
try{
 [IO.File]::WriteAllText($receipt,'{}')
 $p=Start-Process -FilePath $installed -ArgumentList '--ci-installed window' -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Receipt rejection timed out'}
 if($p.ExitCode -ne 1){throw 'Tampered signed installed inventory accepted'}
 $p.Dispose()
}finally{[IO.File]::WriteAllBytes($receipt,$receiptBytes)}
Write-Host 'PASS fresh installed launcher after signed update, persisted version and tampered receipt rejection'

if((Get-Content -LiteralPath (Join-Path $root 'native-update-cycle.result') -Raw) -notmatch 'PASS automatic startup update path and offline fallback'){throw 'Automatic update path missing'}

Verify-Link $desktop
Verify-Link $startup
Toggle-Startup off
if(Test-Path -LiteralPath $startup){throw 'Updated autostart removal failed'}
Write-Host 'PASS desktop/startup shortcut stable across signed update'


# Actual no-argument fresh migration, with disposable legacy installation.
$env:LOCALAPPDATA=Join-Path $env:RUNNER_TEMP ('native-retire-'+[guid]::NewGuid().ToString('N'))
$parent=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative'
$legacy=Join-Path $env:LOCALAPPDATA 'TeacherToolsLocal'
$root=Join-Path $parent 'hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
$oldDesktop=Join-Path $parent 'legacy-test-desktop'
$oldStartup=Join-Path $parent 'legacy-test-startup'
New-Item -ItemType Directory -Path $legacy,$oldDesktop,$oldStartup,(Join-Path $legacy 'ChromeProfile') -Force|Out-Null
foreach($name in @('runtime.ps1','dashboard.html','release.json','launch-hidden.vbs')){Set-Content -LiteralPath (Join-Path $legacy $name) 'disposable fixture'}
Set-Content -LiteralPath (Join-Path $legacy 'ChromeProfile/teacher-data.txt') 'classroom-retained'
# Disposable server-data migration fixture: all five allowlisted files.
$legacyUtf8=[Text.UTF8Encoding]::new($false)
$legacyFiles=@{
 'school.json'='{"office":"B10","code":"1234567","name":"LAB SCHOOL","kind":"초등학교","address":"","grade":"","cls":"","sheet":""}'
 'weather-place.json'='{"name":"서울","lat":37.5665,"lon":126.9780}'
 'seating.json'='{"classId":"LAB_CLASS","className":"LAB_CLASS","students":[{"id":"lab1","name":"LAB_STUDENT"}],"assignments":[{"studentId":"lab1","seatId":"s1"}],"layout":{"rows":1,"cols":1}}'
 'coins.log'='{"type":"grant","id":"lab1","amount":10,"op":"legacy-fixture"}'
 'notice.log'='{"id":"legacy-notice","text":"LAB migration notice"}'
}
foreach($name in $legacyFiles.Keys){[IO.File]::WriteAllText((Join-Path $legacy $name),$legacyFiles[$name],$legacyUtf8)}
$media=Join-Path $env:LOCALAPPDATA 'TeacherToolsMedia'
New-Item -ItemType Directory -Path $media|Out-Null
Set-Content -LiteralPath (Join-Path $media 'video.keep') 'media-retained'
$serverScript=Join-Path $legacy 'server.ps1'
$watchScript=Join-Path $legacy 'board-heartbeat.ps1'
$otherScript=Join-Path $env:LOCALAPPDATA 'unrelated.ps1'
# Real pinned PowerShell server in a disposable profile; no real user data.
$legacyRuntime=Join-Path $PSScriptRoot '../../runtime-src/system'
foreach($name in @('server.ps1','runtime.ps1','presentation-server.ps1','speaker.ps1','release.json','dashboard.html')){
 Copy-Item -LiteralPath (Join-Path $legacyRuntime $name) -Destination (Join-Path $legacy $name) -Force
}
Set-Content -LiteralPath $watchScript 'while($true){Start-Sleep -Milliseconds 200}'
Copy-Item -LiteralPath $watchScript -Destination $otherScript
$shell=New-Object -ComObject WScript.Shell
foreach($folder in @($oldDesktop,$oldStartup)){
 $link=$shell.CreateShortcut((Join-Path $folder 'old-hoja.lnk'))
 $link.TargetPath=Join-Path $env:SystemRoot 'System32/wscript.exe'
 $link.Arguments='"'+(Join-Path $legacy 'launch-hidden.vbs')+'"'
 $link.Save()
}
$link=$shell.CreateShortcut((Join-Path $oldDesktop 'unrelated.lnk'))
$link.TargetPath=Join-Path $env:SystemRoot 'System32/notepad.exe';$link.Save()
$ps=Join-Path $env:SystemRoot 'System32/WindowsPowerShell/v1.0/powershell.exe'
$server=$null;$watcher=$null;$unrelated=$null
$env:HOJA_CI_SETUP_DOUBLECLICK='true'
try{
 # First reject an unrelated listener without moving any legacy files.
 $listener=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,17439);$listener.Start()
 try{
  $p=Start-Process -FilePath $setup -PassThru
  if(!$p.WaitForExit(30000)){$p.Kill();throw 'Unrelated port rejection timed out'}
  if($p.ExitCode -ne 1 -or !(Test-Path $legacy) -or !(Test-Path (Join-Path $oldStartup 'old-hoja.lnk'))){throw 'Unsafe unrelated listener handling'}
 }finally{$listener.Stop()}
 $server=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+$serverScript+'"') -PassThru
 $watcher=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+$watchScript+'"') -PassThru
 $unrelated=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+$otherScript+'"') -PassThru
 foreach($proc in @($server,$watcher,$unrelated)){$null=$proc.Handle}
 for($i=0;$i -lt 80 -and !(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue);$i++){Start-Sleep -Milliseconds 200}
 if(!(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue)){throw 'Legacy fixture listener missing'}
 $legacyHealth=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/health' -TimeoutSec 5
 if($legacyHealth.service -cne 'teacher-tools-local'){throw 'Actual legacy health identity mismatch'}
 $p=Start-Process -FilePath $setup -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Legacy migration timed out'}
 if($p.ExitCode -ne 0){throw ('Legacy migration failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw -ErrorAction SilentlyContinue))}
 if(!$server.HasExited -or !$watcher.HasExited -or $unrelated.HasExited){throw 'Wrong legacy process termination'}
 if(Test-Path $legacy){throw 'Legacy executable directory remains active'}
 $retired=@(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-retired-*')
 if($retired.Count -ne 1){throw 'Legacy backup missing or ambiguous'}
 if((Get-Content -LiteralPath (Join-Path $retired[0].FullName 'TeacherToolsLocal/ChromeProfile/teacher-data.txt') -Raw).Trim() -cne 'classroom-retained'){throw 'Legacy profile data lost'}
 if((Get-Content -LiteralPath (Join-Path $media 'video.keep') -Raw).Trim() -cne 'media-retained'){throw 'Media changed'}
 if((Test-Path (Join-Path $oldStartup 'old-hoja.lnk')) -or (Test-Path (Join-Path $oldDesktop 'old-hoja.lnk')) -or !(Test-Path (Join-Path $oldDesktop 'unrelated.lnk'))){throw 'Incorrect legacy shortcut retirement'}
 if(!(Test-Path (Join-Path $retired[0].FullName 'shortcuts-1/old-hoja.lnk'))){throw 'Legacy startup link not recoverable'}
 if(!(Test-Path (Join-Path $root 'native-replace-smoke.result'))){throw 'Native startup not confirmed'}
 $restoreResult=Join-Path $root 'native-legacy-server-restore.result'
 if(!(Test-Path -LiteralPath $restoreResult) -or (Get-Content -LiteralPath $restoreResult -Raw).Trim() -cne 'PASS five legacy server files exact restore and readback'){throw 'Legacy server restore evidence missing'}
 foreach($name in $legacyFiles.Keys){
  $src=Join-Path $retired[0].FullName ('TeacherToolsLocal/'+$name)
  $dst=Join-Path $root ('local/TeacherToolsLocal/'+$name)
  if(!(Test-Path -LiteralPath $dst) -or (Get-FileHash -LiteralPath $src).Hash -cne (Get-FileHash -LiteralPath $dst).Hash){throw "Legacy server file mismatch: $name"}
 }
 $exports=@(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-preflight-*')
 if($exports.Count -ne 1){throw 'Legacy API export evidence missing or ambiguous'}
 $export=Get-Content -LiteralPath (Join-Path $exports[0].FullName 'server-files.json') -Raw -Encoding UTF8|ConvertFrom-Json
 foreach($name in $legacyFiles.Keys){
  $src=Join-Path $retired[0].FullName ('TeacherToolsLocal/'+$name)
  if($export.files.$name -cne [Convert]::ToBase64String([IO.File]::ReadAllBytes($src))){throw "Legacy HTTP export mismatch: $name"}
 }
 Write-Host 'PASS Phase 8B actual legacy PowerShell API export, five-file native restore and exact hashes preserved after board startup'
 Write-Host 'PASS no-argument legacy retirement, verified process ownership, unrelated listener refusal, shortcut and profile backup, media preserved and native startup'
}finally{
 Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK -ErrorAction SilentlyContinue
 foreach($proc in @($server,$watcher,$unrelated)){if($proc){if(!$proc.HasExited){$proc.Kill();$proc.WaitForExit()};$proc.Dispose()}}
}

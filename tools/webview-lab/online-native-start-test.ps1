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
$missing='\\.\DISPLAY999'
[IO.File]::WriteAllText($displayFile,$missing,[Text.UTF8Encoding]::new($false))
Invoke-Setup wallpaper 0
if((Get-Content -LiteralPath $displayFile -Raw).Trim() -cne $missing){throw 'Missing monitor preference overwritten during setup startup'}
[IO.File]::WriteAllText($displayFile,$display,[Text.UTF8Encoding]::new($false))
Write-Host 'PASS missing monitor preference preserved during actual Setup startup'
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
 $openReceipt=Join-Path $root 'native-open-existing.result'
 Remove-Item -LiteralPath $openReceipt -ErrorAction SilentlyContinue
 $again=Start-Process -FilePath $installed -ArgumentList '--start' -PassThru
 try{if(!$again.WaitForExit(10000) -or $again.ExitCode -ne 0){throw 'Duplicate installed launch did not signal existing board'}}finally{if(!$again.HasExited){$again.Kill();$again.WaitForExit()};$again.Dispose()}
 for($i=0;$i -lt 35 -and !(Test-Path -LiteralPath $openReceipt);$i++){Start-Sleep -Milliseconds 200}
 if((Get-Content -LiteralPath $openReceipt -Raw).Trim() -cne "PASS restored existing board $boardPid"){throw 'Duplicate launch ownership/readback'}
 if([int](Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw) -ne $serverPid){throw 'Duplicate launch replaced server'}
 $headers=@{'Sec-Fetch-Site'='same-origin';'Origin'='http://127.0.0.1:17439'}
 $update=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/update/status' -Headers $headers -TimeoutSec 5
 if(!$update.startupSupported -or !$update.autoStartup -or !$update.manualSupported -or $update.manualQueued){throw 'Native update status contract'}
 $headers['X-TT-Update-Token']=$update.token
 $off=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/update/auto/off' -Method Post -Headers $headers -TimeoutSec 5
 if($off.autoStartup -or (Get-Content -LiteralPath (Join-Path $root 'native-auto-update.txt') -Raw) -cne 'off'){throw 'Native update preference off'}
 $headers['X-TT-Update-Token']=$off.token
 $queued=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/update/apply' -Method Post -Headers $headers -TimeoutSec 5
 $once=Join-Path $root 'native-manual-update.once'
 if(!$queued.manualQueued -or $queued.autoStartup -or (Get-Content -LiteralPath $once -Raw) -cne 'once'){throw 'Manual update request not queued'}
 try{
  Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/update/apply' -Method Post -Headers $headers -TimeoutSec 5|Out-Null
  throw 'Manual update token replay accepted'
 }catch{if(!$_.Exception.Response -or [int]$_.Exception.Response.StatusCode -ne 403){throw}}
 if([int](Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw) -ne $serverPid){throw 'Manual request restarted running board'}
 Remove-Item -LiteralPath $once
 $headers['X-TT-Update-Token']=$queued.token
 $on=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/update/auto/on' -Method Post -Headers $headers -TimeoutSec 5
 if(!$on.autoStartup -or (Get-Content -LiteralPath (Join-Path $root 'native-auto-update.txt') -Raw) -cne 'on'){throw 'Native update preference on'}
 # The settings endpoint can request confirmation, never deletion or shutdown.
 $privacy=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/privacy/status' -Headers $headers -TimeoutSec 5
 if(!$privacy.supported -or $privacy.queued){throw 'Privacy status contract'}
 $headers['X-TT-Privacy-Token']=$privacy.token
 $requested=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/privacy/request' -Method Post -Headers $headers -TimeoutSec 5
 $request=Join-Path $root 'native-privacy-reset.request'
 if(!$requested.queued -or (Get-Content -LiteralPath $request -Raw) -cne 'confirm' -or (Test-Path -LiteralPath (Join-Path $root 'native-privacy-reset.pending'))){throw 'Privacy confirmation request contract'}
 try{
  Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/privacy/cancel' -Method Post -Headers $headers -TimeoutSec 5|Out-Null
  throw 'Privacy token replay accepted'
 }catch{if(!$_.Exception.Response -or [int]$_.Exception.Response.StatusCode -ne 403){throw}}
 if([int](Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw) -ne $serverPid -or !(Test-Path -LiteralPath $keep)){throw 'Privacy request altered active installation'}
 $headers['X-TT-Privacy-Token']=$requested.token
 $cancelled=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/privacy/cancel' -Method Post -Headers $headers -TimeoutSec 5
 if($cancelled.queued -or (Test-Path -LiteralPath $request)){throw 'Privacy confirmation cancellation failed'}
 Write-Host 'PASS Phase 8B privacy settings request/cancel, replay refusal, no deletion or restart'
 Write-Host 'PASS installed duplicate launch preserves board/server and native update startup toggle'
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
 if($line -notmatch ('^PASS restarted board '+$boardPid+' -> [0-9]+; same server '+$serverPid+'$')){throw "Wrong browser restart evidence: $line"}
 Write-Host ('PASS Phase 8B actual owned WebView2 process crash and recovery: '+$line)
}finally{
 Remove-Item Env:HOJA_CI_BROWSER_CRASH -ErrorAction SilentlyContinue
 if($crashSetup){if(!$crashSetup.HasExited){$crashSetup.Kill();$crashSetup.WaitForExit()};$crashSetup.Dispose()}
}
# A current package missing a migration component must still be rejected.
$manifestFile=Join-Path $Package 'manifest.json'
$originalManifest=[IO.File]::ReadAllBytes($manifestFile)
try{
 $invalid=Get-Content -LiteralPath $manifestFile -Raw|ConvertFrom-Json
 $invalid.files=@($invalid.files|Where-Object {$_.path -cne 'bin/HOJA-Migration.exe'})
 [IO.File]::WriteAllText($manifestFile,($invalid|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
 Invoke-Setup window 1
 if((Get-FileHash -LiteralPath (Join-Path $root 'manifest.json')).Hash -cne (Get-FileHash -InputStream ([IO.MemoryStream]::new($originalManifest))).Hash){throw 'Rejected current package changed installed manifest'}
}finally{[IO.File]::WriteAllBytes($manifestFile,$originalManifest)}
Write-Host 'PASS current package still requires migration helper inventory'
# A different build identity must not create a second installation or replace data.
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
# Reproduce the reported old installed manifest, not a merely different SHA:
# these three files did not exist before the migration feature was added.
$later=@('bin/HOJA-Migration.exe','bin/HOJA-Legacy-Export.exe','bin/migration-transfer.js')
$prior.files=@($prior.files|Where-Object {$later -cnotcontains $_.path})
foreach($rel in $later){Remove-Item -LiteralPath (Join-Path $root $rel) -Force}
[IO.File]::WriteAllText($oldManifestPath,($prior|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
$oldHash=$entry.sha256
# Old inventories still cannot omit a foundational component.
$validOld=[IO.File]::ReadAllBytes($oldManifestPath)
try{
 $invalid=Get-Content -LiteralPath $oldManifestPath -Raw|ConvertFrom-Json
 $invalid.files=@($invalid.files|Where-Object {$_.path -cne 'bin/HOJA-Native-Server.exe'})
 [IO.File]::WriteAllText($oldManifestPath,($invalid|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
 $bad=Start-Process -FilePath $setup -ArgumentList '--ci-replace-beta' -PassThru
 try{if(!$bad.WaitForExit(30000)){$bad.Kill();throw 'Invalid prior inventory timeout'};if($bad.ExitCode -ne 1){throw 'Invalid prior inventory accepted'}}finally{$bad.Dispose()}
 if(!(Test-Path -LiteralPath $keep)){throw 'Rejected prior inventory lost data'}
}finally{[IO.File]::WriteAllBytes($oldManifestPath,$validOld)}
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
foreach($rel in $later){
 if(Test-Path -LiteralPath (Join-Path $backup $rel)){throw 'Old backup gained migration assets'}
 if((Get-FileHash -LiteralPath (Join-Path $root $rel)).Hash -cne (Get-FileHash -LiteralPath (Join-Path $Package ('payload/'+$rel))).Hash){throw 'New migration component mismatch'}
}
Write-Host 'PASS Phase 8B older installed inventory without migration assets upgraded with original backup and exact new helpers'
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

# Phase 8B: disposable active-profile privacy reset, with an actual signed
# installed inventory. External media and old recovery copies remain intact.
$runtime=Join-Path $root 'local/TeacherToolsLocal'
$resetFiles=@('school.json','seating.json','coins.log','notice.log','weather-place.json','photos.txt','display.txt','display-identity.txt','share-input.json')
foreach($name in $resetFiles){[IO.File]::WriteAllText((Join-Path $runtime $name),'synthetic reset marker')}
$book=Join-Path $runtime 'book-reader-profile'
$media=Join-Path $root 'local/TeacherToolsMedia'
$legacyKeep=Join-Path $legacy 'keep.txt'
foreach($dir in @($book,$media)){New-Item -ItemType Directory -Path $dir -Force|Out-Null}
[IO.File]::WriteAllText((Join-Path $book 'cookie.fixture'),'synthetic cookie')
[IO.File]::WriteAllText((Join-Path $media 'keep.mp4'),'synthetic preserved media')
$beforeReceipt=(Get-FileHash -LiteralPath $receipt).Hash
# A junction pointing outside the target must block the whole operation,
# leaving even the first listed personal file unchanged.
$junction=Join-Path $book 'outside-link'
New-Item -ItemType Junction -Path $junction -Target $legacy|Out-Null
try{
 $p=Start-Process -FilePath $installed -ArgumentList '--ci-privacy-reset' -PassThru
 try{if(!$p.WaitForExit(60000)){$p.Kill();throw 'Reset junction rejection timeout'};if($p.ExitCode -ne 1){throw 'Reset accepted linked directory'}}finally{$p.Dispose()}
 foreach($name in $resetFiles){if((Get-Content -LiteralPath (Join-Path $runtime $name) -Raw) -cne 'synthetic reset marker'){throw 'Reset preflight modified data'}}
 if(Test-Path -LiteralPath (Join-Path $root 'native-privacy-reset.pending')){throw 'Failed preflight created reset marker'}
 if((Get-Content -LiteralPath $legacyKeep -Raw).Trim() -cne 'untouched'){throw 'Reset touched outside directory'}
}finally{cmd.exe /d /c rmdir "$junction";if($LASTEXITCODE -ne 0){throw 'Cannot remove disposable junction'}}
# Actual abrupt termination after first successful deletion; the fixed
# pending marker must survive and the next installed launch must resume.
$env:HOJA_CI_RESET_FAIL='kill-after-first-delete'
try{
 $p=Start-Process -FilePath $installed -ArgumentList '--ci-privacy-reset' -PassThru
 try{if(!$p.WaitForExit(120000)){$p.Kill();throw 'Interrupted reset timeout'};if($p.ExitCode -eq 0){throw 'Reset fault not reached'}}finally{$p.Dispose()}
}finally{Remove-Item Env:HOJA_CI_RESET_FAIL -ErrorAction SilentlyContinue}
if((Get-Content -LiteralPath (Join-Path $root 'native-privacy-reset.pending') -Raw) -cne 'HOJA scoped active reset v1'){throw 'Durable reset marker missing'}
$p=Start-Process -FilePath $installed -ArgumentList '--ci-privacy-reset' -PassThru
try{if(!$p.WaitForExit(120000)){$p.Kill();throw 'Scoped reset resume timeout'};if($p.ExitCode -ne 0){throw ('Scoped reset resume failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-start-smoke.result') -Raw))}}finally{$p.Dispose()}
if(Test-Path -LiteralPath (Join-Path $root 'native-privacy-reset.pending')){throw 'Completed reset marker remains'}
Write-Host 'PASS Phase 8B interrupted reset resumes using durable fixed marker'
foreach($name in $resetFiles){if(Test-Path -LiteralPath (Join-Path $runtime $name)){throw 'Reset data remains'}}
foreach($dir in @($book,(Join-Path $root 'native-profile'))){if(Test-Path -LiteralPath $dir){throw 'Reset profile remains'}}
if((Get-FileHash -LiteralPath $receipt).Hash -cne $beforeReceipt -or (Get-Content -LiteralPath (Join-Path $media 'keep.mp4') -Raw) -cne 'synthetic preserved media' -or (Get-Content -LiteralPath $legacyKeep -Raw).Trim() -cne 'untouched'){throw 'Scoped reset altered protected data'}
if((Get-Content -LiteralPath (Join-Path $root 'native-privacy-reset.result') -Raw) -cne 'PASS scoped active-profile reset; signed inventory preserved'){throw 'Reset receipt missing'}
Write-Host 'PASS Phase 8B scoped privacy reset with junction refusal, exact signed inventory and external media preserved'

# Reopen the actual installed board after reset, using the same signed inventory.
$probe=Join-Path $root 'update-profile-probe'
$reopen=Join-Path $root 'native-privacy-reopen.result'
Remove-Item -LiteralPath $reopen -Force -ErrorAction SilentlyContinue
[IO.File]::WriteAllText($probe,'empty',[Text.UTF8Encoding]::new($false))
try{
 $p=Start-Process -FilePath $installed -ArgumentList '--ci-installed window' -PassThru
 try{if(!$p.WaitForExit(120000)){$p.Kill();throw 'Post-reset reopen timeout'};if($p.ExitCode -ne 0){throw ('Post-reset reopen failed: '+(Get-Content -LiteralPath (Join-Path $root 'native-launch.result') -Raw -ErrorAction SilentlyContinue))}}finally{$p.Dispose()}
 if((Get-Content -LiteralPath $reopen -Raw) -cne 'PASS real dashboard fresh memo and first-run school setup'){throw 'Post-reset dashboard evidence'}
 if((Get-Content -LiteralPath (Join-Path $root 'native-current-version.result') -Raw).Trim() -cne '1.66.44'){throw 'Reset reopen changed verified release'}
 if((Get-FileHash -LiteralPath $receipt).Hash -cne $beforeReceipt){throw 'Reset reopen changed signed receipt'}
 foreach($name in @('school.json','seating.json','coins.log','notice.log')){if(Test-Path -LiteralPath (Join-Path $runtime $name)){throw 'Previous classroom data reappeared'}}
 if(!(Test-Path -LiteralPath (Join-Path $root 'native-profile') -PathType Container)){throw 'Fresh browser profile missing'}
 Write-Host 'PASS Phase 8B post-reset actual signed board reopen, clean memo and school onboarding'
}finally{Remove-Item -LiteralPath $probe -Force -ErrorAction SilentlyContinue}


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
# Both browser profiles exist; the saved browser selection is authoritative.
Set-Content -LiteralPath (Join-Path $legacy 'browser.txt') 'chrome' -Encoding ASCII
$selectedProfile=Join-Path $legacy 'ChromeProfile/Default'
$otherProfile=Join-Path $legacy 'EdgeProfile/Default'
foreach($folder in @('Local Storage/leveldb','IndexedDB/http_127.0.0.1_17439.indexeddb.leveldb','IndexedDB/http_127.0.0.1_17439.indexeddb.blob','IndexedDB/https_other.example_0.indexeddb.leveldb','Network')){
 New-Item -ItemType Directory -Path (Join-Path $selectedProfile $folder) -Force|Out-Null
 Set-Content -LiteralPath (Join-Path (Join-Path $selectedProfile $folder) 'fixture.txt') $folder -Encoding ASCII
}
New-Item -ItemType Directory -Path (Join-Path $otherProfile 'Local Storage') -Force|Out-Null
Set-Content -LiteralPath (Join-Path $otherProfile 'Local Storage/other.txt') 'other-browser' -Encoding ASCII
Set-Content -LiteralPath (Join-Path $selectedProfile 'Cookies') 'must-not-copy' -Encoding ASCII
# Disposable display preference and photo path: retain the former, never auto-grant the latter.
$legacyMonitor='\\.\DISPLAY999'
[IO.File]::WriteAllText((Join-Path $legacy 'display.txt'),$legacyMonitor,[Text.UTF8Encoding]::new($false))
[IO.File]::WriteAllText((Join-Path $legacy 'photos.txt'),(Join-Path $legacy 'private-photo-fixture'),[Text.UTF8Encoding]::new($false))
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
 # Missing/ambiguous browser selection must fail before backup or shutdown.
 $pin=Join-Path $legacy 'browser.txt'
 $pinBytes=[IO.File]::ReadAllBytes($pin)
 try{
  foreach($case in @('ambiguous','invalid-pin')){
   if($case -eq 'ambiguous'){[IO.File]::Delete($pin)}else{[IO.File]::WriteAllText($pin,'unknown')}
   $p=Start-Process -FilePath $setup -PassThru
   try{if(!$p.WaitForExit(30000)){$p.Kill();throw 'Browser preflight timeout'};if($p.ExitCode -ne 1){throw 'Unsafe browser selection accepted'}}finally{$p.Dispose();$p=$null}
   if($server.HasExited -or $watcher.HasExited -or $unrelated.HasExited -or !(Test-Path -LiteralPath $legacy) -or !(Test-Path -LiteralPath (Join-Path $oldStartup 'old-hoja.lnk')) -or (Test-Path -LiteralPath $root)){throw 'Browser preflight touched old installation'}
   if(@(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-retired-*').Count -ne 0 -or @(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-preflight-*').Count -ne 0){throw 'Browser preflight created migration artifacts'}
   foreach($name in $legacyFiles.Keys){if([IO.File]::ReadAllText((Join-Path $legacy $name)) -cne $legacyFiles[$name]){throw 'Browser preflight altered data'}}
   Write-Host "PASS Phase 8B $case browser preflight refuses without stopping legacy"
  }
 }finally{[IO.File]::WriteAllBytes($pin,$pinBytes)}
 # Read-only storage preflight must reject a linked selected browser folder
 # before exporting server data or stopping even the dedicated legacy process.
 $migrationLink=Join-Path $selectedProfile 'Local Storage/linked-outside'
 New-Item -ItemType Junction -Path $migrationLink -Target $media|Out-Null
 try{
  $p=Start-Process -FilePath $setup -PassThru
  try{if(!$p.WaitForExit(30000)){$p.Kill();throw 'Linked storage preflight timeout'};if($p.ExitCode -ne 1){throw 'Linked storage accepted'}}finally{$p.Dispose();$p=$null}
  if($server.HasExited -or $watcher.HasExited -or $unrelated.HasExited -or !(Test-Path -LiteralPath $legacy) -or !(Test-Path -LiteralPath (Join-Path $oldStartup 'old-hoja.lnk')) -or (Test-Path -LiteralPath $root)){throw 'Storage preflight touched legacy installation'}
  if(@(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-retired-*').Count -ne 0 -or @(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-preflight-*').Count -ne 0){throw 'Storage preflight created migration artifacts'}
  if((Get-Content -LiteralPath (Join-Path $media 'video.keep') -Raw).Trim() -cne 'media-retained'){throw 'Linked storage touched external media'}
  Write-Host 'PASS Phase 8B linked browser storage refused before retirement'
 }finally{cmd.exe /d /c rmdir "$migrationLink";if($LASTEXITCODE -ne 0){throw 'Cannot remove disposable migration junction'}}
 # A populated native installation or recovery backup must not be overwritten.
 $legacyHashes=@{}
 foreach($name in $legacyFiles.Keys){$legacyHashes[$name]=(Get-FileHash -LiteralPath (Join-Path $legacy $name)).Hash}
 foreach($conflict in @($root,(Join-Path $parent 'previous-beta-backup'))){
  New-Item -ItemType Directory -Path $conflict|Out-Null
  $sentinel=Join-Path $conflict 'native-classroom.keep'
  [IO.File]::WriteAllText($sentinel,'native-classroom-retained',$legacyUtf8)
  $sentinelHash=(Get-FileHash -LiteralPath $sentinel).Hash
  try{
   $p=Start-Process -FilePath $setup -PassThru
   if(!$p.WaitForExit(30000)){$p.Kill();throw 'Migration conflict rejection timeout'}
   if($p.ExitCode -ne 1){throw 'Native installation conflict accepted'}
   if($server.HasExited -or $watcher.HasExited -or $unrelated.HasExited){throw 'Migration conflict stopped existing processes'}
   if((Get-FileHash -LiteralPath $sentinel).Hash -cne $sentinelHash){throw 'Native classroom conflict data changed'}
   foreach($name in $legacyFiles.Keys){if((Get-FileHash -LiteralPath (Join-Path $legacy $name)).Hash -cne $legacyHashes[$name]){throw "Legacy conflict data changed: $name"}}
   if(!(Test-Path -LiteralPath (Join-Path $oldStartup 'old-hoja.lnk')) -or !(Test-Path -LiteralPath (Join-Path $oldDesktop 'old-hoja.lnk'))){throw 'Migration conflict retired existing shortcuts'}
   if(@(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-retired-*').Count -ne 0 -or @(Get-ChildItem -LiteralPath $parent -Directory -Filter 'legacy-preflight-*').Count -ne 0){throw 'Migration conflict moved or exported old installation'}
   Write-Host ('PASS Phase 8B migration conflict refuses existing '+(Split-Path $conflict -Leaf)+' without altering either installation')
  }finally{
   if($p){$p.Dispose();$p=$null}
   Remove-Item -LiteralPath $sentinel -Force
   # Setup may emit its diagnostic receipt in the disposable native fixture.
   $diagnostic=Join-Path $conflict 'native-start-smoke.result'
   if(Test-Path -LiteralPath $diagnostic){Remove-Item -LiteralPath $diagnostic -Force}
   if(@(Get-ChildItem -LiteralPath $conflict -Force).Count -ne 0){throw 'Unexpected files in migration conflict fixture'}
   [IO.Directory]::Delete($conflict)
  }
 }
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
 if((Get-Content -LiteralPath (Join-Path $root 'local/TeacherToolsLocal/display.txt') -Raw).Trim() -cne $legacyMonitor){throw 'Legacy display preference not migrated'}
 if(Test-Path -LiteralPath (Join-Path $root 'local/TeacherToolsLocal/photo-live-folder.txt')){throw 'Unexpected imported photo access grant'}
 if(!(Test-Path -LiteralPath (Join-Path $retired[0].FullName 'TeacherToolsLocal/photos.txt'))){throw 'Legacy photo preference backup lost'}
 Write-Host 'PASS Phase 9C saved unavailable monitor migrated; original photo preference preserved without automatic access grant'
 Write-Host 'PASS Phase 8B actual legacy PowerShell API export, five-file native restore and exact hashes preserved after board startup'
 $stageName=(Get-Content -LiteralPath (Join-Path $parent 'ci-legacy-browser-stage.result') -Raw).Trim()
 if($stageName -cnotmatch '^m-[a-f0-9]{32}$'){throw 'Invalid legacy browser stage marker'}
 $stage=Join-Path $parent $stageName
 if((Get-Content -LiteralPath (Join-Path $stage 'source.txt') -Raw).Trim() -cne 'chrome'){throw 'Pinned browser selection not preserved'}
 foreach($relative in @('Local Storage/leveldb/fixture.txt','IndexedDB/http_127.0.0.1_17439.indexeddb.leveldb/fixture.txt','IndexedDB/http_127.0.0.1_17439.indexeddb.blob/fixture.txt')){
  $src=Join-Path $retired[0].FullName ('TeacherToolsLocal/ChromeProfile/Default/'+$relative)
  $dst=Join-Path $stage ('Default/'+$relative)
  if(!(Test-Path -LiteralPath $dst) -or (Get-FileHash -LiteralPath $src).Hash -cne (Get-FileHash -LiteralPath $dst).Hash){throw "Browser stage byte mismatch: $relative"}
 }
 foreach($relative in @('Default/Network','Default/Cookies','Default/IndexedDB/https_other.example_0.indexeddb.leveldb','Default/Local Storage/other.txt')){
  if(Test-Path -LiteralPath (Join-Path $stage $relative)){throw "Unexpected staged storage: $relative"}
 }
 Write-Host 'PASS Phase 8B native legacy browser staging: pinned source, exact storage bytes, cookies and unrelated IndexedDB excluded'
 Write-Host 'PASS no-argument legacy retirement, verified process ownership, unrelated listener refusal, shortcut and profile backup, media preserved and native startup'
}finally{
 Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK -ErrorAction SilentlyContinue
 foreach($proc in @($server,$watcher,$unrelated)){if($proc){if(!$proc.HasExited){$proc.Kill();$proc.WaitForExit()};$proc.Dispose()}}
}


# Independent failed migration: do not modify the successful test's backup.
$sourceLegacy=Join-Path $retired[0].FullName 'TeacherToolsLocal'
$env:LOCALAPPDATA=Join-Path $env:RUNNER_TEMP ('native-rollback-'+[guid]::NewGuid().ToString('N'))
$parent=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative'
$root=Join-Path $parent 'hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
$legacy=Join-Path $env:LOCALAPPDATA 'TeacherToolsLocal'
$oldDesktop=Join-Path $parent 'legacy-test-desktop'
$oldStartup=Join-Path $parent 'legacy-test-startup'
New-Item -ItemType Directory -Path $env:LOCALAPPDATA,$oldDesktop,$oldStartup -Force|Out-Null
Copy-Item -LiteralPath $sourceLegacy -Destination $legacy -Recurse
$hashes=@{}
foreach($name in $legacyFiles.Keys){$hashes[$name]=(Get-FileHash -LiteralPath (Join-Path $legacy $name)).Hash}
$profileKeep=Join-Path $legacy 'ChromeProfile/teacher-data.txt'
$profileHash=(Get-FileHash -LiteralPath $profileKeep).Hash
foreach($folder in @($oldDesktop,$oldStartup)){
 $link=$shell.CreateShortcut((Join-Path $folder 'old-hoja.lnk'))
 $link.TargetPath=Join-Path $env:SystemRoot 'System32/wscript.exe'
 $link.Arguments='"'+(Join-Path $legacy 'launch-hidden.vbs')+'"'
 $link.Save()
}
$server=$null;$p=$null
$env:HOJA_CI_SETUP_DOUBLECLICK='true'
$env:HOJA_CI_MIGRATION_FAIL='after-server-restore'
try{
 $server=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+(Join-Path $legacy 'server.ps1')+'"') -PassThru
 $null=$server.Handle
 for($i=0;$i -lt 80 -and !(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue);$i++){if($server.HasExited){throw 'Rollback source server exited'};Start-Sleep -Milliseconds 200}
 $health=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/health' -TimeoutSec 5
 if($health.service -cne 'teacher-tools-local'){throw 'Rollback source server identity'}
 $p=Start-Process -FilePath $setup -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Migration rollback timeout'}
 if($p.ExitCode -ne 1){throw 'Injected migration failure not rejected'}
 if(Test-Path -LiteralPath $root){throw 'Failed candidate still occupies install path'}
 if(!(Test-Path -LiteralPath $legacy -PathType Container)){throw 'Legacy path not restored'}
 foreach($name in $legacyFiles.Keys){if((Get-FileHash -LiteralPath (Join-Path $legacy $name)).Hash -cne $hashes[$name]){throw "Rollback legacy data changed: $name"}}
 if((Get-FileHash -LiteralPath $profileKeep).Hash -cne $profileHash){throw 'Rollback browser profile changed'}
 foreach($folder in @($oldDesktop,$oldStartup)){if(!(Test-Path -LiteralPath (Join-Path $folder 'old-hoja.lnk'))){throw 'Legacy shortcut not restored'}}
 $archiveName=(Get-Content -LiteralPath (Join-Path $parent 'ci-legacy-rollback.result') -Raw).Trim()
 if($archiveName -cnotmatch '^failed-migration-[a-f0-9]{32}$'){throw 'Invalid failed migration receipt'}
 $archive=Join-Path $parent $archiveName
 if((Get-Content -LiteralPath (Join-Path $archive 'native-legacy-server-restore.result') -Raw).Trim() -cne 'PASS five legacy server files exact restore and readback'){throw 'Failure injection did not reach verified restore'}
 foreach($name in $legacyFiles.Keys){if((Get-FileHash -LiteralPath (Join-Path $archive ('local/TeacherToolsLocal/'+$name))).Hash -cne $hashes[$name]){throw "Archived candidate data mismatch: $name"}}
 if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'Migration rollback left listener active'}
 if(Test-Path -LiteralPath (Join-Path $archive 'shortcut-test/desktop/호자보드 WebView2.lnk')){throw 'Failed candidate published shortcut'}
 Write-Host 'PASS Phase 8B failure after server restore: old directory and shortcuts restored, native candidate archived, both data copies preserved'
}finally{
 Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK,Env:HOJA_CI_MIGRATION_FAIL -ErrorAction SilentlyContinue
 if($p){$p.Dispose()}
 if($server){if(!$server.HasExited){$server.Kill();$server.WaitForExit()};$server.Dispose()}
}


# Abrupt installer process exit bypasses all managed finally blocks.
# Reopen Setup to recover the durable journal, without a new migration.
$env:HOJA_CI_SETUP_DOUBLECLICK='true'
$env:HOJA_CI_MIGRATION_FAIL='kill-after-retirement'
$server=$null;$p=$null
try{
 $server=Start-Process -FilePath $ps -ArgumentList ('-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "'+(Join-Path $legacy 'server.ps1')+'"') -PassThru
 $null=$server.Handle
 for($i=0;$i -lt 80 -and !(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue);$i++){if($server.HasExited){throw 'Interrupted migration source server exited'};Start-Sleep -Milliseconds 200}
 $health=Invoke-RestMethod -Uri 'http://127.0.0.1:17439/health' -TimeoutSec 5
 if($health.service -cne 'teacher-tools-local'){throw 'Interrupted source identity'}
 $p=Start-Process -FilePath $setup -PassThru
 if(!$p.WaitForExit(120000)){$p.Kill();throw 'Interrupted migration fixture timeout'}
 if($p.ExitCode -eq 0 -or (Test-Path -LiteralPath $legacy)){throw 'Installer did not stop after retirement'}
 $journal=Join-Path $parent 'legacy-retirement.pending.json'
 if(!(Test-Path -LiteralPath $journal)){throw 'Durable retirement journal missing'}
 $pending=Get-Content -LiteralPath $journal -Raw -Encoding UTF8|ConvertFrom-Json
 if($pending.committed -or !(Test-Path -LiteralPath $pending.backup)){throw 'Interrupted backup missing'}
 $p.Dispose();$p=$null
 Remove-Item Env:HOJA_CI_MIGRATION_FAIL -ErrorAction SilentlyContinue
 $p=Start-Process -FilePath $setup -PassThru
 if(!$p.WaitForExit(30000)){$p.Kill();throw 'Interrupted migration recovery timeout'}
 if($p.ExitCode -ne 0 -or (Test-Path -LiteralPath $journal) -or (Test-Path -LiteralPath $root) -or !(Test-Path -LiteralPath $legacy)){throw 'Interrupted migration recovery failed'}
 foreach($name in $legacyFiles.Keys){if((Get-FileHash -LiteralPath (Join-Path $legacy $name)).Hash -cne $hashes[$name]){throw "Interrupted recovery data changed: $name"}}
 if((Get-FileHash -LiteralPath $profileKeep).Hash -cne $profileHash){throw 'Interrupted recovery profile changed'}
 foreach($folder in @($oldDesktop,$oldStartup)){if(!(Test-Path -LiteralPath (Join-Path $folder 'old-hoja.lnk'))){throw 'Interrupted recovery shortcut missing'}}
 Write-Host 'PASS Phase 8B actual installer termination after retirement and next-launch durable journal recovery'
}finally{
 Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK,Env:HOJA_CI_MIGRATION_FAIL -ErrorAction SilentlyContinue
 if($p){$p.Dispose()}
 if($server){if(!$server.HasExited){$server.Kill();$server.WaitForExit()};$server.Dispose()}
}

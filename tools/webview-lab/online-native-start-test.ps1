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
# A current package missing a foundational component must be rejected.
$manifestFile=Join-Path $Package 'manifest.json'
$originalManifest=[IO.File]::ReadAllBytes($manifestFile)
try{
 $invalid=Get-Content -LiteralPath $manifestFile -Raw|ConvertFrom-Json
 $invalid.files=@($invalid.files|Where-Object {$_.path -cne 'bin/HOJA-Native-Server.exe'})
 [IO.File]::WriteAllText($manifestFile,($invalid|ConvertTo-Json -Depth 6),[Text.UTF8Encoding]::new($false))
 Invoke-Setup window 1
 if((Get-FileHash -LiteralPath (Join-Path $root 'manifest.json')).Hash -cne (Get-FileHash -InputStream ([IO.MemoryStream]::new($originalManifest))).Hash){throw 'Rejected current package changed installed manifest'}
}finally{[IO.File]::WriteAllBytes($manifestFile,$originalManifest)}
Write-Host 'PASS current package requires native server inventory'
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
# Simulate a verified earlier WebView2 baseline containing retired helpers.
$later=@('bin/HOJA-Migration.exe','bin/HOJA-Legacy-Export.exe','bin/migration-transfer.js')
foreach($rel in $later){
 $file=Join-Path $root $rel
 if(Test-Path -LiteralPath $file){throw 'Retired helper in new installation'}
 [IO.File]::WriteAllText($file,'disposable prior native payload')
 $prior.files=@($prior.files)+[pscustomobject]@{path=$rel;bytes=(Get-Item -LiteralPath $file).Length;sha256=(Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()}
}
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
 if(!(Test-Path -LiteralPath (Join-Path $backup $rel))){throw 'Old native backup lost its original helper payload'}
 if(Test-Path -LiteralPath (Join-Path $root $rel)){throw 'Retired helper carried into new native installation'}
}
Write-Host 'PASS prior WebView2 upgraded with data preserved; helpers omitted from new installation'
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


# Native-only fresh install; a populated outside folder must remain untouched.
$env:LOCALAPPDATA=Join-Path $env:RUNNER_TEMP ('native-start-'+[guid]::NewGuid().ToString('N'))
$parent=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative'
$outside=Join-Path $env:LOCALAPPDATA 'TeacherToolsLocal'
$root=Join-Path $parent 'hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
New-Item -ItemType Directory -Path $outside -Force|Out-Null
foreach($name in @('runtime.ps1','dashboard.html','release.json','launch-hidden.vbs')){Set-Content -LiteralPath (Join-Path $outside $name) 'untouched fixture'}
$before=@{};Get-ChildItem -LiteralPath $outside -File|ForEach-Object{$before[$_.Name]=(Get-FileHash -LiteralPath $_.FullName).Hash}
$env:HOJA_CI_SETUP_DOUBLECLICK='true'
try{
 $p=Start-Process -FilePath $setup -PassThru
 try{if(!$p.WaitForExit(120000)){$p.Kill();throw 'Native-only double-click timeout'};if($p.ExitCode -ne 0){throw 'Native-only double-click failed'}}finally{$p.Dispose()}
 if(!(Test-Path -LiteralPath (Join-Path $root 'native-replace-smoke.result'))){throw 'Native-only startup receipt missing'}
 foreach($name in $before.Keys){if((Get-FileHash -LiteralPath (Join-Path $outside $name)).Hash -cne $before[$name]){throw 'Outside data changed'}}
 if(@(Get-ChildItem -LiteralPath $outside -File).Count -ne $before.Count){throw 'Outside directory altered'}
 foreach($rel in @('bin/HOJA-Migration.exe','bin/HOJA-Legacy-Export.exe','bin/migration-transfer.js')){if(Test-Path -LiteralPath (Join-Path $root $rel)){throw 'Retired helper installed'}}
 Write-Host 'PASS native-only setup ignores outside folder and does not install retired helpers'
}finally{Remove-Item Env:HOJA_CI_SETUP_DOUBLECLICK -ErrorAction SilentlyContinue}

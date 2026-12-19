# Synthetic field trial only; no install, no ADB command, no production profile.
[CmdletBinding()]
param([Parameter(Mandatory=$true)][ValidateSet('Prepare','Run')][string]$Stage,
 [string]$TrialRoot,[ValidateSet('window','wallpaper')][string]$Mode='window',
 [switch]$PhoneImportConfirmed)
$ErrorActionPreference='Stop'
$kit=Split-Path -Parent $PSCommandPath
$base=Join-Path $kit 'payload'
$manifest=Join-Path $kit 'field-inventory.json'
$meta=Get-Content -LiteralPath $manifest -Raw|ConvertFrom-Json
if($meta.kind -cne 'isolated-field-test-NOT-RELEASE' -or $meta.publishReady -ne $false -or !$meta.dualTrial){throw 'Not a dual trial kit'}
$manifestHash=(Get-FileHash -LiteralPath $manifest -Algorithm SHA256).Hash.ToLowerInvariant()
function Plain([string]$path){$i=Get-Item -LiteralPath $path -Force;if($i.Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Linked path refused'};return $i}
function MatchFile($file,$entry){
 if($file.PSIsContainer -or $file.Length -ne $entry.bytes -or (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant() -cne $entry.sha256){throw 'Kit hash mismatch'}
}
$seen=@{}
foreach($f in $meta.files){
 if($f.path -cnotmatch '^[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*$' -or $f.path.Split('/') -contains '..' -or $seen.ContainsKey($f.path)){throw 'Invalid inventory'}
 $seen[$f.path]=$true;MatchFile (Plain (Join-Path $base $f.path)) $f
}
if(@(Get-ChildItem -LiteralPath $base -Recurse -File -Force).Count -ne $seen.Count){throw 'Unexpected payload'}
$native=($meta.nativePairing -eq $true)
if($native){
 # P4 (R2): pairing runs inside the launcher; no loose executable or Python helper.
 if(@($meta.dualFiles).Count -ne 0 -or (Test-Path -LiteralPath (Join-Path $kit 'hoja-board-dual-provision.exe')) -or (Test-Path -LiteralPath (Join-Path $kit 'provision_pair_local.py'))){throw 'Native-pair kit must not carry loose pairing components'}
}else{
foreach($f in $meta.dualFiles){
 if($f.path -cnotmatch '^(hoja-board-dual-provision.exe|provision_pair_local.py)$'){throw 'Invalid dual component'}
 MatchFile (Plain (Join-Path $kit $f.path)) $f
}
if(@($meta.dualFiles).Count -ne 2){throw 'Missing dual components'}
}
$temp=(Plain ([IO.Path]::GetTempPath())).FullName.TrimEnd('\')
$sid=[Security.Principal.WindowsIdentity]::GetCurrent().User
function PrivateDirectory([string]$path){
 $acl=New-Object Security.AccessControl.DirectorySecurity
 $acl.SetOwner($sid);$acl.SetAccessRuleProtection($true,$false)
 $rule=New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','ContainerInherit,ObjectInherit','None','Allow')
 $acl.AddAccessRule($rule)
 # Creation with restrictive ACL in one operation (Windows PowerShell 5.1).
 if($PSVersionTable.PSEdition -eq 'Core'){
  [IO.FileSystemAclExtensions]::CreateDirectory($acl,$path)|Out-Null
 }else{[IO.Directory]::CreateDirectory($path,$acl)|Out-Null}
}
function CheckPrivate([string]$path){
 $i=Plain $path
 $acl=Get-Acl -LiteralPath $i.FullName
 if($acl.GetOwner([Security.Principal.SecurityIdentifier]).Value -ne $sid.Value){throw 'Trial owner mismatch'}
 foreach($ace in $acl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])){
  if($ace.AccessControlType -eq 'Allow' -and $ace.IdentityReference.Value -ne $sid.Value){throw 'Trial path not private'}
 }
}
if($Stage -eq 'Prepare'){
 if($TrialRoot -or $PhoneImportConfirmed){throw 'Prepare creates a fresh root only'}
 $root=Join-Path $temp ('hoja-webview-lab-'+[Guid]::NewGuid().ToString('N'))
 PrivateDirectory $root;CheckPrivate $root
 Copy-Item -LiteralPath (Join-Path $base 'bin'),(Join-Path $base 'local') -Destination $root -Recurse
 # Fresh synthetic school only, never on Run/Pair or an installed profile.
 # Z00/0000000 are dummy values, not a real NEIS institution. No provider flag
 # or network permission is enabled. Use CreateNew so nothing is overwritten.
 $schoolPath=Join-Path $root 'local/TeacherToolsLocal/school.json'
 # Copy-Item on an elevated runner may assign the Administrators owner to
 # copied child folders. Do not accept that owner or weaken CheckPrivate.
 # Normalize only these freshly copied directories beneath our new private root.
 foreach($dir in @((Join-Path $root 'local'),(Join-Path $root 'local/TeacherToolsLocal'))){
  $item=Plain $dir
  if(!$item.PSIsContainer){throw 'Expected fresh school directory'}
  $acl=New-Object Security.AccessControl.DirectorySecurity
  $acl.SetOwner($sid);$acl.SetAccessRuleProtection($true,$false)
  $acl.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','ContainerInherit,ObjectInherit','None','Allow')))
  Set-Acl -LiteralPath $dir -AclObject $acl
  CheckPrivate $dir
 }

 $schoolJson='{"office":"Z00","code":"0000000","name":"\uD638\uC790 \uC2DC\uD5D8\uD559\uAD50 (\uAC00\uC0C1)","kind":"\uCD08\uB4F1\uD559\uAD50","address":"\uD569\uC131 \uC2DC\uD5D8\uC6A9","grade":"6","cls":"1","sheet":""}'
 $bytes=[Text.Encoding]::UTF8.GetBytes($schoolJson)
 $fs=[IO.File]::Open($schoolPath,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None)
 try{$fs.Write($bytes,0,$bytes.Length);$fs.Flush($true)}finally{$fs.Dispose()}
 $schoolAcl=New-Object Security.AccessControl.FileSecurity
 $schoolAcl.SetOwner($sid);$schoolAcl.SetAccessRuleProtection($true,$false)
 $schoolAcl.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','Allow')))
 Set-Acl -LiteralPath $schoolPath -AclObject $schoolAcl
 CheckPrivate $schoolPath
 PrivateDirectory (Join-Path $root 'dual-native-profile')
 foreach($name in @('field-pilot.flag','field-online.flag','coin-write-fixture.flag','media-read-fixture.flag','media-write-fixture.flag','multigame-candidate.flag','dual-transport-trial.flag')){
  [IO.File]::WriteAllText((Join-Path $root $name),'isolated-dual-trial')
 }
 [IO.File]::WriteAllText((Join-Path $root 'dual-kit.identity'),$manifestHash)
 Write-Host "TRIAL ROOT: $root"
 Write-Host "PROFILE: $(Join-Path $root 'dual-native-profile')"
 if($native){
  Write-Host 'Prepare complete. No process started. Next: -Stage Run; pair from the tray item (code only); the board connects right after registration. Later starts: -Stage Run again (no extra switch).'
 }else{
  Write-Host "BROKER: $(Join-Path $kit 'hoja-board-dual-provision.exe')"
  Write-Host "BROKER SHA256: $(@($meta.dualFiles | Where-Object {$_.path -ceq 'hoja-board-dual-provision.exe'})[0].sha256)"
  Write-Host 'Prepare complete. No process started. Provision, import on phone, remove temporary handoff, then Run.'
 }
 return
}
if(!$TrialRoot){throw 'TrialRoot required'}
if($native -and !$meta.matchedCandidate.androidApkSha256){throw 'Android APK match pending (no CI-verified APK digest in this kit); Run refused'}
if(!$native -and !$PhoneImportConfirmed){throw 'Explicit phone import confirmation required'}
$root=[IO.Path]::GetFullPath($TrialRoot).TrimEnd('\')
if([IO.Path]::GetDirectoryName($root) -ine $temp -or [IO.Path]::GetFileName($root) -cnotmatch '^hoja-webview-lab-[a-f0-9]{32}$'){throw 'Not a prepared trial root'}
CheckPrivate $root
if((Get-Content -LiteralPath (Join-Path $root 'dual-kit.identity') -Raw) -cne $manifestHash){throw 'Kit identity mismatch'}
foreach($f in $meta.files){MatchFile (Plain (Join-Path $root $f.path)) $f}
$profile=Join-Path $root 'dual-native-profile';CheckPrivate $profile
$paired=@('board.dat','dual.dat'|Where-Object{Test-Path -LiteralPath (Join-Path $profile $_)}).Count
if($native -and $paired -eq 0){
 # First run of a native-pair kit: unpaired profile; pairing happens from the tray dialog.
 if($PhoneImportConfirmed){throw 'Profile not paired yet; omit -PhoneImportConfirmed'}
 foreach($name in @('usb.dat','intent.dat','transition.dat','forward.dat')){if(Test-Path -LiteralPath (Join-Path $profile $name)){throw 'Partial profile; inspect trial root'}}
}else{
 if($paired -ne 2){throw 'Partial profile; inspect trial root (no file is deleted)'}
 # Native code-only registration (2026-12-19): the pairing broker delivers
 # the phone's relay session over USB and writes no handoff file, so the
 # committed private profile (board.dat + dual.dat, no p5-session.json,
 # checked below) is itself the confirmation. The old handoff path keeps its
 # gate: provision kits need -PhoneImportConfirmed (above), and a handoff
 # file present is always refused. phone-import-confirmed.flag from the
 # earlier dialog is still accepted.
 if(!$native -and !$PhoneImportConfirmed -and !(Test-Path -LiteralPath (Join-Path $root 'phone-import-confirmed.flag'))){throw 'Explicit phone import confirmation required'}
 foreach($name in @('board.dat','dual.dat')){CheckPrivate (Join-Path $profile $name)}
}
if(Test-Path -LiteralPath (Join-Path $profile 'p5-session.json')){throw 'Remove temporary phone handoff after verified import'}
foreach($name in @('multigame-candidate.flag','dual-transport-trial.flag')){if((Get-Content -LiteralPath (Join-Path $root $name) -Raw) -cne 'isolated-dual-trial'){throw 'Missing trial flag'}}
foreach($name in @('usb-only-trial.flag','hockey-candidate.flag','native-launch.ready','native-read-server.ready','native-launch.stop','native-read-server.stop')){if(Test-Path -LiteralPath (Join-Path $root $name)){throw 'Conflicting flag or previous run; inspect trial root'}}
if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'Port occupied; close board normally'}
$oldLocal=$env:LOCALAPPDATA;$oldRoot=$env:HOJA_LAB_ROOT;$oldKit=$env:HOJA_KIT_DIR
$server=$null;$board=$null
function Ready($p,$file,[int]$seconds){
 $t=[Diagnostics.Stopwatch]::StartNew()
 while(!(Test-Path -LiteralPath $file)){if($p.HasExited){throw 'Owned process exited'};if($t.Elapsed.TotalSeconds -gt $seconds){throw 'Readiness timeout'};Start-Sleep -Milliseconds 200}
}
function StopOwned($p,$flag){
 if(!$p){return}
 try{if(!$p.HasExited){[IO.File]::WriteAllText((Join-Path $root $flag),'stop');if(!$p.WaitForExit(20000)){$p.Kill();$p.WaitForExit(5000)|Out-Null}}}finally{$p.Dispose()}
}
try{
 $env:LOCALAPPDATA=Join-Path $root 'local';$env:HOJA_LAB_ROOT=$root
 # Kit folder: where the approved adb.exe (platform-tools) and the internal relay input are placed.
 $env:HOJA_KIT_DIR=$kit
 $server=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Server.exe') -ArgumentList '--lab-coin-server' -WorkingDirectory $root -PassThru -NoNewWindow
 Ready $server (Join-Path $root 'native-read-server.ready') 30
 $owner=@(Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 17439 -State Listen)
 if($owner.Count -ne 1 -or $owner[0].OwningProcess -ne $server.Id -or (Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw).Trim() -ne "$($server.Id)"){throw 'Server identity mismatch'}
 $board=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList "--lab-launch $Mode" -WorkingDirectory $root -PassThru
 # Keep the process handle so ExitCode is available after a normal close.
 $null=$board.Handle
 Ready $board (Join-Path $root 'native-launch.ready') 240
 $ready=(Get-Content -LiteralPath (Join-Path $root 'native-launch.ready') -Raw).Trim().Split(' ')
 if($ready.Count -ne 3 -or $ready[0] -ne $Mode -or $ready[1] -ne "$($board.Id)"){throw 'Board identity mismatch'}
 Write-Host 'Isolated UI started; verify authenticated USB state before opening any game. UI ready is NOT transport success.'
 while(!$board.WaitForExit(250)){if($server.HasExited){throw 'Owned server exited'}}
 if($board.ExitCode -ne 0){throw 'Board exited with error'}
}finally{
 StopOwned $board 'native-launch.stop';StopOwned $server 'native-read-server.stop'
 $env:LOCALAPPDATA=$oldLocal;$env:HOJA_LAB_ROOT=$oldRoot;$env:HOJA_KIT_DIR=$oldKit
 # Owned run markers only (same as Run-USBOnly-Isolated), so a later Run can restart from the same paired profile.
 foreach($name in @('native-launch.ready','native-read-server.ready','native-launch.stop','native-read-server.stop')){$f=Join-Path $root $name;if(Test-Path -LiteralPath $f){Remove-Item -LiteralPath $f -Force}}
 Write-Host 'Trial root retained privately; stop phone, revoke scoped membership and remove trial secrets after evidence review.'
}

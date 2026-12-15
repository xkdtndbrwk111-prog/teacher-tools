# USB-only synthetic field trial. NOT RELEASE. No install, no ADB command,
# no cloud connector, no production profile. Windows PowerShell 5.1.
#   Prepare : fresh private trial root (no process started)
#   Pair    : approved USB pairing of the EXISTING synthetic board ID; the
#             broker claims and DPAPI-stores the token in one process. The
#             8-digit phone code is read from stdin (never an argument).
#   Run     : isolated HOJA Board with --usb-only-trial
[CmdletBinding()]
param([Parameter(Mandatory=$true)][ValidateSet('Prepare','Pair','Run')][string]$Stage,
 [string]$TrialRoot,[ValidateSet('window','wallpaper')][string]$Mode='window',
 [string]$Endpoint,[string]$Pin,[string]$BoardId,[string]$ClassId,[switch]$CiRefusal)
$ErrorActionPreference='Stop'
$kit=Split-Path -Parent $PSCommandPath
$base=Join-Path $kit 'payload'
$manifest=Join-Path $kit 'field-inventory.json'
$meta=Get-Content -LiteralPath $manifest -Raw|ConvertFrom-Json
if($meta.kind -cne 'isolated-field-test-NOT-RELEASE' -or $meta.publishReady -ne $false -or $meta.usbOnlyTrial -ne $true){throw 'Not a USB-only trial kit'}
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
if(@($meta.usbOnlyFiles).Count -ne 1 -or $meta.usbOnlyFiles[0].path -cne 'hoja-board-usbonly.exe'){throw 'Missing USB-only broker'}
$brokerEntry=$meta.usbOnlyFiles[0];$broker=Join-Path $kit 'hoja-board-usbonly.exe';MatchFile (Plain $broker) $brokerEntry
$temp=(Plain ([IO.Path]::GetTempPath())).FullName.TrimEnd('\')
$sid=[Security.Principal.WindowsIdentity]::GetCurrent().User
function PrivateDirectory([string]$path){
 $acl=New-Object Security.AccessControl.DirectorySecurity
 $acl.SetOwner($sid);$acl.SetAccessRuleProtection($true,$false)
 $acl.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','ContainerInherit,ObjectInherit','None','Allow')))
 if($PSVersionTable.PSEdition -eq 'Core'){[IO.FileSystemAclExtensions]::CreateDirectory($acl,$path)|Out-Null}else{[IO.Directory]::CreateDirectory($path,$acl)|Out-Null}
}
function CheckPrivate([string]$path){
 $i=Plain $path;$acl=Get-Acl -LiteralPath $i.FullName
 if($acl.GetOwner([Security.Principal.SecurityIdentifier]).Value -ne $sid.Value){throw 'Trial owner mismatch'}
 foreach($ace in $acl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])){if($ace.AccessControlType -eq 'Allow' -and $ace.IdentityReference.Value -ne $sid.Value){throw 'Trial path not private'}}
}
$flags=@('field-pilot.flag','field-online.flag','coin-write-fixture.flag','media-read-fixture.flag','media-write-fixture.flag','multigame-candidate.flag','usb-only-trial.flag')
if($Stage -eq 'Prepare'){
 if($TrialRoot){throw 'Prepare creates a fresh root only'}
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
 PrivateDirectory (Join-Path $root 'usb-only-native-profile')
 foreach($name in $flags){[IO.File]::WriteAllText((Join-Path $root $name),'isolated-usb-only-trial')}
 [IO.File]::WriteAllText((Join-Path $root 'usbonly-kit.identity'),$manifestHash)
 Write-Host "TRIAL ROOT: $root"
 Write-Host "BROKER SHA256: $($brokerEntry.sha256)"
 Write-Host 'Prepare complete. No process started. Next: -Stage Pair, then -Stage Run.'
 return
}
if(!$TrialRoot){throw 'TrialRoot required'}
$root=[IO.Path]::GetFullPath($TrialRoot).TrimEnd('\')
if([IO.Path]::GetDirectoryName($root) -ine $temp -or [IO.Path]::GetFileName($root) -cnotmatch '^hoja-webview-lab-[a-f0-9]{32}$' -or !(Test-Path -LiteralPath (Join-Path $root 'usb-only-trial.flag') -PathType Leaf)){throw 'Not a prepared USB-only trial root'}
CheckPrivate $root
if((Get-Content -LiteralPath (Join-Path $root 'usbonly-kit.identity') -Raw) -cne $manifestHash){throw 'Kit identity mismatch'}
foreach($f in $meta.files){MatchFile (Plain (Join-Path $root $f.path)) $f}
foreach($name in $flags){if((Get-Content -LiteralPath (Join-Path $root $name) -Raw) -cne 'isolated-usb-only-trial'){throw 'Missing trial flag'}}
foreach($name in @('dual-transport-trial.flag','hockey-candidate.flag','native-launch.ready','native-read-server.ready','native-launch.stop','native-read-server.stop')){if(Test-Path -LiteralPath (Join-Path $root $name)){throw 'Conflicting flag or previous run; inspect trial root'}}
$profile=Join-Path $root 'usb-only-native-profile';CheckPrivate $profile
if($Stage -eq 'Pair'){
 if($Endpoint -cnotmatch '^(10|172|192)\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}:28864$' -or $Pin -cnotmatch '^[0-9a-f]{64}$' -or $BoardId -cnotmatch '^[0-9a-f]{48}$' -or $ClassId -cnotmatch '^[A-Za-z0-9_-]{1,64}$'){throw 'Endpoint, independently read pin, existing board ID and class ID required'}
 foreach($name in @('board.dat','usb.dat','intent.dat')){if(Test-Path -LiteralPath (Join-Path $profile $name)){throw 'Profile already provisioned; use a fresh root'}}
 # Approved local ADB server: the single loopback listener on 5037. Never
 # started, killed or reconfigured here; the broker re-verifies PID/path/hash.
 $l=@(Get-NetTCPConnection -LocalPort 5037 -State Listen -ErrorAction SilentlyContinue)
 $pids=@($l|ForEach-Object{$_.OwningProcess}|Sort-Object -Unique)
 if($l.Count -lt 1 -or $pids.Count -ne 1 -or @($l|Where-Object{$_.LocalAddress -ne '127.0.0.1' -and $_.LocalAddress -ne '::1'}).Count -ne 0){throw 'Single approved loopback ADB server required'}
 $adb=(Get-Process -Id $pids[0]).Path
 if(!$adb -or [IO.Path]::GetFileName($adb) -ine 'adb.exe'){throw 'ADB owner is not adb.exe'}
 $adb=(Plain $adb).FullName
 $serials=@(& $adb devices | Select-Object -Skip 1 | Where-Object {$_ -match '\S'})
 if($serials.Count -ne 1 -or $serials[0] -cnotmatch '^([A-Za-z0-9_-]+)\s+device$'){throw 'Exactly one authorized USB device required'}
 $serial=$Matches[1]
 Write-Host 'Enter the 8-digit code shown on the phone, then press Enter:'
 $code=[Console]::In.ReadLine()
 if($code -cnotmatch '^[0-9]{8}$'){throw 'Invalid code'}
 $q=[ordered]@{endpoint=$Endpoint;pin=$Pin;boardId=$BoardId;classId=$ClassId;code=$code;adb=[ordered]@{adbPid=[int]$pids[0];adbPort=5037;adbPath=$adb;adbPin=(Get-FileHash -LiteralPath $adb -Algorithm SHA256).Hash.ToLowerInvariant();serial=$serial}}
 $json=$q|ConvertTo-Json -Compress;$code=$null
 $pi=New-Object Diagnostics.ProcessStartInfo
 $pi.FileName=(Plain $broker).FullName;$pi.Arguments="--usb-only-pair --profile `"$profile`"";$pi.UseShellExecute=$false;$pi.CreateNoWindow=$true
 $pi.RedirectStandardInput=$true;$pi.RedirectStandardOutput=$true;$pi.RedirectStandardError=$true
 $p=[Diagnostics.Process]::Start($pi)
 $bytes=(New-Object Text.UTF8Encoding($false)).GetBytes($json);$json=$null
 $p.StandardInput.BaseStream.Write($bytes,0,$bytes.Length);[Array]::Clear($bytes,0,$bytes.Length);$p.StandardInput.Close()
 while(($line=$p.StandardOutput.ReadLine()) -ne $null){if($line -cmatch '^USB_ONLY_PAIR_[A-Z]+( [ -~]{1,160})?$'){Write-Host $line}}
 $p.WaitForExit();$err=$p.StandardError.ReadToEnd().Trim()
 if($p.ExitCode -ne 0){throw ('Pairing not committed: '+$(if($err -cmatch '^NATIVE_BOARD_UNAVAILABLE [A-Z_]+$'){$err}else{'unclassified'}))}
 foreach($name in @('board.dat','usb.dat')){CheckPrivate (Join-Path $profile $name)}
 Write-Host 'USB-only credential committed (DPAPI CurrentUser). Keep this ADB server running; next: -Stage Run.'
 return
}
foreach($name in @('board.dat','usb.dat')){if(!(Test-Path -LiteralPath (Join-Path $profile $name))){throw 'USB-only profile not provisioned'};CheckPrivate (Join-Path $profile $name)}
if($CiRefusal){throw 'CI refusal path reached unexpectedly'}
if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'Port occupied; close board normally'}
$oldLocal=$env:LOCALAPPDATA;$oldRoot=$env:HOJA_LAB_ROOT;$server=$null;$board=$null
function Ready($p,$file,[int]$seconds){$t=[Diagnostics.Stopwatch]::StartNew();while(!(Test-Path -LiteralPath $file)){if($p.HasExited){throw 'Owned process exited'};if($t.Elapsed.TotalSeconds -gt $seconds){throw 'Readiness timeout'};Start-Sleep -Milliseconds 200}}
function StopOwned($p,$flag){if(!$p){return};try{if(!$p.HasExited){[IO.File]::WriteAllText((Join-Path $root $flag),'stop');if(!$p.WaitForExit(20000)){$p.Kill();$p.WaitForExit(5000)|Out-Null}}}finally{$p.Dispose()}}
try{
 $env:LOCALAPPDATA=Join-Path $root 'local';$env:HOJA_LAB_ROOT=$root
 $server=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Server.exe') -ArgumentList '--lab-coin-server' -WorkingDirectory $root -PassThru -NoNewWindow
 Ready $server (Join-Path $root 'native-read-server.ready') 30
 $owner=@(Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 17439 -State Listen)
 if($owner.Count -ne 1 -or $owner[0].OwningProcess -ne $server.Id -or (Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw).Trim() -ne "$($server.Id)"){throw 'Server identity mismatch'}
 $board=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList "--lab-launch $Mode" -WorkingDirectory $root -PassThru
 Ready $board (Join-Path $root 'native-launch.ready') 240
 $ready=(Get-Content -LiteralPath (Join-Path $root 'native-launch.ready') -Raw).Trim().Split(' ')
 if($ready.Count -ne 3 -or $ready[0] -ne $Mode -or $ready[1] -ne "$($board.Id)"){throw 'Board identity mismatch'}
 Write-Host 'Isolated USB-only board started. UI ready is NOT transport success; verify authenticated state before opening a game.'
 while(!$board.WaitForExit(250)){if($server.HasExited){throw 'Owned server exited'}}
 if($board.ExitCode -ne 0){throw 'Board exited with error'}
}finally{
 StopOwned $board 'native-launch.stop';StopOwned $server 'native-read-server.stop'
 $env:LOCALAPPDATA=$oldLocal;$env:HOJA_LAB_ROOT=$oldRoot
 # Owned run markers only, so a later Run restores from the same DPAPI profile.
 foreach($name in @('native-launch.ready','native-read-server.ready','native-launch.stop','native-read-server.stop')){$f=Join-Path $root $name;if(Test-Path -LiteralPath $f){Remove-Item -LiteralPath $f -Force}}
 Write-Host 'Trial root retained privately (DPAPI credential). Remove it after evidence review.'
}

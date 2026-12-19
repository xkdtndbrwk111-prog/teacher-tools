# CI-only regression smoke for the native dual trial kit (synthetic, NOT RELEASE).
# Field defects of the 2026-12-19 home test and earlier passes:
#  1. registration while the board runs is used at once: the paired broker
#     starts right after the profile is committed (same post-registration
#     path as the teacher dialog, driven by a CI-only trigger), no restart;
#  2. a committed code-only registration (no handoff file ever written)
#     starts on the next Run with no extra switch and no confirmation flag;
#  3. normal exit removes only the four run markers, so the same root starts
#     again without manual cleanup (fe842afa), twice in a row;
#  4. the old handoff path keeps its gate: a phone handoff file present is
#     refused before any process starts.
# The profile files are synthetic placeholders (no DPAPI record, no secret):
# the board UI starts, the dual broker refuses the placeholder profile, and
# no phone, ADB server or Supabase is contacted.
[CmdletBinding()]
param([Parameter(Mandatory=$true)][string]$Kit,[Parameter(Mandatory=$true)][string]$Trial)
$ErrorActionPreference='Stop'
function Fail([string]$id,[string]$detail){Write-Output ("::error title={0}::{1}" -f $id,$detail);throw $id}
function Pass([string]$id,[string]$detail){Write-Output ("HOJA_RESULT {0} PASS {1}" -f $id,$detail)}
$script=Join-Path $Kit 'Run-Dual-Isolated.ps1'
$profile=Join-Path $Trial 'dual-native-profile'
$log=Join-Path $Trial 'board-pair.log'
$sid=[Security.Principal.WindowsIdentity]::GetCurrent().User
function PrivateFile([string]$path,[string]$text){
 [IO.File]::WriteAllText($path,$text)
 $acl=New-Object Security.AccessControl.FileSecurity
 $acl.SetOwner($sid);$acl.SetAccessRuleProtection($true,$false)
 $acl.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','Allow')))
 Set-Acl -LiteralPath $path -AclObject $acl
}
function RunOnce([string[]]$extra){
 $o=@(& powershell.exe -NoProfile -File $script -Stage Run -TrialRoot $Trial @extra 2>&1)
 $code=$LASTEXITCODE;$global:LASTEXITCODE=0
 return @{code=$code;text=($o -join ' ')}
}
function LogLines(){if(Test-Path -LiteralPath $log){return @(Get-Content -LiteralPath $log)};return @()}
function BrokerStarts(){return @(LogLines | Where-Object {$_ -match 'board: broker '}).Count}
$markers=@('native-launch.ready','native-read-server.ready','native-launch.stop','native-read-server.stop')
function StartBoard([string]$id,[string]$tag){
 foreach($m in $markers){if(Test-Path -LiteralPath (Join-Path $Trial $m)){Fail $id "$tag marker $m present before start"}}
 $out=Join-Path $env:RUNNER_TEMP "dual-run-$tag.out";$err=Join-Path $env:RUNNER_TEMP "dual-run-$tag.err"
 # A pwsh parent leaks its PSModulePath into a Start-Process'd Windows
 # PowerShell (Get-FileHash then fails to load); start it with the default.
 $oldModules=$env:PSModulePath;$env:PSModulePath=$null
 try{$p=Start-Process -FilePath 'powershell.exe' -ArgumentList @('-NoProfile','-File',"`"$script`"",'-Stage','Run','-TrialRoot',"`"$Trial`"") -PassThru -NoNewWindow -RedirectStandardOutput $out -RedirectStandardError $err}finally{$env:PSModulePath=$oldModules}
 $null=$p.Handle
 $sw=[Diagnostics.Stopwatch]::StartNew()
 while(!(Test-Path -LiteralPath (Join-Path $Trial 'native-launch.ready'))){
  if($p.HasExited){Fail $id ("$tag run exited before ready: "+((Get-Content -LiteralPath $out,$err -Raw -ErrorAction SilentlyContinue) -join ' '))}
  if($sw.Elapsed.TotalSeconds -gt 240){$p.Kill();Fail $id "$tag readiness timeout"}
  Start-Sleep -Milliseconds 500
 }
 return @{p=$p;out=$out;err=$err}
}
function CloseBoard($b,[string]$id,[string]$tag){
 # Normal close: the same stop request the tray exit / StopOwned uses.
 [IO.File]::WriteAllText((Join-Path $Trial 'native-launch.stop'),'stop')
 $p=$b.p
 if(!$p.WaitForExit(90000)){$p.Kill();Fail $id "$tag did not exit after normal close"}
 $p.WaitForExit()
 $text=((Get-Content -LiteralPath $b.out,$b.err -Raw -ErrorAction SilentlyContinue) -join ' ')
 if($p.ExitCode -ne 0){Fail $id ("$tag exit "+$p.ExitCode+": "+$text)}
 foreach($m in $markers){if(Test-Path -LiteralPath (Join-Path $Trial $m)){Fail 'UX-RUN-MARKER-CLEANUP' "$tag left $m"}}
 if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){Fail $id "$tag server listener survived"}
}
# Leftovers of the workflow's own server-only smoke on this root (not from Run).
foreach($m in $markers){$f=Join-Path $Trial $m;if(Test-Path -LiteralPath $f){Write-Output "removing CI server-smoke leftover $m";Remove-Item -LiteralPath $f -Force}}
foreach($n in 'board.dat','dual.dat','p5-session.json','relay.dat'){if(Test-Path -LiteralPath (Join-Path $profile $n)){Fail 'KIT-REGISTER-ACTIVATE' "fresh root already has $n"}}

# 1. Unpaired board running; registration committed; paired broker started at once.
PrivateFile (Join-Path $Trial 'ci-activate-after-pair.flag') 'ci-only'
$b=StartBoard 'KIT-REGISTER-ACTIVATE' 'register'
Start-Sleep -Seconds 8
$before=BrokerStarts
foreach($n in 'board.dat','dual.dat'){PrivateFile (Join-Path $profile $n) 'synthetic-placeholder-not-a-profile'}
PrivateFile (Join-Path $Trial 'ci-pair-committed.trigger') 'committed'
$sw=[Diagnostics.Stopwatch]::StartNew();$activated=$false
while($sw.Elapsed.TotalSeconds -lt 90){
 if(@(LogLines | Where-Object {$_ -match 'pair: paired broker started after registration via ci'}).Count -eq 1 -and (BrokerStarts) -gt $before){$activated=$true;break}
 if($b.p.HasExited){break}
 Start-Sleep -Milliseconds 500
}
$after=BrokerStarts
CloseBoard $b 'KIT-REGISTER-ACTIVATE' 'register'
if(!$activated){Fail 'KIT-REGISTER-ACTIVATE' ("no broker start on the committed profile without restart (broker starts $before -> $after): "+((LogLines) -join ' | '))}
Pass 'KIT-REGISTER-ACTIVATE' "paired_broker_started_on_committed_profile_without_restart_broker_starts_${before}_to_${after}"
Remove-Item -LiteralPath (Join-Path $Trial 'ci-activate-after-pair.flag'),(Join-Path $Trial 'ci-pair-committed.trigger') -Force

# 2+3. Committed registration (no handoff ever written): next Run starts with no switch, twice.
if(Test-Path -LiteralPath (Join-Path $Trial 'phone-import-confirmed.flag')){Fail 'KIT-RUN-AFTER-COMMIT' 'confirmation flag unexpectedly present'}
for($round=1;$round -le 2;$round++){
 $b=StartBoard 'UX-RESTART' "round$round"
 Start-Sleep -Seconds 3
 CloseBoard $b 'UX-RESTART' "round$round"
 foreach($n in 'board.dat','dual.dat'){if(!(Test-Path -LiteralPath (Join-Path $profile $n))){Fail 'UX-RUN-MARKER-CLEANUP' "round $round removed $n"}}
 if($round -eq 1){Pass 'KIT-RUN-AFTER-COMMIT' 'committed_profile_no_handoff_next_run_started_without_switch_or_flag'}
 Pass 'UX-RESTART' "round_${round}_start_normal_close_exit_0"
}
Pass 'UX-RUN-MARKER-CLEANUP' 'four_markers_removed_profile_kept_restart_twice'

# 4. Old handoff path: a phone handoff file is still refused before start.
PrivateFile (Join-Path $profile 'p5-session.json') 'synthetic-placeholder-not-a-session'
$r=RunOnce @()
if($r.code -eq 0 -or $r.text -notmatch 'Remove temporary phone handoff'){Fail 'UX-IMPORT-GATE' ("handoff present not refused: "+$r.text)}
if(Test-Path -LiteralPath (Join-Path $Trial 'native-launch.ready')){Fail 'UX-IMPORT-GATE' 'board started while gated'}
Remove-Item -LiteralPath (Join-Path $profile 'p5-session.json') -Force
Pass 'UX-IMPORT-GATE' 'handoff_present_refused_before_start'
LogLines|ForEach-Object{Write-Output "board-pair.log: $_"}

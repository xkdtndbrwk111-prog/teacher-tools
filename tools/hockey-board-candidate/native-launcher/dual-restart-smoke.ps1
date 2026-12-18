# CI-only regression smoke for the paired dual trial kit (synthetic, NOT RELEASE).
# Protects what passed in the 2026-12-18 home field test and the UX change:
#  1. phone-import gate: a paired root does not start while the temporary
#     phone handoff exists or before the import was confirmed;
#  2. the one-time confirmation recorded by the pairing dialog
#     (phone-import-confirmed.flag) replaces -PhoneImportConfirmed;
#  3. normal exit removes only the four run markers, so the same root starts
#     again without manual cleanup (fe842afa), twice in a row.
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
$markers=@('native-launch.ready','native-read-server.ready','native-launch.stop','native-read-server.stop')
# Leftovers of the workflow's own server-only smoke on this root (not from Run).
foreach($m in $markers){$f=Join-Path $Trial $m;if(Test-Path -LiteralPath $f){Write-Output "removing CI server-smoke leftover $m";Remove-Item -LiteralPath $f -Force}}
foreach($n in 'board.dat','dual.dat','p5-session.json'){PrivateFile (Join-Path $profile $n) 'synthetic-placeholder-not-a-profile'}

# 1a. Paired, import not confirmed: refused before any process starts.
$r=RunOnce @()
if($r.code -eq 0 -or $r.text -notmatch 'Explicit phone import confirmation required'){Fail 'UX-IMPORT-GATE' ("unconfirmed run not refused: "+$r.text)}
# 1b. Confirmed but the temporary handoff still exists: refused.
PrivateFile (Join-Path $Trial 'phone-import-confirmed.flag') 'teacher-confirmed ci'
$r=RunOnce @()
if($r.code -eq 0 -or $r.text -notmatch 'Remove temporary phone handoff'){Fail 'UX-IMPORT-GATE' ("handoff present not refused: "+$r.text)}
if(Test-Path -LiteralPath (Join-Path $Trial 'native-launch.ready')){Fail 'UX-IMPORT-GATE' 'board started while gated'}
Pass 'UX-IMPORT-GATE' 'unconfirmed_and_handoff_present_refused_before_start'
Remove-Item -LiteralPath (Join-Path $profile 'p5-session.json') -Force

# 2+3. Confirmed import: start, normal close, markers cleaned; again on the same root.
for($round=1;$round -le 2;$round++){
 foreach($m in $markers){if(Test-Path -LiteralPath (Join-Path $Trial $m)){Fail 'UX-RESTART' "round $round marker $m present before start"}}
 $out=Join-Path $env:RUNNER_TEMP "dual-run-$round.out";$err=Join-Path $env:RUNNER_TEMP "dual-run-$round.err"
 # A pwsh parent leaks its PSModulePath into a Start-Process'd Windows
 # PowerShell (Get-FileHash then fails to load); start it with the default.
 $oldModules=$env:PSModulePath;$env:PSModulePath=$null
 try{$p=Start-Process -FilePath 'powershell.exe' -ArgumentList @('-NoProfile','-File',"`"$script`"",'-Stage','Run','-TrialRoot',"`"$Trial`"") -PassThru -NoNewWindow -RedirectStandardOutput $out -RedirectStandardError $err}finally{$env:PSModulePath=$oldModules}
 $null=$p.Handle
 $sw=[Diagnostics.Stopwatch]::StartNew()
 while(!(Test-Path -LiteralPath (Join-Path $Trial 'native-launch.ready'))){
  if($p.HasExited){Fail 'UX-RESTART' ("round $round run exited before ready: "+((Get-Content -LiteralPath $out,$err -Raw -ErrorAction SilentlyContinue) -join ' '))}
  if($sw.Elapsed.TotalSeconds -gt 240){$p.Kill();Fail 'UX-RESTART' "round $round readiness timeout"}
  Start-Sleep -Milliseconds 500
 }
 Start-Sleep -Seconds 3
 # Normal close: the same stop request the tray exit / StopOwned uses.
 [IO.File]::WriteAllText((Join-Path $Trial 'native-launch.stop'),'stop')
 if(!$p.WaitForExit(90000)){$p.Kill();Fail 'UX-RESTART' "round $round did not exit after normal close"}
 $p.WaitForExit()
 $text=((Get-Content -LiteralPath $out,$err -Raw -ErrorAction SilentlyContinue) -join ' ')
 if($p.ExitCode -ne 0){Fail 'UX-RESTART' ("round $round exit "+$p.ExitCode+": "+$text)}
 foreach($m in $markers){if(Test-Path -LiteralPath (Join-Path $Trial $m)){Fail 'UX-RUN-MARKER-CLEANUP' "round $round left $m"}}
 if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){Fail 'UX-RESTART' "round $round server listener survived"}
 foreach($n in 'board.dat','dual.dat','phone-import-confirmed.flag'){$f=if($n -like '*.flag'){Join-Path $Trial $n}else{Join-Path $profile $n};if(!(Test-Path -LiteralPath $f)){Fail 'UX-RUN-MARKER-CLEANUP' "round $round removed $n"}}
 Pass 'UX-RESTART' "round_${round}_confirmed_start_normal_close_exit_0"
}
Pass 'UX-RUN-MARKER-CLEANUP' 'four_markers_removed_profile_and_confirmation_kept_restart_twice'
$log=Join-Path $Trial 'board-pair.log'
if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log|ForEach-Object{Write-Output "board-pair.log: $_"}}

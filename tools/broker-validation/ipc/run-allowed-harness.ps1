<#
HOJA IPC allowlist harness runner. CI ONLY (GitHub windows-2025, pwsh).
Do NOT run on a school PC: it compiles a test executable.

Layout expected (see job.yml.txt):
  -Root      pinned teacher-tools checkout at e65a10f71f81846a0d679018923fa6aacebee24f
  -Launcher  launcher source checkout at 1e4f826a9c364d7a7e342259dd3e1206fa9426e8
  -Harness   directory containing AllowedHarness.cs (this folder)
  -Work      scratch directory under RUNNER_TEMP

Steps
  1. Pin checks (commit SHAs, base payload ZIP SHA256, pipe source blob equals
     the pinned tree blob, i.e. the compiled text is byte-identical to e65a10f).
  2. Regenerate hockey / usb-only pipe copies with the PINNED patch scripts,
     exactly as usb-auto-private-relay-windows.yml and usb-only-board.yml do.
  3. Compile two harness executables with the same csc.exe, /define list and
     WebView2 Core reference as the school workflow (no WinForms launcher).
  4. Run them and add static launcher observations for I3.
Exit: 0 all regression expectations met; 1 at least one FAIL; 2 harness error.
#>
param(
  [Parameter(Mandatory=$true)][string]$Root,
  [Parameter(Mandatory=$true)][string]$Launcher,
  [Parameter(Mandatory=$true)][string]$Harness,
  [Parameter(Mandatory=$true)][string]$Work
)
$ErrorActionPreference='Stop'
$PinnedRoot='e65a10f71f81846a0d679018923fa6aacebee24f'
$PinnedLauncher='1e4f826a9c364d7a7e342259dd3e1206fa9426e8'
$BaseZipSha='25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3'
$Defines='NATIVE_FIELD_PILOT,NATIVE_STORAGE_LAB,NATIVE_SHARE_LAB,NATIVE_DATA_LAB,NATIVE_AUDIO_LAB,NATIVE_PHOTO_LAB,NATIVE_BACKUP_LAB,NATIVE_ONLINE_PILOT,NATIVE_MULTIGAME_CANDIDATE,NATIVE_EMBEDDED_BROKER,NATIVE_HOCKEY_CANDIDATE'

function Write-HarnessError([string]$msg){ Write-Output ("HOJA_RESULT HARNESS ERROR " + $msg); exit 2 }
function Get-Sha([string]$path){ (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant() }

$fails=0
try {
  $Root=(Get-Item -LiteralPath $Root).FullName
  $Launcher=(Get-Item -LiteralPath $Launcher).FullName
  $Harness=(Get-Item -LiteralPath $Harness).FullName
  New-Item -ItemType Directory -Force -Path $Work | Out-Null
  $Work=(Get-Item -LiteralPath $Work).FullName

  # ---- 1. pin checks
  $head=(& git -C $Root rev-parse HEAD).Trim()
  if($LASTEXITCODE -ne 0 -or $head -cne $PinnedRoot){ Write-HarnessError "root not pinned: $head" }
  $lhead=(& git -C $Launcher rev-parse HEAD).Trim()
  if($LASTEXITCODE -ne 0 -or $lhead -cne $PinnedLauncher){ Write-HarnessError "launcher not pinned: $lhead" }
  $m76=Join-Path $Root 'tools/multigame76'
  $hk=Join-Path $Root 'tools/hockey-board-candidate/native-launcher'
  $pipeRel='tools/multigame76/native-webview-pipe.cs'
  $brokerRel='tools/multigame76/native-embedded-broker.cs'
  foreach($rel in @($pipeRel,$brokerRel)){
    $treeBlob=(& git -C $Root rev-parse "HEAD:$rel").Trim()
    $diskBlob=(& git -C $Root hash-object --no-filters -- (Join-Path $Root $rel)).Trim()
    # checkout may apply eol conversion; compare with filters too before failing.
    $diskBlobF=(& git -C $Root hash-object -- (Join-Path $Root $rel)).Trim()
    if($treeBlob -cne $diskBlob -and $treeBlob -cne $diskBlobF){ Write-HarnessError "working tree differs from pinned blob: $rel" }
    Write-Output ("HOJA_RESULT SRC.{0} OBSERVED blob={1} sha256={2}" -f (Split-Path -Leaf $rel),$treeBlob,(Get-Sha (Join-Path $Root $rel)))
  }
  $zip=Join-Path $Root 'stable/native-v2/HOJA-NativeOnly-1.66.75.zip'
  if((Get-Sha $zip) -cne $BaseZipSha){ Write-HarnessError 'baseline zip drift' }
  $base=Join-Path $Work 'base'
  if(Test-Path -LiteralPath $base){ Remove-Item -LiteralPath $base -Recurse -Force }
  Expand-Archive -LiteralPath $zip -DestinationPath $base
  $core=(Get-Item -LiteralPath (Join-Path $base 'payload/bin/Microsoft.Web.WebView2.Core.dll')).FullName

  # ---- 2. generated copies via pinned patch scripts (same order as the workflows)
  $cs=Join-Path $Work 'cs'
  New-Item -ItemType Directory -Force -Path $cs | Out-Null
  & python (Join-Path $m76 'patch_native_launcher.py') (Join-Path $Launcher 'tools/webview-lab/native-launch.cs') (Join-Path $Work 'native-launch.candidate.cs')
  if($LASTEXITCODE -ne 0){ Write-HarnessError 'patch_native_launcher.py failed (launcher source drift)' }
  & python (Join-Path $hk 'patch_hockey_launcher.py') (Join-Path $Work 'native-launch.candidate.cs') $cs
  if($LASTEXITCODE -ne 0){ Write-HarnessError 'patch_hockey_launcher.py failed' }
  & python (Join-Path $hk 'patch_usbonly_launcher.py') $cs (Join-Path $m76 'native-webview-pipe.cs')
  if($LASTEXITCODE -ne 0){ Write-HarnessError 'patch_usbonly_launcher.py failed' }
  foreach($f in 'hockey-webview-pipe.cs','hockey-embedded-broker.cs','usbonly-webview-pipe.cs','native-launch.hockey.cs','native-launch.usbonly.cs'){
    $p=Join-Path $cs $f
    if(!(Test-Path -LiteralPath $p -PathType Leaf)){ Write-HarnessError "generated file missing: $f" }
    Write-Output ("HOJA_RESULT GEN.{0} OBSERVED sha256={1}" -f $f,(Get-Sha $p))
  }

  # ---- 3. compile (same csc, defines, WebView2 Core reference as the school workflow)
  $csc="$env:WINDIR/Microsoft.NET/Framework64/v4.0.30319/csc.exe"
  if(!(Test-Path -LiteralPath $csc)){ Write-HarnessError 'csc.exe missing' }
  $harnessSrc=(Get-Item -LiteralPath (Join-Path $Harness 'AllowedHarness.cs')).FullName
  $variants=[ordered]@{
    'school'=@((Join-Path $m76 'native-webview-pipe.cs'),(Join-Path $m76 'native-embedded-broker.cs'),(Join-Path $cs 'hockey-webview-pipe.cs'),(Join-Path $cs 'hockey-embedded-broker.cs'));
    'usbonly'=@((Join-Path $cs 'usbonly-webview-pipe.cs'),(Join-Path $m76 'native-embedded-broker.cs'),(Join-Path $cs 'hockey-webview-pipe.cs'),(Join-Path $cs 'hockey-embedded-broker.cs'))
  }
  $exes=@{}
  foreach($v in $variants.Keys){
    $outDir=Join-Path $Work "bin-$v"
    New-Item -ItemType Directory -Force -Path $outDir | Out-Null
    Copy-Item -LiteralPath $core -Destination $outDir -Force
    $exe=Join-Path $outDir "hoja-allowed-harness-$v.exe"
    $sources=@($harnessSrc)+@($variants[$v] | ForEach-Object { (Get-Item -LiteralPath $_).FullName })
    & $csc /nologo /codepage:65001 "/define:$Defines" /target:exe /platform:x64 "/out:$exe" "/reference:$core" /reference:System.Web.Extensions.dll @sources
    if($LASTEXITCODE -ne 0){ Write-HarnessError "csc failed for variant $v" }
    $exes[$v]=$exe
  }

  # ---- 4. run
  foreach($v in $variants.Keys){
    $exe=$exes[$v]
    $lines=@(& $exe $v)
    $rc=$LASTEXITCODE
    $lines | ForEach-Object { Write-Output $_ }
    if($rc -eq 2){ Write-HarnessError "harness variant $v reported setup error" }
    if($rc -eq 1){ $fails++ }
    elseif($rc -ne 0){ Write-HarnessError "harness variant $v exit $rc" }
    if(@($lines | Where-Object { $_ -like "HOJA_RESULT SUMMARY.$v *" }).Count -ne 1){ Write-HarnessError "summary missing for $v" }
  }

  # ---- static launcher observations (I3: which build passes dualTrial/usbOnlyTrial)
  $hockeyLauncher=Get-Content -LiteralPath (Join-Path $cs 'native-launch.hockey.cs') -Raw -Encoding UTF8
  $usbLauncher=Get-Content -LiteralPath (Join-Path $cs 'native-launch.usbonly.cs') -Raw -Encoding UTF8
  $dualCtor='multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"dual-native-profile"),null,true,HojaHockeyEmbeddedBroker.Verify);'
  $usbCtor='multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,usbOnlyTrial?"usb-only-native-profile":"dual-native-profile"),null,true,HojaHockeyEmbeddedBroker.Verify,usbOnlyTrial);'
  $usbDual='bool dualTrial=dualFlag||usbOnlyTrial;'
  $hockeyCtor='hockeyPipe=new HojaHockeyPipe(core,MultigameBoardDocument,hexe,Path.Combine(root,"hockey-native-profile"));'
  if(!$hockeyLauncher.Contains($dualCtor) -or !$hockeyLauncher.Contains($hockeyCtor)){ Write-HarnessError 'school launcher constructor text not found' }
  if(!$usbLauncher.Contains($usbCtor) -or !$usbLauncher.Contains($usbDual)){ Write-HarnessError 'usb-only launcher constructor text not found' }
  Write-Output 'HOJA_RESULT I3.LAUNCHER.SCHOOL OBSERVED native-launch.hockey.cs: dual-transport-trial.flag -> HojaNativePipe(dualTrial=true) with hockey broker; default -> HojaNativePipe(dualTrial=false) with bubble broker; HojaHockeyPipe always dualTrial=false'
  Write-Output 'HOJA_RESULT I3.LAUNCHER.USBONLY OBSERVED native-launch.usbonly.cs: usb-only-trial.flag -> dualTrial=dualFlag||usbOnlyTrial=true and usbOnlyTrial=true passed to usbonly pipe (minimal-* gated by !usbOnlyTrial)'
  $schoolWf=Get-Content -LiteralPath (Join-Path $Root '.github/workflows/usb-auto-private-relay-windows.yml') -Raw -Encoding UTF8
  $kitHasUsb=$schoolWf.Contains('patch_usbonly_launcher.py')
  Write-Output ("HOJA_RESULT I3.KIT OBSERVED usb-auto-private-relay-windows.yml applies patch_usbonly_launcher.py={0} (false means the school kit ships the unpatched native pipe: no usbOnlyTrial gate)" -f $kitHasUsb.ToString().ToLowerInvariant())
} catch {
  Write-HarnessError ("exception " + $_.Exception.GetType().Name + ": " + $_.Exception.Message)
}
if($fails -gt 0){ Write-Output 'HOJA_RESULT IPC.RUNNER FAIL regression expectation mismatch; triage FAIL lines'; exit 1 }
Write-Output 'HOJA_RESULT IPC.RUNNER PASS all regression expectations met'
exit 0

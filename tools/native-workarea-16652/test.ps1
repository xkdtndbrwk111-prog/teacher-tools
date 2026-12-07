$ErrorActionPreference='Stop'
$d=Join-Path $env:RUNNER_TEMP 'workarea'
python tools/native-workarea-16652/prepare.py $d
if($LASTEXITCODE -ne 0){throw 'prepare'}
$p=Join-Path $d 'candidate'
$n=Join-Path $PWD 'native-source/tools/webview-lab'
$bin="$p/payload/bin"
$setup="$p/Setup.exe"
$csc="$env:WINDIR/Microsoft.NET/Framework64/v4.0.30319/csc.exe"
& $csc /nologo /codepage:65001 /define:NATIVE_FIELD_PILOT,NATIVE_STORAGE_LAB,NATIVE_SHARE_LAB,NATIVE_DATA_LAB,NATIVE_AUDIO_LAB,NATIVE_PHOTO_LAB,NATIVE_BACKUP_LAB,NATIVE_ONLINE_PILOT /target:winexe /platform:x64 /main:NativeBoardLaunch "/out:$bin/HOJA-Native-Launch-Lab.exe" "/win32icon:$p/payload/local/TeacherToolsLocal/hoja.ico" "/reference:$bin/Microsoft.Web.WebView2.Core.dll" "/reference:$bin/Microsoft.Web.WebView2.WinForms.dll" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Web.Extensions.dll (Join-Path $n 'host.cs') (Join-Path $n 'native-launch.cs') (Join-Path $n 'native-share-input.cs') (Join-Path $n 'field-provider-policy.cs')
if($LASTEXITCODE -ne 0){throw 'native display compile'}
node --check "$p/payload/local/TeacherToolsLocal/update-ui.js"
if($LASTEXITCODE -ne 0){throw 'update ui'}
python tools/native-workarea-16652/finalize.py $d package
if($LASTEXITCODE -ne 0){throw 'package'}
function Run-Setup([string]$exe,[string]$setupArguments,[string]$root,[int]$seconds=300){
 Write-Host "Run $exe $setupArguments"
 $proc=Start-Process -FilePath $exe -ArgumentList $setupArguments -PassThru
 try{
  if(!$proc.WaitForExit($seconds*1000)){
   Get-Content "$root/native-start-smoke.result","$root/native-launch.result","$root/native-update-cycle.result","$root/native-update-diagnostic.log" -ErrorAction SilentlyContinue
   $proc.Kill();throw "setup timeout $setupArguments"
  }
  if($proc.ExitCode -ne 0){
   Get-Content "$root/native-start-smoke.result" -ErrorAction SilentlyContinue
   Get-Content "$root/native-update-cycle.result" -ErrorAction SilentlyContinue
   Get-Content "$root/native-update-diagnostic.log" -ErrorAction SilentlyContinue
   throw "setup failed $setupArguments : $($proc.ExitCode)"
  }
 }finally{$proc.Dispose()}
}

$env:LOCALAPPDATA=Join-Path $d 'fresh-profile'
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
$root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
Run-Setup $setup '--ci-smoke window' $root 120
Run-Setup $setup '--ci-smoke wallpaper' $root 120
# Test native geometry logic on actual built assembly, independent of the runner's monitor count.
$probe=Join-Path $d 'GeometryTest.exe'
& $csc /nologo /target:exe /reference:System.Drawing.dll "/out:$probe" (Join-Path $PWD 'tools/native-workarea-16652/GeometryTest.cs')
if($LASTEXITCODE -ne 0){throw 'geometry test compile'}
Copy-Item $probe $bin
& "$bin/GeometryTest.exe" "$bin/HOJA-Native-Launch-Lab.exe"
if($LASTEXITCODE -ne 0){throw 'geometry test'}
Remove-Item "$bin/GeometryTest.exe"
Run-Setup $setup '--ci-update-cycle' $root 420
Write-Host (Get-Content "$root/native-update-cycle.result" -Raw)

# Use exact released 1.66.51 Setup.exe (not a rebuilt test kernel) for native update.
$env:LOCALAPPDATA=Join-Path $d 'exact-profile'
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
$old=Join-Path $d 'released'
Expand-Archive -LiteralPath 'stable/native-v1/HOJA-NativeOnly-1.66.51.zip' -DestinationPath $old
$root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
Run-Setup "$old/Setup.exe" '--ci-smoke window' $root 120
$exact=Join-Path $d 'ExactLiveUpdateTest.exe'
& $csc /nologo /target:exe /r:System.Web.Extensions.dll "/out:$exact" (Join-Path $PWD 'tools/native-workarea-16652/ExactLiveUpdateTest.cs')
if($LASTEXITCODE -ne 0){throw 'exact fixture compile'}
& $exact $root $p
if($LASTEXITCODE -ne 0){throw 'exact released updater fixture'}

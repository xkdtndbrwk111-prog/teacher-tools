$ErrorActionPreference='Stop'
$d=Join-Path $env:RUNNER_TEMP 'immediate-update'
python tools/native-immediate-update/prepare.py $d
if($LASTEXITCODE -ne 0){throw 'prepare'}
$p=Join-Path $d 'candidate'
$n=Join-Path $PWD 'native-source/tools/webview-lab'
$csc="$env:WINDIR/Microsoft.NET/Framework64/v4.0.30319/csc.exe"
$server=Join-Path $p 'payload/bin/HOJA-Native-Server.exe'
$setup=Join-Path $p 'Setup.exe'
& $csc /nologo /codepage:65001 /define:NATIVE_FIELD_PILOT,NATIVE_ONLINE_PILOT /target:exe /platform:x64 "/out:$server" /reference:System.Web.Extensions.dll /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.IO.Compression.dll /reference:System.IO.Compression.FileSystem.dll (Join-Path $n 'native-read-server.cs')
if($LASTEXITCODE -ne 0){throw 'server compile'}
& $csc /nologo /codepage:65001 /target:winexe /platform:x64 "/out:$setup" "/win32icon:$p/payload/local/TeacherToolsLocal/hoja.ico" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Management.dll /main:OnlineNativeStart /reference:System.Web.Extensions.dll (Join-Path $n 'online-native-start.cs') (Join-Path $n 'native-update-kernel.cs')
if($LASTEXITCODE -ne 0){throw 'launcher compile'}
node --check "$p/payload/local/TeacherToolsLocal/update-ui.js"
if($LASTEXITCODE -ne 0){throw 'ui syntax'}
python tools/native-immediate-update/finalize.py $d
if($LASTEXITCODE -ne 0){throw 'candidate inventory'}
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
Run-Setup $setup '--ci-update-cycle' $root 420
$result=Get-Content "$root/native-update-cycle.result" -Raw
Write-Host $result
if($result -notmatch 'PASS live manual request, owned close/restart' -or $result -notmatch 'PASS actual broken board rollback' -or $result -notmatch 'PASS automatic startup update path and offline fallback'){throw 'live update contract'}
# Test migration of a genuine production-signed 1.66.47 state.
$env:LOCALAPPDATA=Join-Path $d 'migration-profile'
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
$old=Join-Path $d 'old'
Expand-Archive -LiteralPath 'stable/native-v1/HOJA-NativeOnly-1.66.47.zip' -DestinationPath $old
$root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
Run-Setup "$old/Setup.exe" '--ci-smoke window' $root 120
Copy-Item -LiteralPath 'stable/native-v1/latest.json' -Destination "$root/native-current-signed.json"
[IO.File]::WriteAllText("$root/local/TeacherToolsLocal/migration-sentinel.txt",'preserve-classroom')
Run-Setup $setup '--ci-replace-beta' $root 180
if((Get-Content "$root/local/TeacherToolsLocal/migration-sentinel.txt" -Raw) -cne 'preserve-classroom'){throw 'migration lost data'}
$release=Get-Content "$root/local/TeacherToolsLocal/release.json" -Raw|ConvertFrom-Json
if($release.version -cne '1.66.48' -or (Test-Path "$root/native-current-signed.json")){throw 'migration baseline'}
$backup=Join-Path (Split-Path $root) 'previous-beta-backup'
if(!(Test-Path "$backup/native-current-signed.json") -or !(Test-Path "$backup/local/TeacherToolsLocal/migration-sentinel.txt")){throw 'migration backup missing'}
Write-Host 'PASS signed production install migration, preserved classroom data and original recovery backup'

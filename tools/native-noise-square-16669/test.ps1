$ErrorActionPreference='Stop'
$d=Join-Path $env:RUNNER_TEMP 'noise-square'
python tools/native-noise-square-16669/prepare.py $d
if($LASTEXITCODE -ne 0){throw 'prepare'}
$p=Join-Path $d 'candidate'
$setup="$p/Setup.exe"
node --check "$p/payload/local/TeacherToolsLocal/update-ui.js"
if($LASTEXITCODE -ne 0){throw 'update ui'}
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

npm install --prefix "$d/browser-test" --no-save --ignore-scripts playwright-core@1.51.1
if($LASTEXITCODE -ne 0){throw 'browser test dependency'}
node tools/native-noise-square-16669/browser.cjs "$p/payload/local/TeacherToolsLocal/dashboard.html" "$d/browser-test"
if($LASTEXITCODE -ne 0){throw 'real Edge layout regression'}
$env:LOCALAPPDATA=Join-Path $d 'fresh-profile'
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
$root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
Run-Setup $setup '--ci-smoke window' $root 120
Run-Setup $setup '--ci-smoke wallpaper' $root 120
node tools/native-noise-square-16669/test.cjs "$p/payload/local/TeacherToolsLocal/dashboard.html"
if($LASTEXITCODE -ne 0){throw 'noise tests'}
Run-Setup $setup '--ci-update-cycle' $root 420
Write-Host (Get-Content "$root/native-update-cycle.result" -Raw)


$ErrorActionPreference='Stop'
$d=Join-Path $env:RUNNER_TEMP 'book-title'
python tools/native-book-title-16651/prepare.py $d
if($LASTEXITCODE -ne 0){throw 'prepare'}
$p=Join-Path $d 'candidate'
$n=Join-Path $PWD 'native-source/tools/webview-lab'
$reader=Join-Path $d 'reader'
$csc="$env:WINDIR/Microsoft.NET/Framework64/v4.0.30319/csc.exe"
$server=Join-Path $p 'payload/bin/HOJA-Native-Server.exe'
$setup=Join-Path $p 'Setup.exe'
& $csc /nologo /codepage:65001 /target:exe /platform:x64 "/out:$reader/BookReader.exe" "/reference:$reader/Microsoft.Web.WebView2.Core.dll" "/reference:$reader/Microsoft.Web.WebView2.WinForms.dll" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Web.Extensions.dll (Join-Path $PWD 'native-source/tools/multimedia/book-reader-host.cs')
if($LASTEXITCODE -ne 0){throw 'reader compile'}
python tools/native-book-title-16651/finalize.py $d reader
if($LASTEXITCODE -ne 0){throw 'bundle'}
# Apply the exact prior production server patch before compilation.
python -c "import json,pathlib; p=pathlib.Path('native-source/tools/webview-lab/native-read-server.cs');s=p.read_text(encoding='utf-8-sig');es=json.loads(pathlib.Path('tools/native-immediate-update/patches.json').read_text(encoding='utf-8'))[p.name]; assert all(s.count(e['old'])==e['count'] for e in es); [None for e in es if not (s:=s.replace(e['old'],e['new']))]; p.write_bytes(s.encode('utf-8'))"
if($LASTEXITCODE -ne 0){throw 'server update baseline patch'}
& $csc /nologo /codepage:65001 /define:NATIVE_FIELD_PILOT,NATIVE_ONLINE_PILOT /target:exe /platform:x64 "/out:$server" /reference:System.Web.Extensions.dll /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.IO.Compression.dll /reference:System.IO.Compression.FileSystem.dll (Join-Path $n 'native-read-server.cs')
if($LASTEXITCODE -ne 0){throw 'server compile'}
python tools/native-book-title-16651/apply-updater.py
if($LASTEXITCODE -ne 0){throw 'updater patch'}
& $csc /nologo /codepage:65001 /target:winexe /platform:x64 "/out:$setup" "/win32icon:$p/payload/local/TeacherToolsLocal/hoja.ico" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Management.dll /main:OnlineNativeStart /reference:System.Web.Extensions.dll (Join-Path $n 'online-native-start.cs') (Join-Path $n 'native-update-kernel.cs')
if($LASTEXITCODE -ne 0){throw 'updater compile'}
$probe=Join-Path $d 'BookRequestTest.exe'
& $csc /nologo /target:exe /r:System.Web.Extensions.dll "/out:$probe" (Join-Path $PWD "tools/native-book-title-16651/BookRequestTest.cs")
if($LASTEXITCODE -ne 0){throw 'request test compile'}
& $probe $server "$d/guard-test"
if($LASTEXITCODE -ne 0){throw 'request test'}
node tools/native-book-title-16651/test.cjs "$p/payload/local/TeacherToolsLocal/dashboard.html"
if($LASTEXITCODE -ne 0){throw 'JS test'}
node --check "$p/payload/local/TeacherToolsLocal/update-ui.js"
if($LASTEXITCODE -ne 0){throw 'update UI'}
foreach($case in @(@{name='almond';url='https://canva.link/9qxk3zuhh93ts2s'},@{name='generic';url='https://www.canva.com/design/TEST/KEY/edit'})){
 $fixture=Join-Path $d ('fixture-'+$case.name)
 Copy-Item -LiteralPath $reader -Destination $fixture -Recurse
 [IO.File]::WriteAllText("$fixture/request.json",(ConvertTo-Json -Compress @{url=$case.url;title='Book test';interactive=1;pages=410;start=25;saved=25}),[Text.UTF8Encoding]::new($false))
 $proc=Start-Process -FilePath "$fixture/BookReader.exe" -ArgumentList ('--self-test "'+$fixture+'"') -RedirectStandardOutput "$fixture/stdout.txt" -RedirectStandardError "$fixture/stderr.txt" -PassThru
 try{
  if(!$proc.WaitForExit(110000)){$proc.Kill();throw 'reader fixture timeout'}
  $report=Get-Content "$fixture/stdout.txt" -Raw;Write-Host $report
  if($proc.ExitCode -ne 0 -or $report -notmatch 'HOST INTERACTIVE TOP-LEVEL INPUT FIXTURE PASS'){Get-Content "$fixture/stderr.txt";throw 'reader fixture failed'}
  $state=Get-Content "$fixture/state.json" -Raw|ConvertFrom-Json
  if($state.documentTitle -cne 'Book title fixture' -or !$state.bookmarkValid -or !$state.totalKnown -or $state.saved -ne 25 -or $state.total -ne 412){throw 'detected count or bookmark regression'}
 }finally{$proc.Dispose()}
}
python tools/native-book-title-16651/finalize.py $d package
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
$old=Join-Path $d 'old'
Expand-Archive -LiteralPath 'stable/native-v1/HOJA-NativeOnly-1.66.50.zip' -DestinationPath $old
$env:HOJA_CI_NATIVE_PAIR=Join-Path $old 'payload'
Run-Setup $setup '--ci-update-cycle' $root 420
Remove-Item Env:HOJA_CI_NATIVE_PAIR
$result=Get-Content "$root/native-update-cycle.result" -Raw
Write-Host $result
if($result -notmatch 'PASS live signed native server and reader pair replacement' -or $result -notmatch 'PASS live manual request, owned close/restart' -or $result -notmatch 'PASS actual broken board rollback' -or $result -notmatch 'PASS automatic startup update path and offline fallback'){throw 'live update contract'}
# Test migration of a genuine production-signed 1.66.50 state.
$env:LOCALAPPDATA=Join-Path $d 'migration-profile'
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
$root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
Run-Setup "$old/Setup.exe" '--ci-smoke window' $root 120
Copy-Item -LiteralPath 'stable/native-v1/latest.json' -Destination "$root/native-current-signed.json"
[IO.File]::WriteAllText("$root/local/TeacherToolsLocal/migration-sentinel.txt",'preserve-classroom')
$profile="$root/local/TeacherToolsLocal/book-reader-profile"
New-Item -ItemType Directory -Path $profile -Force|Out-Null
[IO.File]::WriteAllText("$profile/login-sentinel.txt",'preserve-profile')
Run-Setup $setup '--ci-replace-beta' $root 180
if((Get-Content "$profile/login-sentinel.txt" -Raw) -cne 'preserve-profile'){throw 'book profile not retained'}
if((Get-Content "$root/local/TeacherToolsLocal/migration-sentinel.txt" -Raw) -cne 'preserve-classroom'){throw 'migration lost data'}
$release=Get-Content "$root/local/TeacherToolsLocal/release.json" -Raw|ConvertFrom-Json
if($release.version -cne '1.66.51' -or (Test-Path "$root/native-current-signed.json")){throw 'migration baseline'}
$backup=Join-Path (Split-Path $root) 'previous-beta-backup'
if(!(Test-Path "$backup/native-current-signed.json") -or !(Test-Path "$backup/local/TeacherToolsLocal/migration-sentinel.txt")){throw 'migration backup missing'}
Write-Host 'PASS signed production install migration, preserved classroom data and original recovery backup'

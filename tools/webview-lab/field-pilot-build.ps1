param([string]$Output=(Join-Path $env:RUNNER_TEMP 'HOJA-WebView2-FieldPilot-A1'),[switch]$OnlineCandidate)
$ErrorActionPreference='Stop'
if(Test-Path -LiteralPath $Output){throw 'Output already exists'}
$repo=Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$source=Join-Path $repo 'runtime-src/system'
$bin=Join-Path $Output 'payload/bin';$runtime=Join-Path $Output 'payload/local/TeacherToolsLocal'
New-Item -ItemType Directory -Path $bin,$runtime -Force|Out-Null
$dashboard=git -C $repo rev-parse HEAD:runtime-src/system/dashboard.html
$server=git -C $repo rev-parse HEAD:runtime-src/system/server.ps1
if($dashboard -cne '3c9d702891313920c5fb1fb6e26b97b30a04d2d4' -or $server -cne 'aca1c8b88560c51b967134293d9d951c167cf0e0'){throw 'Pinned original source drift'}
if((Get-FileHash (Join-Path $source 'asset-book-reader-host.zip') -Algorithm SHA256).Hash.ToLowerInvariant() -cne '20666e7d2c9fc7e28c89f4827258dbcd145f0f39176ea5d16335db8f4b473f6c'){throw 'Pinned original reader drift'}
# Include runtime assets and legacy media worker, not installer, startup,
# privacy-reset, shortcut or updater scripts.
$names=@('asset-book-reader-host.zip','classkit_QR_LICENSE.txt','coins-ui.js','coins.js','dashboard.html','handmade-paper.png','hoja.ico','podo.js','presentation-assets.zip','presentation-board.css','presentation-board.js','release.json','school.js','seating-inbox.html','server.ps1','update-ui.js')
if($OnlineCandidate){$names=@($names|Where-Object {$_ -cne 'server.ps1'})}
foreach($name in $names){Copy-Item -LiteralPath (Join-Path $source $name) -Destination $runtime}
Get-ChildItem -LiteralPath $source -File|Where-Object {$_.Name -match '^museum-[A-Za-z0-9-]+\.(webp|png)$'}|ForEach-Object {Copy-Item -LiteralPath $_.FullName -Destination $runtime}

# The candidate alone uses local, separate origins for the pinned game and manager.
Add-Type -AssemblyName System.IO.Compression.FileSystem
Add-Type -AssemblyName System.IO.Compression
$utf8=[Text.UTF8Encoding]::new($false)
& (Join-Path $PSScriptRoot 'field-dashboard-overlay.ps1') -Dashboard (Join-Path $runtime 'dashboard.html')
$updateJs=Join-Path $runtime 'update-ui.js'
$u=[IO.File]::ReadAllText($updateJs)
if($OnlineCandidate){
 $u=$u.Replace('최신 버전을 확인합니다. 새 버전이 있으면 다운로드·서명 검증 후 대시보드를 자동으로 다시 엽니다. 최신이면 창을 그대로 유지합니다. 수업 중에는 다음 정상 실행 시 자동 확인할 수 있습니다.','버튼을 누르면 다음 정상 실행 때 한 번 최신 버전을 확인합니다. 지금 열린 수업 화면은 종료하지 않으며 자동 업데이트 설정도 바뀌지 않습니다.').Replace('↻ 업데이트 확인','↻ 다음 실행 시 업데이트 확인').Replace('아래 수동 확인 버튼은 계속 사용할 수 있습니다.','아래 버튼으로 다음 정상 실행 때 한 번 확인할 수 있습니다.').Replace('!x.manualSupported||busy(x)','!x.manualSupported||x.manualQueued||busy(x)').Replace("b.textContent=x.status===","b.textContent=x.manualQueued?'다음 실행 시 확인 예약됨':x.status===")
}else{
 $u=$u.Replace('아래 수동 확인 버튼은 계속 사용할 수 있습니다.','다음 실행 전에 다시 켤 수 있습니다.').Replace(' · 실행기 업데이트 필요',' · 수동 확인은 아직 지원하지 않습니다.').Replace('최신 버전을 확인합니다. 새 버전이 있으면 다운로드·서명 검증 후 대시보드를 자동으로 다시 엽니다. 최신이면 창을 그대로 유지합니다. 수업 중에는 다음 정상 실행 시 자동 확인할 수 있습니다.','시작 시 서명된 업데이트를 확인합니다. 수업 중 수동 업데이트는 아직 지원하지 않습니다.')
}
if($OnlineCandidate){
 $u+=[Environment]::NewLine+@'
(()=>{'use strict';const p=document.querySelector('#ttUpdateNow')?.closest('.settings-section')?.parentElement;if(!p)return;
const s=document.createElement('section');s.className='settings-section';s.innerHTML='<h3>현재 교실 초기화</h3><p class="sub">학생·학교·좌석·코인·메모 및 전용 브라우저 설정을 초기화합니다. 이전 복구용 백업, 다운로드 영상, 외부 파일은 보존됩니다. 완전한 개인정보 인계용 삭제는 아닙니다.</p><button type="button" id="ttPrivacyReset" disabled>다음 실행 시 초기화 확인</button> <button type="button" id="ttPrivacyCancel" hidden disabled>예약 취소</button><p id="ttPrivacyStatus" class="sub" role="status" aria-live="polite">상태 확인 중…</p>';p.append(s);
const b=s.querySelector('#ttPrivacyReset'),c=s.querySelector('#ttPrivacyCancel'),l=s.querySelector('#ttPrivacyStatus');let busy=false;
async function status(){const r=await fetch('/api/privacy/status',{cache:'no-store',credentials:'same-origin'});if(!r.ok)throw Error(r.status);return r.json()}
function show(x){b.disabled=busy||!x.supported||x.queued;c.hidden=!x.queued;c.disabled=busy||!x.supported;l.textContent=!x.supported?'설치된 WebView2판에서만 사용할 수 있습니다.':x.queued?'예약됨 · 정상 종료 후 다시 실행하면 Windows 확인창이 표시됩니다. 확인하기 전에는 삭제되지 않습니다.':'예약하면 다음 실행 시 Windows에서 다시 확인합니다. 현재 수업 화면은 종료되지 않습니다.'}
async function run(action){if(busy)return;busy=true;b.disabled=c.disabled=true;try{let x=await status();if(action&&x.supported){const r=await fetch('/api/privacy/'+action,{method:'POST',credentials:'same-origin',cache:'no-store',headers:{'X-TT-Privacy-Token':x.token}});if(!r.ok)throw Error(r.status);x=await r.json()}busy=false;show(x)}catch{busy=false;b.disabled=c.disabled=false;l.textContent='초기화 예약 상태를 확인하지 못했습니다. 다시 시도해 주세요.'}}
b.addEventListener('click',()=>run('request'));c.addEventListener('click',()=>run('cancel'));document.querySelector('.settings-nav')?.addEventListener('click',e=>{if(e.target.closest('[data-pane="updates"]'))run()});run();})();
'@
}
[IO.File]::WriteAllText($updateJs,$u,$utf8)
# Candidate-only diagnostics, dormant unless the native offline smoke installs a trace sink.
# Keep the original renderer and its security/acknowledgement gates intact.
$presentBoard=Join-Path $runtime 'presentation-board.js'
$pb=[IO.File]::ReadAllText($presentBoard)
$busy="suppressedId=item.id;void ack(item.id,'failed');return"
if(([regex]::Matches($pb,[regex]::Escape($busy))).Count -ne 1){throw 'Presentation busy trace anchor mismatch'}
$pb=$pb.Replace($busy,"window.__fieldPresentationTrace?.('board-busy');"+$busy)
[IO.File]::WriteAllText($presentBoard,$pb,$utf8)
$presentZip=[IO.Compression.ZipFile]::Open((Join-Path $runtime 'presentation-assets.zip'),[IO.Compression.ZipArchiveMode]::Update)
try{
 $key='classroom/host/board-present.js';$entry=$presentZip.GetEntry($key)
 if(!$entry){throw 'Offline presentation renderer missing'}
 $reader=[IO.StreamReader]::new($entry.Open(),[Text.UTF8Encoding]::new($false,$true))
 try{$bp=$reader.ReadToEnd()}finally{$reader.Dispose()}
 $anchor="}catch(error){send('tt-present-error'"
 if(([regex]::Matches($bp,[regex]::Escape($anchor))).Count -ne 1){throw 'Presentation renderer trace anchor mismatch'}
 $bp=$bp.Replace($anchor,"}catch(error){try{window.parent.__fieldPresentationTrace?.('renderer-error',String(error?.name||'Error')+': '+String(error?.message||'').slice(0,240))}catch{};send('tt-present-error'")
 $entry.Delete();$entry=$presentZip.CreateEntry($key);$stream=$entry.Open()
 try{$bytes=$utf8.GetBytes($bp);$stream.Write($bytes,0,$bytes.Length)}finally{$stream.Dispose()}
}finally{$presentZip.Dispose()}
if($OnlineCandidate){
 $inbox=Join-Path $runtime 'seating-inbox.html';$d=[IO.File]::ReadAllText($inbox)
 $old="const ALLOWED=['https://xkdtndbrwk111-prog.github.io','http://127.0.0.1:4188','http://localhost:4188'];"
 if(([regex]::Matches($d,[regex]::Escape($old))).Count -ne 1){throw 'Inbox origin anchor mismatch'}
 [IO.File]::WriteAllText($inbox,$d.Replace($old,"const ALLOWED=['https://xkdtndbrwk111-prog.github.io'];"),$utf8)
 Write-Host 'PASS online payload retains original public game and exact public inbox origin'
}else{
$miniSource=Join-Path $repo 'reviewed-minigames'
$miniSha=git -C $miniSource rev-parse HEAD
if($miniSha -cne '51c195b9cd87a63c96944f547ad307e07d7eac40'){throw 'Mini-game pin mismatch'}
$mini=[IO.File]::ReadAllText((Join-Path $miniSource 'index.html'))
$miniOld="const DASHBOARD_ORIGIN='http://127.0.0.1:17439';"
if(([regex]::Matches($mini,[regex]::Escape($miniOld))).Count -ne 1){throw 'Game origin anchor missing or ambiguous'}
$mini=$mini.Replace($miniOld,"const DASHBOARD_ORIGIN='http://127.0.0.1:17451';")
if($mini.Contains('127.0.0.1:17439')){throw 'Game operational origin remains'}
$gameZip=[IO.Compression.ZipFile]::Open((Join-Path $bin 'field-game.zip'),[IO.Compression.ZipArchiveMode]::Create)
try{
 $entry=$gameZip.CreateEntry('index.html');$stream=$entry.Open()
 try{$bytes=$utf8.GetBytes($mini);$stream.Write($bytes,0,$bytes.Length)}finally{$stream.Dispose()}
}finally{$gameZip.Dispose()}
$dash=Join-Path $runtime 'dashboard.html';$d=[IO.File]::ReadAllText($dash)
$old="const miniOrigin='https://xkdtndbrwk111-prog.github.io',miniUrl=miniOrigin+'/hoja-minigames/?mode=board&embed=dashboard&coin=4';"
if(([regex]::Matches($d,[regex]::Escape($old))).Count -ne 1){throw 'Board game origin anchor mismatch'}
[IO.File]::WriteAllText($dash,$d.Replace($old,$old.Replace('https://xkdtndbrwk111-prog.github.io','http://127.0.0.1:4189')),$utf8)
# The ledger and routine-stop channel must use the same exact game origin
# as the dashboard ready/close channel. Never loosen event.source checks.
$coinsUi=Join-Path $runtime 'coins-ui.js';$c=[IO.File]::ReadAllText($coinsUi)
$gameOrigin='https://xkdtndbrwk111-prog.github.io'
if(([regex]::Matches($c,[regex]::Escape($gameOrigin))).Count -ne 3){throw 'Coin and routine game origin anchors changed'}
[IO.File]::WriteAllText($coinsUi,$c.Replace($gameOrigin,'http://127.0.0.1:4189'),$utf8)
$inbox=Join-Path $runtime 'seating-inbox.html';$d=[IO.File]::ReadAllText($inbox)
$old="const ALLOWED=['https://xkdtndbrwk111-prog.github.io','http://127.0.0.1:4188','http://localhost:4188'];"
if(([regex]::Matches($d,[regex]::Escape($old))).Count -ne 1){throw 'Inbox origin anchor mismatch'}
[IO.File]::WriteAllText($inbox,$d.Replace($old,"const ALLOWED=['http://127.0.0.1:4188'];"),$utf8)
$managerZip=[IO.Compression.ZipFile]::Open((Join-Path $bin 'field-manager.zip'),[IO.Compression.ZipArchiveMode]::Create)
try{
 $paths=@(git -C $repo ls-files seating shared classroom/host classroom/grades classroom/survey classroom/student classroom/life assets/hub/favicon.svg usage-stats.js)
 foreach($rel in $paths){
  if($rel -cnotmatch '^[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*$' -or $rel.Contains('..') -or $rel -notmatch '\.(html|js|mjs|css|json|png|webp|svg|jpg|jpeg|woff|woff2|txt)$'){continue}
  $p=Join-Path $repo $rel
  if($rel -eq 'usage-stats.js'){$bytes=$utf8.GetBytes('// Field candidate: no public usage telemetry.')}
  elseif($rel -match '\.(html|js|mjs|css|json)$'){
   $v=[IO.File]::ReadAllText($p)
   $v=$v.Replace('http://127.0.0.1:17439','http://127.0.0.1:17451').Replace('http://localhost:17439','http://127.0.0.1:17451')
   if($v -match '(127\.0\.0\.1|localhost):17439'){throw "Manager operational origin remains: $rel"}
   $bytes=$utf8.GetBytes($v)
  }else{$bytes=[IO.File]::ReadAllBytes($p)}
  $entry=$managerZip.CreateEntry($rel);$stream=$entry.Open()
  try{$stream.Write($bytes,0,$bytes.Length)}finally{$stream.Dispose()}
 }
}finally{$managerZip.Dispose()}
Write-Host 'PASS pinned manager/game packaged with separate origins; original repository files unchanged'
}

$sdkRoot=Join-Path $env:RUNNER_TEMP ('pilot-sdk-'+[guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $sdkRoot|Out-Null
$version='1.0.2903.40';$archive=Join-Path $sdkRoot 'sdk.zip'
Invoke-WebRequest -UseBasicParsing -Uri "https://api.nuget.org/v3-flatcontainer/microsoft.web.webview2/$version/microsoft.web.webview2.$version.nupkg" -OutFile $archive
Write-Host "WebView2 SDK $version SHA256 $((Get-FileHash -LiteralPath $archive).Hash)"
Expand-Archive -LiteralPath $archive -DestinationPath (Join-Path $sdkRoot 'sdk')
$core=Get-ChildItem (Join-Path $sdkRoot 'sdk/lib') -Recurse -Filter Microsoft.Web.WebView2.Core.dll|Where-Object {$_.Directory.Name -match '^net4'}|Select-Object -First 1
if(!$core){throw 'SDK core missing'}
$win=Join-Path $core.Directory.FullName 'Microsoft.Web.WebView2.WinForms.dll'
$loader=Get-ChildItem (Join-Path $sdkRoot 'sdk') -Recurse -Filter WebView2Loader.dll|Where-Object {$_.FullName -match '[\\/]x64[\\/]'}|Select-Object -First 1
if(!$loader -or !(Test-Path -LiteralPath $win)){throw 'SDK dependencies missing'}
Copy-Item -LiteralPath $core.FullName,$win,$loader.FullName -Destination $bin
foreach($license in @(Get-ChildItem (Join-Path $sdkRoot 'sdk') -File|Where-Object {$_.Name -match '^(LICENSE|ThirdPartyNotices)'})){Copy-Item -LiteralPath $license.FullName -Destination $bin}
$csc="$env:WINDIR\Microsoft.NET\Framework64\v4.0.30319\csc.exe"
# Build the corrected reader only for this field candidate. The archived
# production reader and lab gate remain unchanged. Pin the generated bundle
# in the corresponding server executable rather than disabling hash checks.
$readerBundle=Join-Path $runtime 'asset-book-reader-host.zip'
$readerStage=Join-Path $sdkRoot 'field-reader'
[IO.Compression.ZipFile]::ExtractToDirectory($readerBundle,$readerStage)
$readerExe=Join-Path $readerStage 'BookReader.exe'
& $csc /nologo /codepage:65001 /target:exe /platform:x64 "/out:$readerExe" "/reference:$readerStage\Microsoft.Web.WebView2.Core.dll" "/reference:$readerStage\Microsoft.Web.WebView2.WinForms.dll" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Web.Extensions.dll (Join-Path $repo 'tools/multimedia/book-reader-host.cs')
if($LASTEXITCODE -ne 0){throw 'Field reader build failed'}
Remove-Item -LiteralPath $readerBundle -Force
[IO.Compression.ZipFile]::CreateFromDirectory($readerStage,$readerBundle)
$readerHash=(Get-FileHash -LiteralPath $readerBundle -Algorithm SHA256).Hash.ToLowerInvariant()
$serverSource=Join-Path $sdkRoot 'native-read-server.field.cs'
$serverCode=[IO.File]::ReadAllText((Join-Path $PSScriptRoot 'native-read-server.cs'))
$oldHash='20666e7d2c9fc7e28c89f4827258dbcd145f0f39176ea5d16335db8f4b473f6c'
if(([regex]::Matches($serverCode,$oldHash)).Count -ne 1){throw 'Field reader hash anchor mismatch'}
[IO.File]::WriteAllText($serverSource,$serverCode.Replace($oldHash,$readerHash),$utf8)
Write-Host "PASS field-only reader bundle pinned SHA256 $readerHash"
if($env:GITHUB_ACTIONS -eq 'true'){
 $fixture=Join-Path $sdkRoot 'field-reader-menu-fixture'
 [IO.Compression.ZipFile]::ExtractToDirectory($readerBundle,$fixture)
 [IO.File]::WriteAllText((Join-Path $fixture 'request.json'),(ConvertTo-Json -Compress @{url='https://canva.link/9qxk3zuhh93ts2s';title='Almond';interactive=1;pages=410;start=25;saved=25}),$utf8)
 $stdout=Join-Path $fixture 'stdout.txt';$stderr=Join-Path $fixture 'stderr.txt'
 $probe=Start-Process -FilePath (Join-Path $fixture 'BookReader.exe') -ArgumentList ('--self-test "'+$fixture+'"') -RedirectStandardOutput $stdout -RedirectStandardError $stderr -PassThru
 $null=$probe.Handle
 # The long interactive self-test drives real WebView2 input and verifies
 # both ends of the expanded page range. Keep an outer bound above the
 # fixture's 90-second watchdog, not a retry or a weakened assertion.
 if(!$probe.WaitForExit(110000)){try{$probe.Kill();$probe.WaitForExit()}catch{};throw 'Field reader presentation fixture timed out'}
 $report=Get-Content -LiteralPath $stdout -Raw;Write-Host $report
 $exit=$probe.ExitCode;Write-Host "Candidate reader exit=$exit"
 if(Test-Path (Join-Path $fixture 'state.json')){Get-Content -LiteralPath (Join-Path $fixture 'state.json') -Raw}
 if($exit -ne 0 -or $report -notmatch 'HOST PRESENTATION MENU FULLSCREEN FIXTURE PASS'){Get-Content -LiteralPath $stderr;throw "Field reader presentation fixture failed: exit=$exit"}
 $state=Get-Content -LiteralPath (Join-Path $fixture 'state.json') -Raw|ConvertFrom-Json
 if(!$state.bookmarkValid -or $state.saved -ne 25){throw 'Field reader bookmark regression'}
 Write-Host 'PASS candidate reader automatic presentation and bookmark fixture'
}
$serverDefines='NATIVE_FIELD_PILOT';$hostDefines='NATIVE_FIELD_PILOT,NATIVE_STORAGE_LAB,NATIVE_SHARE_LAB,NATIVE_DATA_LAB,NATIVE_AUDIO_LAB,NATIVE_PHOTO_LAB,NATIVE_BACKUP_LAB'
if($OnlineCandidate){$serverDefines+=',NATIVE_ONLINE_PILOT';$hostDefines+=',NATIVE_ONLINE_PILOT'}
& $csc /nologo /codepage:65001 "/define:$serverDefines" /target:exe /platform:x64 "/out:$bin\HOJA-Native-Server.exe" /reference:System.Web.Extensions.dll /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.IO.Compression.dll /reference:System.IO.Compression.FileSystem.dll $serverSource
if($LASTEXITCODE -ne 0){throw 'Field server build failed'}
if($OnlineCandidate -and $env:GITHUB_ACTIONS -eq 'true'){
 & (Join-Path $bin 'HOJA-Native-Server.exe') --lab-media-native-selftest
 if($LASTEXITCODE -ne 0){throw 'Native media helper test failed'}
}
if(!$OnlineCandidate){
& $csc /nologo /codepage:65001 /target:exe /platform:x64 "/out:$bin\HOJA-Field-Static.exe" /reference:System.IO.Compression.dll /reference:System.IO.Compression.FileSystem.dll (Join-Path $PSScriptRoot 'field-static-server.cs')
if($LASTEXITCODE -ne 0){throw 'Field static server build failed'}
}

& $csc /nologo /codepage:65001 "/define:$hostDefines" /target:winexe /platform:x64 /main:NativeBoardLaunch "/out:$bin\HOJA-Native-Launch-Lab.exe" "/win32icon:$(Join-Path $source 'hoja.ico')" "/reference:$bin\Microsoft.Web.WebView2.Core.dll" "/reference:$bin\Microsoft.Web.WebView2.WinForms.dll" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Web.Extensions.dll (Join-Path $PSScriptRoot 'host.cs') (Join-Path $PSScriptRoot 'native-launch.cs') (Join-Path $PSScriptRoot 'native-share-input.cs') (Join-Path $PSScriptRoot 'field-provider-policy.cs')
if($LASTEXITCODE -ne 0){throw 'Field host build failed'}
# Independently compiled CI-only host: never part of the signed/installed payload.
if($OnlineCandidate -and $env:GITHUB_ACTIONS -eq 'true'){
 $migrationTest=$Output+'-migration-test'
 New-Item -ItemType Directory -Path $migrationTest -Force|Out-Null
 foreach($name in @('Microsoft.Web.WebView2.Core.dll','Microsoft.Web.WebView2.WinForms.dll','WebView2Loader.dll')){Copy-Item -LiteralPath (Join-Path $bin $name) -Destination $migrationTest}
 Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'migration-transfer.js') -Destination $migrationTest
 & $csc /nologo /codepage:65001 "/define:$hostDefines,NATIVE_FIELD_MIGRATION_TEST" /target:winexe /platform:x64 /main:NativeBoardLaunch "/out:$migrationTest\HOJA-Migration-Test.exe" "/reference:$migrationTest\Microsoft.Web.WebView2.Core.dll" "/reference:$migrationTest\Microsoft.Web.WebView2.WinForms.dll" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Web.Extensions.dll (Join-Path $PSScriptRoot 'host.cs') (Join-Path $PSScriptRoot 'native-launch.cs') (Join-Path $PSScriptRoot 'native-share-input.cs') (Join-Path $PSScriptRoot 'field-provider-policy.cs')
 if($LASTEXITCODE -ne 0){throw 'Online migration test host build failed'}
 & $csc /nologo /codepage:65001 /target:exe /platform:x64 "/out:$migrationTest\HOJA-Legacy-Export-Test.exe" /reference:System.Web.Extensions.dll (Join-Path $PSScriptRoot 'legacy-browser-export.cs')
 if($LASTEXITCODE -ne 0){throw 'Native legacy export test build failed'}
 Write-Host 'PASS isolated native export and migration test hosts compiled outside package'
}
$policyTest=Join-Path $sdkRoot 'field-policy-test.exe'
& $csc /nologo /codepage:65001 /define:FIELD_POLICY_TEST /target:exe "/out:$policyTest" (Join-Path $PSScriptRoot 'field-provider-policy.cs')
if($LASTEXITCODE -ne 0){throw 'Field policy compile failed'}
& $policyTest
if($LASTEXITCODE -ne 0){throw 'Field policy test failed'}

if($OnlineCandidate){
 # Package-contained, CI-gated migration helpers. Manifest generation below
 # includes these binaries and the exact transfer script in the fixed inventory.
 Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'migration-transfer.js') -Destination $bin
 & $csc /nologo /codepage:65001 "/define:$hostDefines,NATIVE_FIELD_MIGRATION_TEST,NATIVE_FIELD_IMPORT_ONLY" /target:winexe /platform:x64 /main:NativeBoardLaunch "/out:$bin\HOJA-Migration.exe" "/reference:$bin\Microsoft.Web.WebView2.Core.dll" "/reference:$bin\Microsoft.Web.WebView2.WinForms.dll" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Web.Extensions.dll (Join-Path $PSScriptRoot 'host.cs') (Join-Path $PSScriptRoot 'native-launch.cs') (Join-Path $PSScriptRoot 'native-share-input.cs') (Join-Path $PSScriptRoot 'field-provider-policy.cs') (Join-Path $PSScriptRoot 'migration-transaction-guard.cs')
 if($LASTEXITCODE -ne 0){throw 'Packaged migration host build failed'}
 & $csc /nologo /codepage:65001 /define:NATIVE_PACKAGED_EXPORT /target:exe /platform:x64 "/out:$bin\HOJA-Legacy-Export.exe" /reference:System.Web.Extensions.dll (Join-Path $PSScriptRoot 'legacy-browser-export.cs') (Join-Path $PSScriptRoot 'migration-transaction-guard.cs')
 if($LASTEXITCODE -ne 0){throw 'Packaged legacy export build failed'}
 & $csc /nologo /codepage:65001 /target:winexe /platform:x64 "/out:$Output\Setup.exe" "/win32icon:$(Join-Path $source 'hoja.ico')" /reference:System.Windows.Forms.dll /reference:System.Drawing.dll /reference:System.Management.dll /main:OnlineNativeStart /reference:System.Web.Extensions.dll (Join-Path $PSScriptRoot 'online-native-start.cs') (Join-Path $PSScriptRoot 'native-update-kernel.cs')
 if($LASTEXITCODE -ne 0){throw 'Native setup build failed'}
}
$payload=Join-Path $Output 'payload'
$inventory=@(Get-ChildItem -LiteralPath $payload -File -Recurse|Sort-Object FullName|ForEach-Object {@{path=$_.FullName.Substring($payload.Length+1).Replace('\','/');bytes=$_.Length;sha256=(Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant()}})
$profile=if($OnlineCandidate){'online'}else{'isolated'}
@{schema='HOJA-FIELD-PILOT-1';version='1.66.43-field-a1';profile=$profile;source=(git -C $repo rev-parse HEAD);files=$inventory}|ConvertTo-Json -Depth 5|Set-Content -LiteralPath (Join-Path $Output 'manifest.json') -Encoding UTF8
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'field-pilot-launch.ps1') -Destination (Join-Path $Output 'Start-Pilot.ps1')
$readme=if($OnlineCandidate){'online-native-readme.md'}else{'field-pilot-readme.md'}
Copy-Item -LiteralPath (Join-Path $PSScriptRoot $readme) -Destination (Join-Path $Output 'READ-ME.md')
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'field-acceptance.md') -Destination (Join-Path $Output 'FIELD-ACCEPTANCE.md')
Write-Host "PASS field package staged, files=$($inventory.Count)"

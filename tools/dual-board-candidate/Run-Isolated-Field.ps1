# Test-only supervisor, NOT the PowerShell edition of HOJA Board.
# It never installs, updates, kills an unrelated process, or edits the production profile.
param([ValidateSet('window','wallpaper')][string]$Mode='window',[switch]$CiSmoke,[string]$CiRealHostInfo,[switch]$SyntheticRoster)
if(($CiSmoke -or $CiRealHostInfo) -and $env:GITHUB_ACTIONS -cne 'true'){throw 'CI smoke only'}
if($CiRealHostInfo -and !$CiSmoke){throw 'real-host test is CI only'}
if($CiRealHostInfo -and $SyntheticRoster){throw 'Choose either CI roster or field roster'}
$ErrorActionPreference='Stop'
$kit=Split-Path -Parent $PSCommandPath
$base=Join-Path $kit 'payload'
$meta=Get-Content -LiteralPath (Join-Path $kit 'field-inventory.json') -Raw|ConvertFrom-Json
if($meta.kind -cne 'isolated-field-test-NOT-RELEASE' -or $meta.publishReady -ne $false){throw 'Not an isolated field kit'}
$seen=@{}
foreach($f in $meta.files){
 if($f.path -cnotmatch '^[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*$' -or $f.path.Split('/') -contains '..' -or $seen.ContainsKey($f.path)){throw 'Invalid inventory'}
 $seen[$f.path]=$true
 $file=Get-Item -LiteralPath (Join-Path $base $f.path)
 if($file.PSIsContainer -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $file.Length -ne $f.bytes -or (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant() -cne $f.sha256){throw 'Payload hash mismatch'}
}
$actual=@(Get-ChildItem -LiteralPath $base -Recurse -File -Force)
if($actual.Count -ne $seen.Count){throw 'Payload inventory count mismatch'}
foreach($file in $actual){$rel=$file.FullName.Substring($base.Length+1).Replace('\','/');if(!$seen.ContainsKey($rel)){throw 'Unexpected payload file'}}
if(Get-NetTCPConnection -LocalPort 17439 -State Listen -ErrorAction SilentlyContinue){throw 'Port 17439 is occupied. Close the current HOJA Board normally; no process was stopped.'}
$root=Join-Path ([IO.Path]::GetTempPath()) ('hoja-webview-lab-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $root|Out-Null
Copy-Item -LiteralPath (Join-Path $base 'bin'),(Join-Path $base 'local') -Destination $root -Recurse
foreach($name in @('field-pilot.flag','field-online.flag','coin-write-fixture.flag','media-read-fixture.flag','media-write-fixture.flag','multigame-candidate.flag')){[IO.File]::WriteAllText((Join-Path $root $name),'isolated-field-test')}
$oldLocal=$env:LOCALAPPDATA;$oldRoot=$env:HOJA_LAB_ROOT;$oldReal=$env:HOJA_CI_REAL_HOST_INFO
if($CiRealHostInfo){$env:HOJA_CI_REAL_HOST_INFO=(Get-Item -LiteralPath $CiRealHostInfo).FullName;foreach($name in @('multigame-ci-paired.flag','multigame-ci-real-host.flag')){[IO.File]::WriteAllText((Join-Path $root $name),'ci-only')}}
if($CiRealHostInfo){
 $fixture=Get-Content -LiteralPath $CiRealHostInfo -Raw|ConvertFrom-Json
 if($fixture.linkedRoster -ceq 'true'){
  $n=[int]$fixture.seats;if($n -ne 2 -and $n -ne 20 -and $n -ne 22){throw 'Invalid synthetic roster size'}
  $rows=@(for($i=0;$i -lt 25;$i++){ @{id="fixture-$i";number=(3*($i+1));name=$(if($i%2){'가상학생나'}else{'가상학생가'});gender='none';excluded=$false} })
  [IO.File]::WriteAllText((Join-Path $root 'local/TeacherToolsLocal/seating.json'),(@{classId='class-1';className='시험 1반';roster=$rows}|ConvertTo-Json -Depth 6 -Compress),[Text.UTF8Encoding]::new($false))
 }
}
if($SyntheticRoster){
 # The root was freshly created by this script; never touch an installed profile.
 . (Join-Path $kit 'New-SyntheticRoster.ps1')
 $roster=New-HojaFieldRoster
 [IO.File]::WriteAllText((Join-Path $root 'local/TeacherToolsLocal/seating.json'),($roster|ConvertTo-Json -Depth 6 -Compress),[Text.UTF8Encoding]::new($false))
 Write-Host 'Synthetic field-class roster: 25 entries; select at most 22. No classroom data.'
}
$server=$null;$board=$null
function Ready($p,$file,[int]$seconds){
 $t=[Diagnostics.Stopwatch]::StartNew()
 while(!(Test-Path -LiteralPath $file)){if($p.HasExited){throw ('Owned process exited '+$p.ExitCode)};if($t.Elapsed.TotalSeconds -gt $seconds){throw 'Readiness timeout'};Start-Sleep -Milliseconds 200}
}
function StopOwned($p,$flag){
 if(!$p){return}
 try{if(!$p.HasExited){[IO.File]::WriteAllText((Join-Path $root $flag),'stop');if(!$p.WaitForExit(20000)){$p.Kill();$p.WaitForExit(5000)|Out-Null}}}finally{$p.Dispose()}
}
try{
 $env:LOCALAPPDATA=Join-Path $root 'local';$env:HOJA_LAB_ROOT=$root
 Write-Host "ISOLATED TEST ONLY: $root"
 $server=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Server.exe') -ArgumentList '--lab-coin-server' -WorkingDirectory $root -PassThru -NoNewWindow
 Ready $server (Join-Path $root 'native-read-server.ready') 30
 $owner=@(Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 17439 -State Listen)
 if($owner.Count -ne 1 -or $owner[0].OwningProcess -ne $server.Id -or (Get-Content -LiteralPath (Join-Path $root 'native-read-server.ready') -Raw).Trim() -ne "$($server.Id)"){throw 'Server ownership verification failed'}
 $board=Start-Process -FilePath (Join-Path $root 'bin/HOJA-Native-Launch-Lab.exe') -ArgumentList "--lab-launch $Mode" -WorkingDirectory $root -PassThru
 Ready $board (Join-Path $root 'native-launch.ready') 520
 if($CiRealHostInfo){$proof=(Get-Content -LiteralPath (Join-Path $root 'multigame-ci-smoke.result') -Raw).Trim();if($proof -cne 'PASS actual Windows dashboard + actual P5 + actual game host + QR-decoded synthetic students + durable final display'){throw 'actual host proof missing'};Write-Host $proof}
 $ready=(Get-Content -LiteralPath (Join-Path $root 'native-launch.ready') -Raw).Trim().Split(' ')
 if($ready.Count -ne 3 -or $ready[0] -ne $Mode -or $ready[1] -ne "$($board.Id)"){throw 'Board ownership verification failed'}
 Write-Host 'Native board ready. Close it through the tray to end the test.'
 if($CiSmoke){[IO.File]::WriteAllText((Join-Path $root 'native-launch.stop'),'stop')}
 while(!$board.WaitForExit(250)){if($server.HasExited){throw 'Owned local server exited'}}
 if($board.ExitCode -ne 0){throw ('Board exit '+$board.ExitCode)}
}finally{
 StopOwned $board 'native-launch.stop';StopOwned $server 'native-read-server.stop'
 $env:LOCALAPPDATA=$oldLocal;$env:HOJA_LAB_ROOT=$oldRoot;$env:HOJA_CI_REAL_HOST_INFO=$oldReal
 if($CiRealHostInfo){Get-Content -LiteralPath (Join-Path $root 'native-launch.result') -ErrorAction SilentlyContinue}
 if($CiSmoke){Remove-Item -LiteralPath $root -Recurse -Force -ErrorAction SilentlyContinue}else{Write-Host "Test root retained for evidence only: $root"}
}

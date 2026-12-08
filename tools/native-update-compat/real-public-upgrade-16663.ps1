$ErrorActionPreference='Stop'
$d=Join-Path $env:RUNNER_TEMP 'real-upgrade-62'
New-Item -ItemType Directory $d|Out-Null
$archive='stable/native-v1/HOJA-NativeOnly-1.66.62.zip'
if((Get-FileHash $archive).Hash.ToLowerInvariant() -ne 'da2552950548e7d22df2a15ca035c24e9bc0612208c67be80bad467130668143'){throw 'old installer hash'}
Expand-Archive $archive "$d/old"
$env:LOCALAPPDATA="$d/profile"
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
$root="$env:LOCALAPPDATA/TeacherToolsWebView2OnlinePilotNative/hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1"
function Wait-Condition($check,[int]$seconds,[string]$label){
 $end=(Get-Date).AddSeconds($seconds)
 do {if(& $check){return};Start-Sleep -Milliseconds 500}while((Get-Date) -lt $end)
 throw "Timed out: $label"
}
function Status {
 try {Invoke-RestMethod -Uri 'http://127.0.0.1:17439/api/update/status' -Headers @{'Sec-Fetch-Site'='same-origin'} -TimeoutSec 3}catch{$null}
}
function VersionNow {
 if(Test-Path "$root/local/TeacherToolsLocal/release.json"){(Get-Content "$root/local/TeacherToolsLocal/release.json" -Raw|ConvertFrom-Json).version}
}
function Diagnostics {
 foreach($name in @('native-update-status.txt','native-update-checked.txt','native-update-diagnostic.log','native-start-smoke.result','native-launch.result','native-recovery.result')){if(Test-Path "$root/$name"){Write-Host "$name";Get-Content "$root/$name" -Tail 20|Write-Host}}
}
$p=$null
try{
 $p=Start-Process "$d/old/Setup.exe" -ArgumentList '--ci-smoke window' -PassThru
 if(!$p.WaitForExit(120000)-or$p.ExitCode-ne 0){throw 'baseline smoke'}
 if((VersionNow)-ne '1.66.62'){throw 'baseline version'}
 Set-Content "$root/native-auto-update.txt" 'off' -NoNewline
 Set-Content "$root/local/TeacherToolsLocal/native-test-data.keep" 'test-data-preserved' -NoNewline
 $p=Start-Process "$root/Setup.exe" -ArgumentList '--start' -PassThru
 Wait-Condition { (Status).current -eq '1.66.62' } 120 '1.66.62 running'
 $state=Status
 Write-Host "Before: version=$($state.current), status=$($state.status)"
 $post=Invoke-RestMethod -Method Post -Uri 'http://127.0.0.1:17439/api/update/apply' -Headers @{'Sec-Fetch-Site'='same-origin';'Origin'='http://127.0.0.1:17439';'X-TT-Update-Token'=$state.token} -TimeoutSec 10
 if(!$post.manualQueued){throw 'manual request not queued'}
 Wait-Condition { (VersionNow)-eq '1.66.63' -and (Test-Path "$root/native-update-status.txt") -and (Get-Content "$root/native-update-status.txt" -Raw).Trim()-eq 'updated-1.66.63' } 180 'real public upgrade and board readiness'
 Wait-Condition { (Status).current -eq '1.66.63' } 60 'updated server'
 if((Get-Content "$root/local/TeacherToolsLocal/native-test-data.keep" -Raw)-ne 'test-data-preserved'){throw 'data loss'}
 Write-Host 'PASS actual 1.66.62 Setup.exe manual request to public production-signed 1.66.63, real board restart and preserved sentinel'
}finally{
 Diagnostics
 if($p -and !$p.HasExited){if(Test-Path $root){Set-Content "$root/native-launch.stop" 'stop' -NoNewline};if(!$p.WaitForExit(15000)){$p.Kill()}}
}

param([Parameter(Mandatory=$true)][string]$Setup,[Parameter(Mandatory=$true)][string]$Test)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true'){throw 'CI only'}
$prior=$env:LOCALAPPDATA
$env:LOCALAPPDATA=Join-Path $env:RUNNER_TEMP ('native-start-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory $env:LOCALAPPDATA|Out-Null
function Invoke-Owned([string]$Exe,[string[]]$Arguments){
 if(!$Arguments -or $Arguments.Count -lt 1){throw 'missing CI arguments'}
 $p=Start-Process $Exe -ArgumentList $Arguments -PassThru -NoNewWindow
 try{if(!$p.WaitForExit(120000)){$p.Kill();throw 'fixture timeout'};return $p.ExitCode}finally{$p.Dispose()}
}
try{
 if((Invoke-Owned -Exe $Setup -Arguments @('--ci-smoke','window')) -ne 0){throw 'signed75 install'}
 $root=Join-Path $env:LOCALAPPDATA 'TeacherToolsWebView2OnlinePilotNative\hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1'
 $profile=Join-Path $root 'multigame-native-profile'
 $runtime=Join-Path $root 'local\TeacherToolsLocal'
 $external=Join-Path $env:LOCALAPPDATA 'external-keep.txt'
 $backup=Join-Path (Split-Path $root) 'native-migration-74-backup'
 New-Item -ItemType Directory $profile,$backup|Out-Null
 $targets=@("$profile\board.dat","$profile\intent.dat","$profile\native-owner.lock","$root\native-multigame.log","$root\multigame-candidate.flag","$runtime\seating.json","$runtime\coins.log")
 foreach($p in $targets){[IO.File]::WriteAllText($p,'synthetic fixture only')}
 [IO.File]::WriteAllText($external,'external keep')
 [IO.File]::WriteAllText("$backup\keep.txt",'backup keep')
 $setupHash=(Get-FileHash "$root\Setup.exe").Hash
 $dashboardHash=(Get-FileHash "$runtime\dashboard.html").Hash
 # Preflight all paths must finish before any data removal.
 Remove-Item -LiteralPath "$root\native-multigame.log"
 New-Item -ItemType Directory "$root\native-multigame.log"|Out-Null
 if((Invoke-Owned -Exe $Test -Arguments @('--ci-scope76-reset')) -eq 0){throw 'wrong type accepted'}
 foreach($p in $targets){if(!(Test-Path -LiteralPath $p)){throw 'preflight mutated profile'}}
 if(Test-Path "$root\native-privacy-reset.pending"){throw 'preflight wrote marker'}
 Remove-Item -LiteralPath "$root\native-multigame.log"
 [IO.File]::WriteAllText("$root\native-multigame.log",'synthetic fixture only')
 Write-Host 'PASS wrong-type preflight denied without deleting any classroom data'
 # The reviewed reset routine already provides an isolated interruption hook.
 $env:HOJA_CI_RESET_FAIL='kill-after-first-delete'
 try{if((Invoke-Owned -Exe $Test -Arguments @('--ci-scope76-reset')) -eq 0){throw 'interruption did not occur'}}finally{Remove-Item Env:HOJA_CI_RESET_FAIL -ErrorAction SilentlyContinue}
 if(!(Test-Path "$root\native-privacy-reset.pending")){throw 'durable pending marker missing'}
 if((Invoke-Owned -Exe $Test -Arguments @('--ci-scope76-reset')) -ne 0){throw 'reset recovery'}
 foreach($p in $targets){if(Test-Path -LiteralPath $p){throw 'target remains'}}
 if((Test-Path $profile) -or (Test-Path "$root\native-privacy-reset.pending")){throw 'profile or marker remains'}
 if((Get-Content -Raw $external) -cne 'external keep' -or (Get-Content -Raw "$backup\keep.txt") -cne 'backup keep'){throw 'external or backup modified'}
 if((Get-FileHash "$root\Setup.exe").Hash -cne $setupHash -or (Get-FileHash "$runtime\dashboard.html").Hash -cne $dashboardHash){throw 'signed program changed'}
 Write-Host 'PASS interrupted reset resumed, local credentials/intent and classroom data removed, backup/external files and signed program intact'
}finally{$env:LOCALAPPDATA=$prior}

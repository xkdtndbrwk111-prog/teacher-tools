param([Parameter(Mandatory=$true)][string]$Dashboard)
$ErrorActionPreference='Stop'
$utf8=[Text.UTF8Encoding]::new($false,$true)
$d=[IO.File]::ReadAllText($Dashboard,$utf8)
$rules=ConvertFrom-Json ([IO.File]::ReadAllText((Join-Path $PSScriptRoot 'field-dashboard-overlay.json'),$utf8))
if(@($rules).Count -ne 12){throw 'Unexpected field overlay rule count'}
foreach($rule in $rules){
 $old=[string]$rule.old;$new=[string]$rule.new
 if(!$old -or ([regex]::Matches($d,[regex]::Escape($old))).Count -ne 1){throw ('Field overlay anchor mismatch: '+$old.Substring(0,[Math]::Min(90,$old.Length)))}
 $d=$d.Replace($old,$new)
}
[IO.File]::WriteAllText($Dashboard,$d,$utf8)
Write-Host 'PASS field dashboard overlay: scene recovery, media focus and reader diagnostics'

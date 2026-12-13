$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'New-SyntheticRoster.ps1')
$r=New-HojaFieldRoster
if($r.classId -cne 'field-class' -or $r.className -cne '시험 학급'){throw 'pair class mismatch'}
if($r.roster.Count -ne 25){throw 'roster size'}
if(@($r.roster.number|Sort-Object -Unique).Count -ne 25 -or @($r.roster.id|Sort-Object -Unique).Count -ne 25){throw 'duplicate number or ID'}
if(($r.roster.number|Measure-Object -Minimum -Maximum).Minimum -ne 3 -or ($r.roster.number|Measure-Object -Minimum -Maximum).Maximum -ne 75){throw 'sparse number range'}
if(@($r.roster.name|Sort-Object -Unique).Count -ne 2){throw 'duplicate names fixture'}
if(@($r.roster|Where-Object {$_.excluded -or $_.name -notmatch '^가상학생[가나]$'}).Count -ne 0){throw 'non-synthetic row'}
$tokens=$null;$errors=$null
[System.Management.Automation.Language.Parser]::ParseFile((Join-Path $PSScriptRoot 'Run-Isolated-Field.ps1'),[ref]$tokens,[ref]$errors)|Out-Null
if($errors.Count){throw 'wrapper parse failed'}
Write-Host 'PASS synthetic field roster, sparse numbers, duplicate names, wrapper syntax'

# Windows PowerShell 5.1, local explicit approval only.
param([Parameter(Mandatory=$true)][string]$TrialRoot,[Parameter(Mandatory=$true)][string]$AdbPath,
 [Parameter(Mandatory=$true)][uint32]$AdbPid,[Parameter(Mandatory=$true)][string]$AdbSha256,
 [Parameter(Mandatory=$true)][string]$Serial,[int]$AdbPort=5037)
$ErrorActionPreference='Stop'
$kit=Split-Path -Parent $PSCommandPath
$adb=(Get-Item -LiteralPath $AdbPath).FullName
if((Get-FileHash -LiteralPath $adb -Algorithm SHA256).Hash.ToLowerInvariant() -cne $AdbSha256.ToLowerInvariant()){throw 'Approved ADB SHA mismatch'}
if((Get-AuthenticodeSignature -LiteralPath $adb).Status -ne 'Valid'){throw 'ADB signature not valid'}
& "$kit/Check-FieldRoot.ps1" -TrialRoot $TrialRoot -Mode Prepare
if(!$?){throw 'Private root rejected'}
$py=(Get-Command python.exe -ErrorAction Stop).Source
& $py "$kit/field_pair.py" --root $TrialRoot --adb-path $adb --adb-pid $AdbPid --adb-pin $AdbSha256.ToLowerInvariant() --adb-port $AdbPort --serial $Serial
if($LASTEXITCODE -ne 0){throw 'Field pairing HOLD; no automatic retry'}

& "$kit/Check-FieldRoot.ps1" -TrialRoot $TrialRoot -Mode CheckPair

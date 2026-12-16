# Windows PowerShell 5.1 ACL regression in a synthetic fresh temp root.
$ErrorActionPreference='Stop'
$root=Join-Path ([IO.Path]::GetTempPath()) ('hoja-webview-lab-'+[Guid]::NewGuid().ToString('N'))
$sid=[Security.Principal.WindowsIdentity]::GetCurrent().User
function New-Private([string]$path){
 $a=New-Object Security.AccessControl.DirectorySecurity
 $a.SetOwner($sid);$a.SetAccessRuleProtection($true,$false)
 $a.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','ContainerInherit,ObjectInherit','None','Allow')))
 [IO.Directory]::CreateDirectory($path,$a)|Out-Null
}
try {
 New-Private $root
 New-Private (Join-Path $root 'dual-native-profile')
 foreach($n in 'dual-kit.identity','dual-transport-trial.flag'){[IO.File]::WriteAllText((Join-Path $root $n),'fixture')}
 & "$PSScriptRoot/Check-FieldRoot.ps1" -TrialRoot $root -Mode Prepare
 $caught=$false
 try{& "$PSScriptRoot/Check-FieldRoot.ps1" -TrialRoot $root -Mode Prepare}catch{$caught=$true}
 if(!$caught){throw 'Existing staging accepted'}
 $dir=Join-Path $root 'field-inputs'
 foreach($n in 'pairing.json','adb.json','pairing-ready.flag'){
  $path=Join-Path $dir $n;[IO.File]::WriteAllText($path,'synthetic')
  $acl=Get-Acl -LiteralPath $path;$acl.SetOwner($sid);Set-Acl -LiteralPath $path -AclObject $acl
 }
 & "$PSScriptRoot/Check-FieldRoot.ps1" -TrialRoot $root -Mode PrepareAuth
 foreach($n in 'membership.sql','probe.json','future-expired-token.txt','revoke-board.sql','expire-p5.sql'){[IO.File]::WriteAllText((Join-Path $dir "auth/$n"),'synthetic')}
 & "$PSScriptRoot/Check-FieldRoot.ps1" -TrialRoot $root -Mode CheckAuth
 Write-Host 'PASS Windows owner-only field and auth ACL fixture'
}finally{if(Test-Path -LiteralPath $root){Remove-Item -LiteralPath $root -Recurse -Force}}

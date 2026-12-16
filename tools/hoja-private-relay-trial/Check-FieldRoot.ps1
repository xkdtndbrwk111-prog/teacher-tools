param([Parameter(Mandatory=$true)][string]$TrialRoot,[ValidateSet('Check','Prepare','CheckPair','PrepareAuth','CheckAuth')][string]$Mode='Check')
$ErrorActionPreference='Stop'
$sid=[Security.Principal.WindowsIdentity]::GetCurrent().User
$root=[IO.Path]::GetFullPath($TrialRoot).TrimEnd('\')
if([IO.Path]::GetDirectoryName($root) -ine ([IO.Path]::GetTempPath()).TrimEnd('\') -or [IO.Path]::GetFileName($root) -cnotmatch '^hoja-webview-lab-[a-f0-9]{32}$'){throw 'Not prepared trial root'}
function Check([string]$path){
 $i=Get-Item -LiteralPath $path -Force
 if($i.Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Linked path refused'}
 $a=Get-Acl -LiteralPath $i.FullName
 if($a.GetOwner([Security.Principal.SecurityIdentifier]).Value -ne $sid.Value){throw 'Owner mismatch'}
 foreach($rule in $a.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])){
  if($rule.AccessControlType -eq 'Allow' -and $rule.IdentityReference.Value -ne $sid.Value){throw 'Non-owner access'}
 }
}
Check $root
Check (Join-Path $root 'dual-native-profile')
if(!(Test-Path -LiteralPath (Join-Path $root 'dual-kit.identity')) -or !(Test-Path -LiteralPath (Join-Path $root 'dual-transport-trial.flag'))){throw 'Prepared kit required'}
$dir=Join-Path $root 'field-inputs'
function New-Private([string]$path){
 if(Test-Path -LiteralPath $path){throw 'Fresh private directory required'}
 $a=New-Object Security.AccessControl.DirectorySecurity
 $a.SetOwner($sid);$a.SetAccessRuleProtection($true,$false)
 $a.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','ContainerInherit,ObjectInherit','None','Allow')))
 [IO.Directory]::CreateDirectory($path,$a)|Out-Null
 Check $path
}
if($Mode -eq 'Prepare'){New-Private $dir}
Check $dir
if($Mode -in @('CheckPair','PrepareAuth','CheckAuth')){
 foreach($name in 'pairing.json','adb.json','pairing-ready.flag'){Check (Join-Path $dir $name)}
}
if($Mode -eq 'PrepareAuth'){New-Private (Join-Path $dir 'auth')}
if($Mode -eq 'CheckAuth'){
 $authDir=Join-Path $dir 'auth';Check $authDir
 foreach($name in 'membership.sql','probe.json','future-expired-token.txt','revoke-board.sql','expire-p5.sql'){
  $path=Join-Path $authDir $name
  $i=Get-Item -LiteralPath $path -Force
  if($i.PSIsContainer -or ($i.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw 'Unexpected auth file'}
  # Files were exclusively created inside the fresh private directory.
  # Validate access before correcting only this owned test file's owner.
  $a=Get-Acl -LiteralPath $path
  foreach($rule in $a.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])){
   if($rule.AccessControlType -eq 'Allow' -and $rule.IdentityReference.Value -ne $sid.Value){throw 'Non-owner auth file access'}
  }
  if($a.GetOwner([Security.Principal.SecurityIdentifier]).Value -ne $sid.Value){$a.SetOwner($sid);Set-Acl -LiteralPath $path -AclObject $a}
  Check $path
 }
}
Write-Output 'PRIVATE FIELD ROOT PASS'

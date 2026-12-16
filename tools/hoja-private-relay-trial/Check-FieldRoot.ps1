param([Parameter(Mandatory=$true)][string]$TrialRoot,[ValidateSet('Check','Prepare')][string]$Mode='Check')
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
if($Mode -eq 'Prepare'){
 if(Test-Path -LiteralPath $dir){throw 'Fresh field inputs required'}
 $a=New-Object Security.AccessControl.DirectorySecurity
 $a.SetOwner($sid);$a.SetAccessRuleProtection($true,$false)
 $a.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($sid,'FullControl','ContainerInherit,ObjectInherit','None','Allow')))
 [IO.Directory]::CreateDirectory($dir,$a)|Out-Null
}
Check $dir
Write-Output 'PRIVATE FIELD ROOT PASS'

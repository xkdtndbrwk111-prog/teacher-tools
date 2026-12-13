$ErrorActionPreference='Stop'
$exe=Join-Path $env:RUNNER_TEMP 'hoja-board-native-candidate.exe'
$profile=Join-Path $env:RUNNER_TEMP ('native-board-pipe-'+[Guid]::NewGuid().ToString('N'))
function Start-Broker {
  $info=[System.Diagnostics.ProcessStartInfo]::new()
  $info.FileName=$exe
  $info.Arguments='--profile "'+$profile+'"'
  $info.UseShellExecute=$false
  $info.CreateNoWindow=$true
  $info.RedirectStandardInput=$true
  $info.RedirectStandardOutput=$true
  $info.RedirectStandardError=$true
  return [System.Diagnostics.Process]::Start($info)
}
function Send-Frame($p,[string]$line){
  $p.StandardInput.WriteLine($line)
  $p.StandardInput.Flush()
  $read=$p.StandardOutput.ReadLineAsync()
  if(!$read.Wait(5000) -or !$read.Result){throw 'native pipe response unavailable'}
  return $read.Result | ConvertFrom-Json
}
$first=Start-Broker
try {
  $identity=Send-Frame $first '{"id":1,"op":"identity","args":{}}'
  if(!$identity.ok -or $identity.id -ne 1 -or $identity.data.paired -ne $false){throw 'identity failed'}
  $bad=Send-Frame $first '{"id":2,"op":"current","args":{}}'
  if($bad.ok -or $bad.error -cne 'operation-unavailable'){throw 'unpaired current accepted'}
  $second=Start-Broker
  try{
    if(!$second.WaitForExit(5000) -or $second.ExitCode -eq 0){throw 'second profile owner accepted'}
  }finally{if(!$second.HasExited){$second.Kill()};$second.Dispose()}
  $first.StandardInput.Close()
  if(!$first.WaitForExit(5000) -or $first.ExitCode -ne 0){throw 'first broker shutdown'}
}finally{if(!$first.HasExited){$first.Kill()};$first.Dispose()}
$third=Start-Broker
try{
  $identity=Send-Frame $third '{"id":1,"op":"identity","args":{}}'
  if(!$identity.ok -or $identity.data.paired -ne $false){throw 'profile restart failed'}
  $third.StandardInput.WriteLine('{"id":1,"op":"identity","args":{}}')
  $third.StandardInput.Flush()
  if(!$third.WaitForExit(5000) -or $third.ExitCode -eq 0){throw 'repeated frame accepted'}
}finally{if(!$third.HasExited){$third.Kill()};$third.Dispose();Remove-Item -LiteralPath $profile -Recurse -Force}
Write-Host 'PASS actual Windows broker private pipe, profile ownership, restart and replay rejection'

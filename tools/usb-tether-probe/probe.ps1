param([Parameter(Mandatory=$true)][ValidateSet('capture','compare')][string]$Mode,
 [string]$Snapshot,[string]$Before,[string]$After)
$ErrorActionPreference='Stop'
. "$PSScriptRoot/compare.ps1"
if($Mode -eq 'compare'){
 if(!$Before -or !$After){throw 'Before and After required'}
 $a=Get-Content -Raw -LiteralPath $Before | ConvertFrom-Json
 $b=Get-Content -Raw -LiteralPath $After | ConvertFrom-Json
 Compare-TetherSnapshot $a $b | ConvertTo-Json -Depth 4
 return
}
if(!$Snapshot){throw 'Snapshot path required; private local file only'}
if(Test-Path -LiteralPath $Snapshot){throw 'Refusing to overwrite snapshot'}
# No network traffic, no elevated command, no device settings.
$adapters=@(Get-NetAdapter -IncludeHidden | ForEach-Object {
 $p=[string]$_.PnPDeviceID
 $description=[string]$_.InterfaceDescription
 [pscustomobject]@{index=[int]$_.ifIndex;up=([string]$_.Status -eq 'Up');usb=($p -match '^USB\\');tetherCandidate=($description -match 'RNDIS|Remote NDIS|USB.*(Ethernet|NCM)|Mobile.*USB|Internet Sharing')}
})
$active=@($adapters | Where-Object {$_.up} | ForEach-Object {$_.index})
$interfaces=@(Get-NetIPInterface -PolicyStore ActiveStore)
$routes=@(Get-NetRoute -PolicyStore ActiveStore | Where-Object {$_.InterfaceIndex -in $active -and $_.DestinationPrefix -in @('0.0.0.0/0','::/0')} | ForEach-Object {
 $r=$_; $i=@($interfaces | Where-Object {$_.InterfaceIndex -eq $r.InterfaceIndex -and $_.AddressFamily -eq $r.AddressFamily})
 if($i.Count -ne 1){throw 'Interface metric unavailable'}
 [pscustomobject]@{family=[string]$r.AddressFamily;index=[int]$r.InterfaceIndex;isDefault=$true;nextHop=[string]$r.NextHop;cost=([long]$r.RouteMetric+[long]$i[0].InterfaceMetric)}
})
$dns=@(Get-DnsClientServerAddress | Where-Object {$_.InterfaceIndex -in $active} | ForEach-Object {
 $entry=$_;foreach($server in @($entry.ServerAddresses)){if($server){[pscustomobject]@{family=[string]$entry.AddressFamily;index=[int]$entry.InterfaceIndex;server=[string]$server}}}
})
$addresses=@(Get-NetIPAddress | Where-Object {$_.InterfaceIndex -in $active} | ForEach-Object {[pscustomobject]@{index=[int]$_.InterfaceIndex;family=[string]$_.AddressFamily;address=[string]$_.IPAddress;prefix=[int]$_.PrefixLength}})
$data=[pscustomobject]@{kind='hoja-tether-snapshot-v1';adapters=$adapters;routes=$routes;dns=$dns;addresses=$addresses}
# Raw addresses are local-only. stdout contains counts and no addresses.
$data | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath $Snapshot -Encoding UTF8
[pscustomobject]@{kind=$data.kind;activeAdapters=$active.Count;defaultRoutes=$routes.Count;dnsEntries=$dns.Count;localSnapshotWritten=$true}|ConvertTo-Json

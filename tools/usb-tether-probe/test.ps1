$ErrorActionPreference='Stop'
. "$PSScriptRoot/compare.ps1"
function Snap($adapters,$routes,$dns){[pscustomobject]@{kind='hoja-tether-snapshot-v1';adapters=$adapters;routes=$routes;dns=$dns}}
$lan=[pscustomobject]@{index=1;up=$true;usb=$false;tetherCandidate=$false}
$usb=[pscustomobject]@{index=2;up=$true;usb=$true;tetherCandidate=$true}
$r=[pscustomobject]@{family='IPv4';index=1;isDefault=$true;nextHop='192.0.2.1';cost=20}
$d=[pscustomobject]@{family='IPv4';index=1;server='192.0.2.53'}
$a=Snap @($lan) @($r) @($d)
$b=Snap @($lan,$usb) @($r) @($d)
$x=Compare-TetherSnapshot $a $b
if($x.gate -ne 'OBSERVE_ONLY' -or $x.connectionAuthorized){throw 'Expected observe-only'}
$new=[pscustomobject]@{family='IPv4';index=2;isDefault=$true;nextHop='198.51.100.1';cost=5}
$b=Snap @($lan,$usb) @($r,$new) @($d)
$x=Compare-TetherSnapshot $a $b
if($x.gate -ne 'HOLD_NETWORK_CHANGE' -or $x.preferredIPv4Unchanged){throw 'Preferred route switch missed'}
$new.cost=100
$x=Compare-TetherSnapshot $a $b
if($x.gate -ne 'HOLD_NETWORK_CHANGE' -or !$x.preferredIPv4Unchanged -or $x.defaultRoutesUnchanged){throw 'Secondary default missed'}
$b=Snap @($lan,$usb) @($r) @($d,[pscustomobject]@{family='IPv4';index=2;server='198.51.100.53'})
$x=Compare-TetherSnapshot $a $b
if($x.gate -ne 'HOLD_NETWORK_CHANGE' -or $x.dnsUnchanged){throw 'DNS change missed'}
if((Compare-TetherSnapshot $a $a).gate -ne 'HOLD_ADAPTER'){throw 'No new adapter missed'}
$b=Snap @($usb) @() @()
if((Compare-TetherSnapshot $a $b).gate -ne 'HOLD_NETWORK_CHANGE'){throw 'Lost LAN missed'}
'HOJA_TETHER_COMPARE_TEST_PASS'

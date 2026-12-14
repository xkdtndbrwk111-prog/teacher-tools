# Read-only comparison; never configure an adapter, route, DNS or firewall.
Set-StrictMode -Version Latest
function Get-PreferredDefault($snapshot,[string]$family) {
    $routes=@($snapshot.routes | Where-Object {$_.family -eq $family -and $_.isDefault})
    if($routes.Count -eq 0){return @()}
    $min=($routes | Measure-Object -Property cost -Minimum).Minimum
    return @($routes | Where-Object {$_.cost -eq $min} | ForEach-Object { "$($_.index)|$($_.nextHop)" } | Sort-Object -Unique)
}
function Same-Items($a,$b) {
    return ((@($a | Sort-Object -Unique) -join "`n") -ceq (@($b | Sort-Object -Unique) -join "`n"))
}
function Compare-TetherSnapshot($before,$after) {
    if($before.kind -ne 'hoja-tether-snapshot-v1' -or $after.kind -ne 'hoja-tether-snapshot-v1'){throw 'Invalid snapshot'}
    $new=@($after.adapters | Where-Object {$_.up -and $_.index -notin @($before.adapters | Where-Object {$_.up} | ForEach-Object {$_.index})})
    $lost=@($before.adapters | Where-Object {$_.up -and $_.index -notin @($after.adapters | Where-Object {$_.up} | ForEach-Object {$_.index})})
    $usb=@($new | Where-Object {$_.usb -and $_.tetherCandidate})
    $v4=Same-Items (Get-PreferredDefault $before IPv4) (Get-PreferredDefault $after IPv4)
    $v6=Same-Items (Get-PreferredDefault $before IPv6) (Get-PreferredDefault $after IPv6)
    $defaults=Same-Items @($before.routes | Where-Object {$_.isDefault} | ForEach-Object {"$($_.family)|$($_.index)|$($_.nextHop)|$($_.cost)"}) @($after.routes | Where-Object {$_.isDefault} | ForEach-Object {"$($_.family)|$($_.index)|$($_.nextHop)|$($_.cost)"})
    $dns=Same-Items @($before.dns | ForEach-Object {"$($_.family)|$($_.index)|$($_.server)"}) @($after.dns | ForEach-Object {"$($_.family)|$($_.index)|$($_.server)"})
    $stable=$v4 -and $v6 -and $defaults -and $dns -and $lost.Count -eq 0
    # Fail closed: a newly advertised default or DNS, even if lower preference,
    # is not accepted as the original network configuration remaining intact.
    $gate=if($usb.Count -ne 1 -or $new.Count -ne 1){'HOLD_ADAPTER'}elseif(-not $stable){'HOLD_NETWORK_CHANGE'}else{'OBSERVE_ONLY'}
    [pscustomobject]@{
      kind='hoja-tether-comparison-v1';newActiveAdapters=$new.Count;newUsbTetherCandidates=$usb.Count;lostActiveAdapters=$lost.Count
      preferredIPv4Unchanged=$v4;preferredIPv6Unchanged=$v6;defaultRoutesUnchanged=$defaults;dnsUnchanged=$dns
      gate=$gate;connectionAuthorized=$false;studentWifiVerified=$false;boardVerified=$false
    }
}

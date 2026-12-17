Set-StrictMode -Version Latest
$ErrorActionPreference='Stop'
$verify=Join-Path $PSScriptRoot 'Test-WindowsReleaseFile.ps1'
$tests=0
function Assert-Hold([scriptblock]$Action,[string]$Reason) {
    $caught=$false
    try { & $Action | Out-Null } catch {
        if ($_.Exception.Message -notlike "*WINDOWS_FILE_TRUST_HOLD: $Reason*") { throw }
        $caught=$true
    }
    if (!$caught) { throw "Expected HOLD: $Reason" }
    $script:tests++
    Write-Host "PASS $Reason"
}
function Hash([byte[]]$Bytes) {
    $h=[Security.Cryptography.SHA256]::Create()
    try { [BitConverter]::ToString($h.ComputeHash($Bytes)).Replace('-','').ToLowerInvariant() } finally { $h.Dispose() }
}
$zero='0'*64
$root=Join-Path $env:RUNNER_TEMP ('hoja-signature-test-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $root | Out-Null
try {
    # Use inert script text. Never invoke it.
    $unsigned=Join-Path $root 'unsigned.ps1'
    [IO.File]::WriteAllText($unsigned, '# inert unsigned synthetic fixture')
    $fileHash=(Get-FileHash -LiteralPath $unsigned -Algorithm SHA256).Hash
    Assert-Hold { & $verify -LiteralPath $unsigned -ExpectedFileSha256 $zero -ExpectedSignerCertificateSha256 $zero } 'FILE_DIGEST_MISMATCH'
    Assert-Hold { & $verify -LiteralPath $unsigned -ExpectedFileSha256 $fileHash -ExpectedSignerCertificateSha256 $zero } 'WINDOWS_SIGNATURE_NOT_VALID'
    Assert-Hold { & $verify -LiteralPath $root -ExpectedFileSha256 $zero -ExpectedSignerCertificateSha256 $zero } 'REGULAR_FILE_REQUIRED'
    Assert-Hold { & $verify -LiteralPath 'relative.ps1' -ExpectedFileSha256 $zero -ExpectedSignerCertificateSha256 $zero } 'ABSOLUTE_PATH_REQUIRED'
    # Positive control: existing trusted Windows system files, never execute or copy.
    # These pins are derived only in this synthetic test, NOT a release trust source.
    $signed=$null
    $sig=$null
    foreach ($name in @('notepad.exe','cmd.exe','whoami.exe','where.exe')) {
        $candidate=Join-Path $env:SystemRoot "System32\$name"
        if (!(Test-Path -LiteralPath $candidate -PathType Leaf)) { continue }
        $s=Get-AuthenticodeSignature -LiteralPath $candidate
        if ($s.Status -eq 'Valid' -and $null -ne $s.SignerCertificate) { $signed=$candidate; $sig=$s; break }
    }
    if ($null -eq $signed) { throw 'No valid Windows system signature positive fixture' }
    $goodHash=(Get-FileHash -LiteralPath $signed -Algorithm SHA256).Hash
    $pin=Hash $sig.SignerCertificate.RawData
    Assert-Hold { & $verify -LiteralPath $signed -ExpectedFileSha256 $goodHash -ExpectedSignerCertificateSha256 $zero } 'SIGNER_CERTIFICATE_MISMATCH'
    $r=& $verify -LiteralPath $signed -ExpectedFileSha256 $goodHash -ExpectedSignerCertificateSha256 $pin
    if ($r.result -cne 'FILE_IDENTITY_PASS' -or $r.fileSha256 -cne $goodHash.ToLowerInvariant() -or $r.signerCertificateSha256 -cne $pin -or $r.endpointApproval -cne 'NOT_EVALUATED' -or $r.releaseApproval -cne 'NOT_EVALUATED') { throw 'Positive fixture contract mismatch' }
    $tests++
    Write-Host "PASS signed system fixture identity only"
    if($tests -ne 6){throw 'Test count mismatch'}
    Write-Host "PASS $tests/6"
} finally { Remove-Item -LiteralPath $root -Recurse -Force }

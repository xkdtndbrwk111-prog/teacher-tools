# Read-only, per-file Authenticode and independently pinned identity check.
# Not an installer, launcher, signer, or endpoint approval mechanism.
[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)][string]$LiteralPath,
    [Parameter(Mandatory=$true)][ValidatePattern('\A[0-9a-fA-F]{64}\z')][string]$ExpectedFileSha256,
    [Parameter(Mandatory=$true)][ValidatePattern('\A[0-9a-fA-F]{64}\z')][string]$ExpectedSignerCertificateSha256
)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$stream = $null
$sha = $null
function Hold([string]$Reason) {
    throw "WINDOWS_FILE_TRUST_HOLD: $Reason"
}
function Hex([byte[]]$Bytes) {
    return [BitConverter]::ToString($Bytes).Replace('-', '').ToLowerInvariant()
}
try {
    if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) { Hold 'WINDOWS_REQUIRED' }
    if (![IO.Path]::IsPathRooted($LiteralPath)) { Hold 'ABSOLUTE_PATH_REQUIRED' }
    $file = Get-Item -LiteralPath $LiteralPath -Force
    if ($file -isnot [IO.FileInfo] -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        Hold 'REGULAR_FILE_REQUIRED'
    }
    # Keep bytes stable while Windows checks the signature. No file is executed.
    $stream = [IO.File]::Open($file.FullName, [IO.FileMode]::Open, [IO.FileAccess]::Read, [IO.FileShare]::Read)
    $sha = [Security.Cryptography.SHA256]::Create()
    $before = Hex ($sha.ComputeHash($stream))
    if ($before -cne $ExpectedFileSha256.ToLowerInvariant()) { Hold 'FILE_DIGEST_MISMATCH' }
    $signature = Get-AuthenticodeSignature -LiteralPath $file.FullName
    if ($signature.Status -ne [System.Management.Automation.SignatureStatus]::Valid -or $null -eq $signature.SignerCertificate) {
        Hold 'WINDOWS_SIGNATURE_NOT_VALID'
    }
    $certDigest = Hex ($sha.ComputeHash($signature.SignerCertificate.RawData))
    if ($certDigest -cne $ExpectedSignerCertificateSha256.ToLowerInvariant()) { Hold 'SIGNER_CERTIFICATE_MISMATCH' }
    $stream.Position = 0
    $after = Hex ($sha.ComputeHash($stream))
    if ($after -cne $before) { Hold 'FILE_CHANGED' }
    [pscustomobject]@{
        result = 'FILE_IDENTITY_PASS'
        fileSha256 = $before
        signerCertificateSha256 = $certDigest
        signatureType = [string]$signature.SignatureType
        endpointApproval = 'NOT_EVALUATED'
        releaseApproval = 'NOT_EVALUATED'
    }
} finally {
    if ($null -ne $sha) { $sha.Dispose() }
    if ($null -ne $stream) { $stream.Dispose() }
}

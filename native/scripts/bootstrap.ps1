#requires -Version 7.0

[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

if (-not $IsWindows -or [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -ne
    [System.Runtime.InteropServices.Architecture]::X64) {
    throw 'This bootstrap requires Windows x64.'
}

$version = 'go1.27.3'
$fileName = "$version.windows-amd64.zip"
$nativeRoot = Split-Path $PSScriptRoot -Parent
$tools = Join-Path $nativeRoot 'tools'
$toolchain = Join-Path $tools 'go'
$archivePath = Join-Path $tools $fileName
$metadataPath = Join-Path $tools 'go-toolchain.json'
$toolsModulePath = Join-Path $tools 'go.mod'

foreach ($path in @($toolchain, $archivePath, $metadataPath)) {
    if (Test-Path -LiteralPath $path) {
        throw "Refusing to overwrite existing Go toolchain or bootstrap output: $path"
    }
}

if (Test-Path -LiteralPath $tools) {
    $toolsInfo = Get-Item -LiteralPath $tools -Force
    if (-not $toolsInfo.PSIsContainer -or $toolsInfo.Attributes.HasFlag([IO.FileAttributes]::ReparsePoint)) {
        throw "Refusing to use a non-directory or reparse-point tools path: $tools"
    }
}

$temporaryArchive = $null
$temporaryMetadata = $null
try {
    $releaseManifest = Invoke-RestMethod `
        -Uri 'https://go.dev/dl/?mode=json&include=all' `
        -TimeoutSec 60 `
        -MaximumRedirection 6 `
        -Headers @{ Accept = 'application/json' }
    $releases = @($releaseManifest | Where-Object { $_.version -ceq $version })
    if ($releases.Count -ne 1) {
        throw "The pinned Go release $version is missing or duplicated in the official release manifest."
    }

    $archives = @($releases[0].files | Where-Object { $_.filename -ceq $fileName })
    if ($archives.Count -ne 1) {
        throw "The pinned Windows archive $fileName is missing or duplicated in the official release manifest."
    }

    $archive = $archives[0]
    if ($archive.os -cne 'windows' -or $archive.arch -cne 'amd64' -or
        $archive.kind -cne 'archive' -or $archive.sha256 -cnotmatch '^[0-9a-f]{64}$') {
        throw 'The official release entry has an unexpected target or SHA256 value.'
    }
    $expectedSize = [long]$archive.size
    if ($expectedSize -le 0) {
        throw 'The official release entry has an invalid archive size.'
    }

    New-Item -ItemType Directory -Path $tools -Force | Out-Null
    $nonce = [guid]::NewGuid().ToString('N')
    $temporaryArchive = Join-Path $tools "$fileName.$nonce.partial"
    $temporaryMetadata = Join-Path $tools "go-toolchain.$nonce.partial"

    Write-Host "Downloading $fileName from the official Go distribution site."
    Invoke-WebRequest `
        -Uri "https://go.dev/dl/$fileName" `
        -OutFile $temporaryArchive `
        -TimeoutSec 600 `
        -MaximumRedirection 6

    $downloadedSize = (Get-Item -LiteralPath $temporaryArchive).Length
    if ($downloadedSize -ne $expectedSize) {
        throw "Go archive size mismatch: expected $expectedSize bytes, received $downloadedSize."
    }
    $actualSHA256 = (Get-FileHash -LiteralPath $temporaryArchive -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actualSHA256 -cne $archive.sha256) {
        throw "Go archive SHA256 mismatch: expected $($archive.sha256), received $actualSHA256. The archive was not published."
    }

    $metadata = [ordered]@{
        filename = $fileName
        os       = 'windows'
        arch     = 'amd64'
        version  = $version
        sha256   = $actualSHA256
        size     = $downloadedSize
        kind     = 'archive'
        verified = $true
    }
    $metadataJson = ($metadata | ConvertTo-Json -Depth 4) + [Environment]::NewLine
    [IO.File]::WriteAllText($temporaryMetadata, $metadataJson, [Text.UTF8Encoding]::new($false))

    if (-not (Test-Path -LiteralPath $toolsModulePath)) {
        New-Item -ItemType File -Path $toolsModulePath -Value "module levnote.local/toolchain-cache`n`ngo $($version.Substring(2))`n" | Out-Null
    }

    [IO.File]::Move($temporaryArchive, $archivePath)
    $temporaryArchive = $null
    [IO.File]::Move($temporaryMetadata, $metadataPath)
    $temporaryMetadata = $null

    Write-Host "Verified official SHA256 $actualSHA256"
    Write-Host "Archive saved to $archivePath"
    Write-Host "Extract it into native/tools only when native/tools/go does not exist."
} finally {
    foreach ($temporaryPath in @($temporaryArchive, $temporaryMetadata)) {
        if ($temporaryPath -and (Test-Path -LiteralPath $temporaryPath)) {
            Remove-Item -LiteralPath $temporaryPath -Force
        }
    }
}

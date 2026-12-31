$ErrorActionPreference = 'Stop'
# A PowerShell parameter block can bind Go flags as abbreviations (e.g. -v
# for Verbose) or consume the package path as a second positional argument.
# Recognize the wrapper's exact array form only at the start of the command.
$GoArguments = $args
$RefreshModuleCache = $null
if ($args.Count -gt 0 -and $args[0] -is [string] -and $args[0] -ceq '-GoArguments') {
    if ($args.Count -lt 2 -or $args[1] -isnot [array]) {
        throw 'The explicit -GoArguments form requires an argument array.'
    }
    $GoArguments = [string[]]$args[1]
    if ($args.Count -gt 2) {
        if ($args.Count -ne 4 -or $args[2] -isnot [string] -or $args[2] -cne '-RefreshModuleCache' -or
            $args[3] -isnot [string] -or [string]::IsNullOrWhiteSpace($args[3])) {
            throw 'The explicit -GoArguments form only accepts -RefreshModuleCache <path> after the argument array.'
        }
        $RefreshModuleCache = $args[3]
    }
}
$nativeRoot = Split-Path $PSScriptRoot -Parent
$goBinary = Join-Path $nativeRoot 'tools\go\bin\go.exe'
if (-not (Test-Path -LiteralPath $goBinary)) { throw 'Go toolchain missing. From the repository root, run `pwsh -NoProfile -File .\native\scripts\bootstrap.ps1`, then extract the verified ZIP into native\tools. For offline setup, see DEVELOPMENT.md.' }
# Ordinary builds use Go's automatic vendor mode. A plain `mod vendor` replaces
# the local startup-safety and disposal patches, so verify them before commands that can run
# project code. Refresh is allowed to vendor first and applies the patch before
# its final `test`; there is no persistent opt-out or machine-wide Go setting.
# Build context is deliberately project-local: persisted Go environment and
# enclosing go.work cannot replace the inspected vendor inputs. This guard is
# an accidental-bypass check, not a hostile-code or operating-system sandbox.
function Split-GoFlags([string]$Value) {
    # Go's quoted.Split permits quotes only at the start of an entire field;
    # it performs no shell expansion or backslash unescaping.
    $offset = 0
    while ($offset -lt $Value.Length) {
        while ($offset -lt $Value.Length -and $Value[$offset] -in @(' ', "`t", "`r", "`n")) { $offset++ }
        if ($offset -eq $Value.Length) { break }
        $quote = $Value[$offset]
        if ($quote -eq "'" -or $quote -eq '"') {
            $start = ++$offset
            while ($offset -lt $Value.Length -and $Value[$offset] -ne $quote) { $offset++ }
            if ($offset -eq $Value.Length) { throw 'Invalid GOFLAGS: unterminated quoted field.' }
            $Value.Substring($start, $offset - $start)
            $offset++
        } else {
            $start = $offset
            while ($offset -lt $Value.Length -and $Value[$offset] -notin @(' ', "`t", "`r", "`n")) { $offset++ }
            $Value.Substring($start, $offset - $start)
        }
    }
}
$guardedCommand = $GoArguments | Where-Object { $_ -cin @('build', 'run', 'install', 'test') } | Select-Object -First 1
if ($guardedCommand) {
    $mygoSourcePath = Join-Path $nativeRoot 'vendor\github.com\egoist\mygo\app.go'
    $vendorManifestPath = Join-Path $nativeRoot 'vendor\modules.txt'
    $patchMarker = '// LEVNOTE PATCH: this app does not enable MyGo updates'
    $patchHelp = 'MyGo startup-safety patch is missing or bypassed. Run native/dependency-patches/refresh.ps1 from the repository, then retry native/scripts/go.ps1.'
    if (-not (Test-Path -LiteralPath $mygoSourcePath) -or -not (Test-Path -LiteralPath $vendorManifestPath)) { throw $patchHelp }
    $mygoSource = [System.IO.File]::ReadAllText($mygoSourcePath)
    $vendorManifest = [System.IO.File]::ReadAllText($vendorManifestPath)
    if (-not $mygoSource.Contains($patchMarker) -or $mygoSource -match '\bgo\s+cleanUpdateLeftovers\s*\(' -or -not $vendorManifest.Contains('# github.com/egoist/mygo v0.8.3')) { throw $patchHelp }
    # Pin the manifest as well as its files: a shortened manifest cannot bless
    # a partial patch. Include both reproducible patches and every changed
    # source/test file; this is still an accidental-bypass check, not a sandbox.
    $patchManifestSHA256 = '9113120bd2ebcd9a86842153239cddff84d1f1bd3f46f5d4f0f152eb4560e16a'
    $patchManifestPath = Join-Path $nativeRoot 'dependency-patches/mygo-v0.8.3-patch-files.json'
    $disposalHelp = 'MyGo bitmap-disposal patch is incomplete or changed. Run native/dependency-patches/refresh.ps1; intentional patch updates must refresh the complete file manifest and its wrapper pin.'
    if (-not (Test-Path -LiteralPath $patchManifestPath -PathType Leaf) -or (Get-FileHash -LiteralPath $patchManifestPath -Algorithm SHA256).Hash.ToLowerInvariant() -cne $patchManifestSHA256) { throw $disposalHelp }
    $patchManifest = [IO.File]::ReadAllText($patchManifestPath) | ConvertFrom-Json
    if ($patchManifest.schema -ne 1 -or $patchManifest.module -cne 'github.com/egoist/mygo v0.8.3' -or $patchManifest.files.Count -ne 26) { throw $disposalHelp }
    foreach ($file in $patchManifest.files) {
        $path = Join-Path $nativeRoot $file.path
        if (-not (Test-Path -LiteralPath $path -PathType Leaf) -or (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant() -cne $file.sha256) { throw "$disposalHelp File: $($file.path)" }
    }
    $nativeInputManifestSHA256 = '12553bf8918bf9a56a2c8384e324633145eceb41685a0c982666d59b80327fe5'
    $nativeInputManifestPath = Join-Path $nativeRoot 'dependency-patches/mygo-v0.8.3-native-input-files.json'
    $nativeInputHelp = 'MyGo native-input supplement is incomplete, changed, or overlaps the preserved patch inputs.'
    if (-not (Test-Path -LiteralPath $nativeInputManifestPath -PathType Leaf) -or (Get-Item -LiteralPath $nativeInputManifestPath).Attributes.HasFlag([IO.FileAttributes]::ReparsePoint) -or (Get-FileHash -LiteralPath $nativeInputManifestPath -Algorithm SHA256).Hash.ToLowerInvariant() -cne $nativeInputManifestSHA256) { throw $nativeInputHelp }
    $nativeInputManifest = [IO.File]::ReadAllText($nativeInputManifestPath) | ConvertFrom-Json
    $nativeInputExpected = @(
        'dependency-patches/mygo-v0.8.3-native-input.patch',
        'vendor/github.com/egoist/mygo/internal/platform/text_input.go',
        'vendor/github.com/egoist/mygo/internal/windows/surface.go',
        'vendor/github.com/egoist/mygo/internal/windows/surface_input.go',
        'vendor/github.com/egoist/mygo/ui/headless.go',
        'vendor/github.com/egoist/mygo/ui/text_input_cancel_test.go',
        'vendor/github.com/egoist/mygo/ui/text_input_client.go'
    )
    if ($nativeInputManifest.schema -ne 1 -or $nativeInputManifest.module -cne 'github.com/egoist/mygo v0.8.3' -or $nativeInputManifest.files.Count -ne $nativeInputExpected.Count) { throw $nativeInputHelp }
    $nativeInputSeen = [Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
    foreach ($file in $nativeInputManifest.files) {
        if ($file.path -cnotin $nativeInputExpected -or -not $nativeInputSeen.Add($file.path) -or $file.path -in $patchManifest.files.path -or $file.sha256 -cnotmatch '^[0-9a-f]{64}$') { throw $nativeInputHelp }
        $member = Join-Path $nativeRoot $file.path
        if (-not (Test-Path -LiteralPath $member -PathType Leaf) -or (Get-Item -LiteralPath $member).Attributes.HasFlag([IO.FileAttributes]::ReparsePoint) -or (Get-FileHash -LiteralPath $member -Algorithm SHA256).Hash.ToLowerInvariant() -cne $file.sha256) { throw "$nativeInputHelp File: $($file.path)" }
    }
    $argumentFlags = @($GoArguments) + @(Split-GoFlags $env:GOFLAGS)
    for ($index = 0; $index -lt $argumentFlags.Count; $index++) {
        $flag = $argumentFlags[$index]
        # Go flags are case-sensitive: test -c is legitimate, -C changes cwd.
        if ($flag -cmatch '^--?(?:C|modfile|overlay)(?:=|$)') { throw $patchHelp }
        if ($flag -cmatch '^--?mod=(.*)$' -and $Matches[1] -cne 'vendor') { throw $patchHelp }
        if ($flag -cmatch '^--?mod$' -and ($index + 1 -ge $argumentFlags.Count -or $argumentFlags[$index + 1] -cne 'vendor')) { throw $patchHelp }
    }
}
$localTools = Join-Path (Split-Path $nativeRoot -Parent) '.localtools'
$cacheRoot = Join-Path $localTools 'levnote-go'
# Keep the temporary prefix short: testing.T adds the full test name, then
# worker bundle tests create another tree below it. Go allocates unique subdirs.
$tempRoot = Join-Path $cacheRoot 't'
$telemetryRoot = Join-Path $cacheRoot 'telemetry'
$goEnvironment = @{
    GOROOT = Join-Path $nativeRoot 'tools\go'
    GOPATH = Join-Path $cacheRoot 'path'
    GOCACHE = Join-Path $cacheRoot 'build'
    GOMODCACHE = Join-Path $cacheRoot 'mod'
    GOCACHEPROG = [NullString]::Value
    GOTMPDIR = $tempRoot
    TEMP = $tempRoot
    TMP = $tempRoot
    TMPDIR = $tempRoot
    TEST_TELEMETRY_DIR = $telemetryRoot
    GOTELEMETRY = 'off'
    GOTOOLCHAIN = 'local'
    GOWORK = 'off'
    GOENV = 'off'
    GOPROXY = 'off'
    GOSUMDB = 'off'
    GOVCS = '*:off'
    GONOPROXY = 'none'
}
foreach ($folder in @($localTools, $cacheRoot, $goEnvironment.GOPATH, $goEnvironment.GOCACHE, $goEnvironment.GOMODCACHE, $tempRoot, $telemetryRoot)) {
    $directory = [IO.Directory]::CreateDirectory($folder)
    if ($directory.Attributes.HasFlag([IO.FileAttributes]::ReparsePoint)) { throw "Go cache directory must be local to this checkout: $folder" }
}
# Only the two offline maintenance commands can opt into a reviewed cache.
if ($null -ne $RefreshModuleCache) {
    if ($GoArguments[0] -cne 'mod' -or $GoArguments[1] -cnotin @('download', 'vendor')) {
        throw 'RefreshModuleCache requires mod download or mod vendor.'
    }
    $goEnvironment.GOMODCACHE = (Get-Item -LiteralPath $RefreshModuleCache -ErrorAction Stop).FullName
    if (-not [IO.Directory]::Exists($goEnvironment.GOMODCACHE)) { throw 'Missing offline refresh module cache.' }
}
# Publish a complete mode file once. A concurrent build must never read an
# empty file while another invocation is writing it.
$modePath = Join-Path $telemetryRoot 'mode'
if (-not [IO.File]::Exists($modePath)) {
    $pendingMode = Join-Path $telemetryRoot ([IO.Path]::GetRandomFileName())
    try {
        [IO.File]::WriteAllText($pendingMode, 'off')
        [IO.File]::Move($pendingMode, $modePath)
    } catch [IO.IOException] {
        if (-not [IO.File]::Exists($modePath)) { throw }
    } finally {
        [IO.File]::Delete($pendingMode)
    }
}
if ([IO.File]::ReadAllText($modePath).Trim() -cne 'off') { throw "Go telemetry must be off in $modePath" }

# Go ages out entries after five days. Repeated edits to large packages can
# produce many gigabytes of obsolete objects well before then. Share a lease
# across concurrent Go invocations and only prune between builds.
$leasePath = Join-Path $cacheRoot 'build-cache.lock'
function Open-CacheLease {
    $timer = [Diagnostics.Stopwatch]::StartNew()
    while ($true) {
        if ([IO.File]::Exists($leasePath) -and ([IO.File]::GetAttributes($leasePath) -band [IO.FileAttributes]::ReparsePoint)) {
            throw 'Go cache lease must be a local file.'
        }
        try {
            return [IO.File]::Open($leasePath, 'OpenOrCreate', 'ReadWrite', 'ReadWrite')
        } catch [IO.IOException] {
            # Another wrapper may already be trimming the cache.
            if (($_.Exception.HResult -band 0xffff) -ne 32 -or $timer.Elapsed.TotalMinutes -ge 1) { throw }
            Start-Sleep -Milliseconds 50
        }
    }
}

function Optimize-BuildCache {
    try {
        $exclusive = [IO.File]::Open($leasePath, 'Open', 'ReadWrite', 'None')
    } catch [IO.IOException] {
        return # The last concurrent build will perform the check.
    }
    try {
        # A new lease is empty, including when upgrading an existing checkout.
        # Check and stamp it under the same lock so concurrent exits scan once.
        $now = [DateTime]::UtcNow
        $lastCheck = [IO.File]::GetLastWriteTimeUtc($leasePath)
        if ($exclusive.Length -gt 0 -and $lastCheck -le $now -and $lastCheck -gt $now.AddMinutes(-30)) { return }
        $build = [IO.DirectoryInfo]::new($goEnvironment.GOCACHE)
        foreach ($dir in @($build, $build.Parent, $build.Parent.Parent)) {
            if ($dir.Attributes -band [IO.FileAttributes]::ReparsePoint) { return }
        }
        # Go updates each entry's mtime at most once per hour. Keep a second
        # hour of headroom and leave executable directories to Go's own trim.
        $cutoff = $now.AddHours(-2)
        $bytes = 0L
        $cold = foreach ($bucket in $build.GetDirectories()) {
            if ($bucket.Name -cnotmatch '^[0-9a-f]{2}$' -or ($bucket.Attributes -band [IO.FileAttributes]::ReparsePoint)) { continue }
            foreach ($file in $bucket.GetFiles()) {
                if ($file.Name -cnotmatch '^[0-9a-f]{64}-[ad]$' -or !$file.Name.StartsWith($bucket.Name) -or
                    ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)) { continue }
                $bytes += $file.Length
                if ($file.LastWriteTimeUtc -lt $cutoff) { $file }
            }
        }
        if ($bytes -gt 2GB) {
            foreach ($file in ($cold | Sort-Object LastWriteTimeUtc)) {
                if ($bytes -le 1GB) { break }
                $file.Refresh()
                if (!$file.Exists -or $file.LastWriteTimeUtc -ge $cutoff -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)) { continue }
                $size = $file.Length
                # An external reader may have the entry open without delete sharing.
                try { $file.Delete() } catch [IO.IOException] { continue }
                $bytes -= $size
            }
        }
        $exclusive.WriteByte(1) # Refresh mtime on close, keeping the marker one byte long.
    } finally {
        $exclusive.Dispose()
    }
}

# Runspaces in one PowerShell process share its environment. Separate pwsh
# processes can build concurrently using Go's shared disk cache.
$environmentLock = [string]::Intern('LevNote.go.ps1.process-environment')
$previous = @{}
[Threading.Monitor]::Enter($environmentLock)
try {
    foreach ($entry in $goEnvironment.GetEnumerator()) {
        $previous[$entry.Key] = [Environment]::GetEnvironmentVariable($entry.Key, 'Process')
        # PowerShell otherwise converts a missing value into an empty .NET string.
        if ($null -eq $previous[$entry.Key]) { $previous[$entry.Key] = [NullString]::Value }
        [Environment]::SetEnvironmentVariable($entry.Key, $entry.Value, 'Process')
    }
    $lease = Open-CacheLease
    try {
        Push-Location -LiteralPath $nativeRoot
        try {
            & $goBinary @GoArguments
            $taskExitCode = $LASTEXITCODE
        } finally {
            Pop-Location
        }
    } finally {
        $lease.Dispose()
    }
    if ($taskExitCode -eq 0 -and $GoArguments[0] -cin @('build', 'test', 'vet', 'install', 'run')) {
        try { Optimize-BuildCache } catch { Write-Warning "Go cache maintenance skipped: $($_.Exception.Message)" }
    }
} finally {
    try {
        foreach ($entry in $previous.GetEnumerator()) {
            [Environment]::SetEnvironmentVariable($entry.Key, $entry.Value, 'Process')
        }
    } finally {
        [Threading.Monitor]::Exit($environmentLock)
    }
}
exit $taskExitCode

#requires -Version 7.0
param(
    [Parameter(Mandatory = $true)][string]$EvidenceDirectory,
    [ValidateSet('All', 'ContextAndRefresh')][string]$CaseSet = 'All'
)
$ErrorActionPreference = 'Stop'
$nativeRoot = [IO.Path]::GetFullPath((Split-Path $PSScriptRoot -Parent))
$evidenceRoot = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($EvidenceDirectory)
. (Join-Path $PSScriptRoot 'portable-package-lib.ps1')
if (Test-Path -LiteralPath $evidenceRoot) { throw 'Guard evidence directory must be fresh.' }
Assert-PlainDirectoryChain (Split-Path $evidenceRoot -Parent)
New-Item -ItemType Directory -Path $evidenceRoot -ErrorAction Stop | Out-Null
$probeRoot = Join-Path $evidenceRoot 'guard fixture with spaces'
$probeScripts = Join-Path $probeRoot 'scripts'
$probeVendor = Join-Path $probeRoot 'vendor\github.com\egoist\mygo'
New-Item -ItemType Directory -Path $probeScripts, $probeVendor | Out-Null
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'go.ps1') -Destination (Join-Path $probeScripts 'go.ps1')
# Only this isolated fixture uses a junction to the verified project toolchain;
# no production vendor/module is edited, downloaded or removed.
New-Item -ItemType Junction -Path (Join-Path $probeRoot 'tools') -Target (Join-Path $nativeRoot 'tools') | Out-Null
$probeWrapper = Join-Path $probeScripts 'go.ps1'
$probeSource = Join-Path $probeVendor 'app.go'
$probeManifest = Join-Path $probeRoot 'vendor\modules.txt'
$sourcePatchManifest = Join-Path $nativeRoot 'dependency-patches/mygo-v0.8.3-patch-files.json'
$sourceInputManifest = Join-Path $nativeRoot 'dependency-patches/mygo-v0.8.3-native-input-files.json'
$probePatchManifest = Join-Path $probeRoot 'dependency-patches/mygo-v0.8.3-patch-files.json'
$marker = '// LEVNOTE PATCH: this app does not enable MyGo updates'
$module = "module example.local/buildguard`n`ngo 1.27.3`n`nrequire github.com/egoist/mygo v0.8.3`n"
[IO.File]::WriteAllText((Join-Path $probeRoot 'go.mod'), $module)
$fixtureMain = @'
package main

import (
    "fmt"
    "os"
)

func main() { fmt.Println(os.Args[1:]) }
'@
[IO.File]::WriteAllText((Join-Path $probeRoot 'main.go'), $fixtureMain)
$fixtureTest = @'
package main

import (
    "flag"
    "os"
    "path/filepath"
    "testing"
)

func TestFixture(t *testing.T) {
    if os.Getenv("LEVNOTE_DIRECT_PROBE") == "1" {
        passed := make(map[string]string)
        flag.Visit(func(f *flag.Flag) { passed[f.Name] = f.Value.String() })
        if passed["test.count"] != "1" || passed["test.timeout"] != "30s" || passed["test.run"] != "^TestFixture$" || !testing.Verbose() {
            t.Fatalf("unexpected Go test flags: %v", passed)
        }
    }
    root := os.Getenv("GOTMPDIR")
    for _, name := range []string{"TEMP", "TMP", "TMPDIR"} {
        if got := os.Getenv(name); got != root {
            t.Fatalf("%s=%q, want %q", name, got, root)
        }
    }
    if got := filepath.Dir(filepath.Dir(t.TempDir())); got != root {
        t.Fatalf("test temporary root %q, want %q", got, root)
    }
}

'@
[IO.File]::WriteAllText((Join-Path $probeRoot 'main_test.go'), $fixtureTest)
$shellPath = (Get-Command pwsh -ErrorAction Stop).Source
$cases = [Collections.Generic.List[object]]::new()
function Quote-Literal([string]$Value) { "'" + $Value.Replace("'", "''") + "'" }
function Set-ValidFixture {
    [IO.File]::WriteAllText($probeManifest, "# github.com/egoist/mygo v0.8.3`n## explicit; go 1.27.3`n")
    foreach ($source in @($sourcePatchManifest, $sourceInputManifest)) {
        $manifest = Get-Content -LiteralPath $source -Raw | ConvertFrom-Json
        foreach ($file in $manifest.files) {
            $destination = Join-Path $probeRoot $file.path
            New-Item -ItemType Directory -Path (Split-Path $destination -Parent) -Force | Out-Null
            Copy-Item -LiteralPath (Join-Path $nativeRoot $file.path) -Destination $destination -Force
        }
        Copy-Item -LiteralPath $source -Destination (Join-Path $probeRoot 'dependency-patches') -Force
    }
}
function Invoke-GuardProbe([string]$Name, [string[]]$Arguments, [bool]$MustReject, [hashtable]$Environment = @{}, [string]$Artifact = '', [hashtable]$ExpectedEnvironment = @{}, [string]$RejectMessage = 'MyGo startup-safety patch is missing or bypassed', [string]$RefreshModuleCache = '', [switch]$DirectInvocation, [string]$ExpectedStdout = '') {
    $caseRoot = Join-Path $evidenceRoot $Name
    New-Item -ItemType Directory -Path $caseRoot -ErrorAction Stop | Out-Null
    $runner = Join-Path $caseRoot 'run.ps1'
    $body = @("`$ErrorActionPreference = 'Stop'")
    foreach ($variable in @('GOFLAGS', 'GOWORK', 'GOENV')) { $body += "[Environment]::SetEnvironmentVariable('$variable',[NullString]::Value,'Process')" }
    $body += "`$env:GOOS='windows'`n`$env:GOARCH='amd64'`n`$env:GOAMD64='v1'"
    foreach ($entry in $Environment.GetEnumerator()) { $body += "[Environment]::SetEnvironmentVariable(" + (Quote-Literal $entry.Key) + ',' + (Quote-Literal $entry.Value) + ",'Process')" }
    $body += '$before = [Environment]::GetEnvironmentVariables("Process")'
    $body += '$originalDirectory = $PWD.Path'
    if ($DirectInvocation) {
        if ($RefreshModuleCache) { throw 'Direct guard probes cannot use the explicit refresh cache form.' }
        # Quoted flags bypass PowerShell parameter binding. Exercise the same
        # bare tokens as a caller, quoting paths and expressions as literals.
        $literalDirectArgs = @($Arguments | ForEach-Object {
            if ($_ -cmatch '\A-?[A-Za-z]+(?:=[A-Za-z0-9]+)?\z') { $_ } else { Quote-Literal $_ }
        }) -join ' '
        $invoke = '& ' + (Quote-Literal $probeWrapper) + ' ' + $literalDirectArgs
    } else {
        $literalArgs = @($Arguments | ForEach-Object { Quote-Literal $_ }) -join ','
        $invoke = '& ' + (Quote-Literal $probeWrapper) + ' -GoArguments @(' + $literalArgs + ')'
        if ($RefreshModuleCache) { $invoke += ' -RefreshModuleCache ' + (Quote-Literal $RefreshModuleCache) }
    }
    $body += $invoke
    $body += @'
$goExit = $LASTEXITCODE
$after = [Environment]::GetEnvironmentVariables('Process')
foreach ($name in @($before.Keys) + @($after.Keys)) {
    if ($before[$name] -cne $after[$name]) { throw "Wrapper changed caller environment: $name" }
}
if ($PWD.Path -cne $originalDirectory) { throw 'Wrapper changed caller working directory.' }
exit $goExit
'@
    [IO.File]::WriteAllText($runner, ($body -join "`n"), [Text.UTF8Encoding]::new($false))
    $stdout = Join-Path $caseRoot 'stdout.log'; $stderr = Join-Path $caseRoot 'stderr.log'
    $start = [DateTime]::UtcNow; $watch = [Diagnostics.Stopwatch]::StartNew()
    $process = Start-Process -FilePath $shellPath -ArgumentList @('-NoProfile', '-File', ('"' + $runner + '"')) -WorkingDirectory $probeRoot -WindowStyle Hidden -RedirectStandardOutput $stdout -RedirectStandardError $stderr -Wait -PassThru
    $watch.Stop()
    $out = [IO.File]::ReadAllText($stdout); $err = [IO.File]::ReadAllText($stderr)
    $passed = if ($MustReject) { $process.ExitCode -ne 0 -and ($out + $err).Contains($RejectMessage) } else { $process.ExitCode -eq 0 }
    if ($err.Contains('Wrapper changed caller')) { $passed = $false }
    if ($ExpectedStdout) { $passed = $passed -and $out.Contains($ExpectedStdout) }
    if ($RefreshModuleCache -and -not $MustReject) {
        $download = $out | ConvertFrom-Json
        $passed = $passed -and $download.Dir -ceq (Join-Path $RefreshModuleCache 'example.local/probe@v1.0.0')
    }
    $artifactInfo = $null
    if ($Artifact) {
        $exists = Test-Path -LiteralPath $Artifact -PathType Leaf
        $passed = $passed -and $exists
        if ($exists) { $artifactInfo = [ordered]@{ Path = $Artifact; Bytes = (Get-Item -LiteralPath $Artifact).Length; SHA256 = (Get-FileHash -LiteralPath $Artifact -Algorithm SHA256).Hash }; $passed = $passed -and $artifactInfo.Bytes -gt 0 }
    }
    $outputValidation = $null
    if ($ExpectedEnvironment.Count -gt 0) {
        try {
            $reported = $out | ConvertFrom-Json -AsHashtable -ErrorAction Stop
            $passed = $passed -and $reported.Count -eq $ExpectedEnvironment.Count
            foreach ($entry in $ExpectedEnvironment.GetEnumerator()) {
                $passed = $passed -and ($reported.Keys -ccontains $entry.Key) -and $reported[$entry.Key] -is [string] -and $reported[$entry.Key] -ceq $entry.Value
            }
        } catch { $passed = $false; $outputValidation = $_.Exception.Message }
    }
    $record = [ordered]@{ Name = $Name; GoArguments = $Arguments; DirectInvocation = [bool]$DirectInvocation; ExpectedStdout = $ExpectedStdout; Environment = $Environment; ExpectedEnvironment = $ExpectedEnvironment; OutputValidationError = $outputValidation; MustReject = $MustReject; StartedAtUtc = $start.ToString('o'); FinishedAtUtc = [DateTime]::UtcNow.ToString('o'); WallSeconds = $watch.Elapsed.TotalSeconds; ExitCode = $process.ExitCode; Passed = $passed; StdoutPath = $stdout; StderrPath = $stderr; StdoutBytes = (Get-Item -LiteralPath $stdout).Length; StderrBytes = (Get-Item -LiteralPath $stderr).Length; Artifact = $artifactInfo }
    $record | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $caseRoot 'result.json') -Encoding utf8
    $cases.Add($record)
    Write-Output "$Name passed=$passed exit=$($process.ExitCode)"
    if (-not $passed) { throw "Guard fixture failed: $Name; actual streams retained at $caseRoot" }
}
$failure = $null
try {
    if ($CaseSet -eq 'All') {
    foreach ($command in @('build', 'run', 'install', 'test')) { Invoke-GuardProbe ('missing-vendor-' + $command) @($command) $true }
    [IO.File]::WriteAllText($probeSource, "package mygo`n$marker`n")
    Invoke-GuardProbe 'missing-vendor-manifest' @('build') $true
    Set-ValidFixture
    [IO.File]::WriteAllText($probeSource, "package mygo`n$marker`nfunc start(){go cleanUpdateLeftovers()}`n")
    Invoke-GuardProbe 'unsafe-startup' @('build') $true
    [IO.File]::WriteAllText($probeSource, 'package mygo')
    Invoke-GuardProbe 'missing-patch' @('build') $true
    Set-ValidFixture
    [IO.File]::WriteAllText($probeManifest, '# github.com/egoist/mygo v0.8.4')
    Invoke-GuardProbe 'wrong-vendor-version' @('build') $true
    Set-ValidFixture
    $retirementError = 'MyGo bitmap-disposal patch is incomplete or changed'
    Remove-Item -LiteralPath $probePatchManifest
    Invoke-GuardProbe 'missing-disposal-manifest' @('build') $true -RejectMessage $retirementError
    Set-ValidFixture
    [IO.File]::AppendAllText($probePatchManifest, ' ')
    Invoke-GuardProbe 'changed-disposal-manifest' @('test') $true -RejectMessage $retirementError
    Set-ValidFixture
    foreach ($entry in @(
        @{Name='public-bitmap';Path='vendor/github.com/egoist/mygo/ui/bitmap.go'},
        @{Name='d3d11';Path='vendor/github.com/egoist/mygo/internal/gpu/d3d11/d3d11.go'},
        @{Name='metal';Path='vendor/github.com/egoist/mygo/internal/gpu/metal/present.go'},
        @{Name='gl';Path='vendor/github.com/egoist/mygo/internal/gpu/gl/gl.go'},
        @{Name='focused-tests';Path='vendor/github.com/egoist/mygo/internal/gpu/retirement_test.go'},
        @{Name='disposal-patch';Path='dependency-patches/mygo-v0.8.3-bitmap-dispose.patch'},
        @{Name='startup-patch';Path='dependency-patches/mygo-v0.8.3-no-startup-cleanup.patch'}
    )) {
        [IO.File]::AppendAllText((Join-Path $probeRoot $entry.Path), ' ')
        Invoke-GuardProbe ('changed-'+$entry.Name) @('build') $true -RejectMessage $retirementError
        Set-ValidFixture
    }
    Remove-Item -LiteralPath (Join-Path $probeRoot 'vendor/github.com/egoist/mygo/internal/scene/retirement.go')
    Invoke-GuardProbe 'missing-retirement-source' @('build') $true -RejectMessage $retirementError
    Set-ValidFixture
    [IO.File]::AppendAllText((Join-Path $probeVendor 'ui/text_input_client.go'), ' ')
    Invoke-GuardProbe 'changed-native-input' @('test') $true -RejectMessage 'MyGo native-input supplement is incomplete'
    Set-ValidFixture
    foreach ($entry in @(
        @{Name='uppercase-C';Args=@('-C',$nativeRoot,'build')},
        @{Name='uppercase-C-equals';Args=@(('-C='+$nativeRoot),'build')},
        @{Name='double-C';Args=@(('--C='+$nativeRoot),'build')},
        @{Name='modfile';Args=@('build','-modfile','alternate.mod')},
        @{Name='modfile-equals';Args=@('build','--modfile=alternate.mod')},
        @{Name='overlay';Args=@('build','-overlay','alternate.json')},
        @{Name='overlay-equals';Args=@('test','--overlay=alternate.json')},
        @{Name='mod-mod';Args=@('build','-mod=mod')},
        @{Name='mod-readonly';Args=@('build','--mod=readonly')},
        @{Name='mod-separate';Args=@('build','-mod','mod')}
    )) { Invoke-GuardProbe ('args-' + $entry.Name) $entry.Args $true }
    foreach ($entry in @(
        @{Name='module';Value='-mod=mod'}, @{Name='double-module';Value='--mod=readonly'},
        @{Name='quoted-module';Value='"-mod=mod"'}, @{Name='modfile';Value='-modfile=alternate.mod'},
        @{Name='quoted-modfile';Value="'--modfile=alternate path.mod'"},
        @{Name='overlay';Value='-overlay=alternate.json'}, @{Name='quoted-overlay';Value='"--overlay=alternate file.json"'},
        @{Name='uppercase-C';Value='-C=elsewhere'}
    )) { Invoke-GuardProbe ('env-' + $entry.Name) @('test') $true @{GOFLAGS=$entry.Value} }
    $tester = Join-Path $probeRoot 'fixture tester.exe'
    Invoke-GuardProbe 'lowercase-test-c' @('test','-c','-o',$tester,'.') $false @{} $tester
    $normalExe = Join-Path $probeRoot 'ordinary build.exe'
    Invoke-GuardProbe 'ordinary-build-vendor' @('build','-mod=vendor','-o',$normalExe,'.') $false @{} $normalExe
    $flagsExe = Join-Path $probeRoot 'quoted flags.exe'
    Invoke-GuardProbe 'quoted-useful-GOFLAGS' @('build','-o',$flagsExe,'.') $false @{GOFLAGS='"-ldflags=-s -w" -mod=vendor'} $flagsExe
    $verboseArgs = @('test','-count=1','-v','-run','^TestFixture$','-timeout=30s','.')
    $verboseEnvironment = @{LEVNOTE_DIRECT_PROBE='1';GOFLAGS='-mod=vendor'}
    Invoke-GuardProbe 'direct-verbose-run-arguments' $verboseArgs $false $verboseEnvironment -DirectInvocation -ExpectedStdout '=== RUN   TestFixture'
    Invoke-GuardProbe 'array-verbose-run-arguments' $verboseArgs $false $verboseEnvironment -ExpectedStdout '=== RUN   TestFixture'
    $directTester = Join-Path $probeRoot 'direct fixture tester.exe'
    Invoke-GuardProbe 'direct-test-c-o-arguments' @('test','-count=1','-v','-c','-o',$directTester,'.') $false @{} $directTester -DirectInvocation
    Invoke-GuardProbe 'direct-run-package' @('run','.','-r','-g','-v','-Verbose','-Debug','-GoArguments','-RefreshModuleCache') $false -DirectInvocation -ExpectedStdout '[-r -g -v -Verbose -Debug -GoArguments -RefreshModuleCache]'
    Invoke-GuardProbe 'direct-env-goroot' @('env','GOROOT') $false -DirectInvocation -ExpectedStdout (Join-Path $probeRoot 'tools/go')
    Invoke-GuardProbe 'direct-uppercase-C' @('-C',$nativeRoot,'build') $true -DirectInvocation
    Invoke-GuardProbe 'direct-mod-override' @('test','-v','-mod=mod','.') $true -DirectInvocation
    Invoke-GuardProbe 'direct-overlay' @('build','-overlay','alternate.json') $true -DirectInvocation
    }
    Set-ValidFixture
    # These inputs would be effective and invalid in ordinary Go. The wrapper
    # must actually emit output while isolating them, not merely report env off.
    $work = Join-Path $probeRoot 'external go.work'
    [IO.File]::WriteAllText($work, "go 1.27.3`nuse ./missing-external-module`n")
    $persisted = Join-Path $probeRoot 'persisted go env'
    [IO.File]::WriteAllText($persisted, "GOFLAGS=-modfile=does-not-exist.mod`n")
    if ($CaseSet -eq 'All') {
        $isolatedExe = Join-Path $probeRoot 'isolated build.exe'
        Invoke-GuardProbe 'workspace-persisted-config-isolated' @('build','-o',$isolatedExe,'.') $false @{GOWORK=$work;GOENV=$persisted} $isolatedExe
    }
    # GOENV=off disables the configuration file; Go reports its effective path
    # as empty. GOWORK retains the literal off value. Check named JSON fields.
    Invoke-GuardProbe 'effective-context-off' @('env','-json','GOWORK','GOENV') $false @{GOWORK=$work;GOENV=$persisted} '' @{GOWORK='off';GOENV=''}
    $cacheRoot = Join-Path $evidenceRoot '.localtools/levnote-go'
    $foreign = Join-Path $probeRoot 'caller cache'
    $ambient = @{
        GOCACHE=$foreign; GOMODCACHE=$foreign; GOPATH=$foreign; GOCACHEPROG='missing-cache-program'
        GOTMPDIR=$foreign; TEMP=$foreign; TMP=$foreign; TMPDIR=$foreign; TEST_TELEMETRY_DIR=$foreign
    }
    $expected = @{
        GOCACHE=Join-Path $cacheRoot 'build'
        GOMODCACHE=Join-Path $cacheRoot 'mod'
        GOPATH=Join-Path $cacheRoot 'path'
        GOTMPDIR=Join-Path $cacheRoot 't'
        GOTELEMETRYDIR=Join-Path $cacheRoot 'telemetry'
        GOCACHEPROG=''; GOTELEMETRY='off'; GOPROXY='off'; GOSUMDB='off'; GOVCS='*:off'; GOTOOLCHAIN='local'
    }
    Invoke-GuardProbe 'checkout-cache' (@('env','-json') + $expected.Keys) $false $ambient -ExpectedEnvironment $expected
    Invoke-GuardProbe 'go-error-restores-environment' @('env','-json','-u') $true $ambient -RejectMessage 'cannot use -json with -u'
    if ($CaseSet -eq 'All') {
        Invoke-GuardProbe 'test-temp-directory' @('test','-count=1','.') $false $ambient

        # Cross the real size threshold without reserving gigabytes on disk.
        $leasePath = Join-Path $cacheRoot 'build-cache.lock'
        $bucket = Join-Path $cacheRoot 'build/00'
        $large = Join-Path $bucket (('0' * 64) + '-d')
        $recent = Join-Path $bucket (('0' * 63) + '1-a')
        $newer = Join-Path $bucket (('0' * 63) + '2-d')
        $unrelated = Join-Path $bucket 'keep.txt'
        $now = [DateTime]::UtcNow
        foreach ($path in @($large, $recent, $newer, $unrelated)) {
            New-Item -ItemType File -Path $path | Out-Null
        }
        fsutil.exe sparse setflag $large | Out-Null
        if ($LASTEXITCODE -ne 0 -or !([IO.File]::GetAttributes($large) -band [IO.FileAttributes]::SparseFile)) {
            throw 'Cache fixture requires sparse file support.'
        }
        $stream = [IO.File]::OpenWrite($large)
        try { $stream.SetLength(2GB) } finally { $stream.Dispose() }
        [IO.File]::SetLastWriteTimeUtc($large, $now.AddHours(-4))
        [IO.File]::SetLastWriteTimeUtc($newer, $now.AddHours(-3))
        [IO.File]::SetLastWriteTimeUtc($unrelated, $now.AddHours(-5))
        $cacheTest = @('test','-count=1','.')
        Invoke-GuardProbe 'cache-throttled' $cacheTest $false
        if (![IO.File]::Exists($large)) { throw 'Repeated cache check within 30 minutes.' }
        [IO.File]::SetLastWriteTimeUtc($leasePath, $now.AddHours(-1))
        $otherBuild = [IO.File]::Open($leasePath, 'Open', 'ReadWrite', 'ReadWrite')
        try {
            Invoke-GuardProbe 'cache-shared' $cacheTest $false
            if (![IO.File]::Exists($large)) { throw 'Trim ran during a concurrent build.' }
        } finally { $otherBuild.Dispose() }
        Invoke-GuardProbe 'cache-trim' $cacheTest $false
        if ([IO.File]::Exists($large)) { throw 'Old cache object survived trimming.' }
        foreach ($path in @($recent, $newer, $unrelated)) {
            if (![IO.File]::Exists($path)) { throw "Unexpected cache deletion: $path" }
        }
    }
    if (Test-Path -LiteralPath $foreign) { throw 'A command created the caller cache.' }
    [IO.File]::WriteAllText($probeSource, 'package mygo')
    Invoke-GuardProbe 'refresh-unpatched-mod-edit' @('mod','edit','-go=1.27.3') $false
    # A tiny local module exists only in the explicitly supplied offline cache.
    $reviewed = Join-Path $evidenceRoot 'reviewed cache'
    $downloadRoot = Join-Path $reviewed 'cache/download/example.local/probe/@v'
    [IO.Directory]::CreateDirectory($downloadRoot) | Out-Null
    $modFile = Join-Path $downloadRoot 'v1.0.0.mod'
    [IO.File]::WriteAllText($modFile, "module example.local/probe`n`ngo 1.27.3`n")
    [IO.File]::WriteAllText((Join-Path $downloadRoot 'v1.0.0.info'), '{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}')
    $zip = [IO.Compression.ZipFile]::Open((Join-Path $downloadRoot 'v1.0.0.zip'), 'Create')
    try {
        [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $modFile, 'example.local/probe@v1.0.0/go.mod') | Out-Null
    } finally { $zip.Dispose() }
    Invoke-GuardProbe 'refresh-reviewed-cache' @('mod','download','-json','example.local/probe@v1.0.0') $false $ambient -RefreshModuleCache $reviewed
    Invoke-GuardProbe 'refresh-cache-restricted' @('env','GOMODCACHE') $true -RefreshModuleCache $reviewed -RejectMessage 'RefreshModuleCache requires mod download or mod vendor.'
} catch { $failure = $_.Exception.Message }
$summary = [ordered]@{ RecordedAtUtc = [DateTime]::UtcNow.ToString('o'); Status = $(if ($failure) {'FAIL'} else {'PASS'}); CaseSet = $CaseSet; Fixture = $probeRoot; GuardCopySHA256 = (Get-FileHash -LiteralPath $probeWrapper -Algorithm SHA256).Hash; SourceGuardSHA256 = (Get-FileHash -LiteralPath (Join-Path $PSScriptRoot 'go.ps1') -Algorithm SHA256).Hash; Passed = @($cases | Where-Object {$_.Passed}).Count; Total = $cases.Count; Cases = $cases; Error = $failure; Scope = 'Tiny isolated fixture modules and actual pinned toolchain; no production vendor mutation or product execution.' }
$summary | ConvertTo-Json -Depth 7 | Set-Content -LiteralPath (Join-Path $evidenceRoot 'result.json') -Encoding utf8
if ($failure) { throw $failure }

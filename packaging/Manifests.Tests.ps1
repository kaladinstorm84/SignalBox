$packaging = $PSScriptRoot
$savedToken = $env:GH_TOKEN
$savedSummary = $env:GITHUB_STEP_SUMMARY
$savedTestState = $global:SignalBoxManifestTestState

# This fake intercepts every gh invocation, including writes. Tests never contact GitHub.
function gh {
    [CmdletBinding()]
    param(
        [Parameter(Position = 0, ValueFromRemainingArguments = $true)]
        [string[]] $Arguments,
        [Parameter(ValueFromPipeline = $true)]
        [string] $InputObject
    )
    process {
        $global:LASTEXITCODE = 0
        if ($Arguments[0] -eq 'repo') {
            $global:SignalBoxManifestTestState.forkArguments = $Arguments
            if ($global:SignalBoxManifestTestState.failFork) { $global:LASTEXITCODE = 1 }
            return
        }
        $method = $Arguments[4]
        $endpoint = $Arguments[5]
        $body = if ($InputObject) { $InputObject | ConvertFrom-Json } else { $null }
        $state = $global:SignalBoxManifestTestState
        $state.calls.Add([pscustomobject] @{ method = $method; endpoint = $endpoint; body = $body })
        if ($endpoint -eq $state.failEndpoint) {
            $global:LASTEXITCODE = 1
            return
        }
        $result = switch -Regex ($endpoint) {
            '^user$' { @{ login = 'release-bot' }; break }
            '/pulls\?' { $state.pulls; break }
            '^repos/release-bot/(Main|winget-pkgs)$' {
                @{ fork = $true; parent = @{ full_name = $state.upstream } }; break
            }
            '^repos/(ScoopInstaller/Main|microsoft/winget-pkgs)$' {
                @{ default_branch = 'upstream-default' }; break
            }
            '/git/ref/heads/upstream-default$' { @{ object = @{ sha = 'upstream-commit' } }; break }
            '/git/matching-refs/' {
                if ($state.branchExists) {
                    @(@{ ref = 'refs/heads/signalbox-v1.2.3'; object = @{ sha = 'branch-commit' } })
                } else { @() }
                break
            }
            '/git/commits/upstream-commit$' { @{ tree = @{ sha = 'upstream-tree' } }; break }
            '/git/commits/branch-commit$' { @{ tree = @{ sha = 'branch-tree' } }; break }
            '/git/trees$' {
                $sha = 'new-tree'
                if ($state.branchExists -and -not $state.changedBranch) { $sha = 'branch-tree' }
                if ($state.alreadyUpstream) { $sha = 'upstream-tree' }
                @{ sha = $sha }; break
            }
            '/git/commits$' { @{ sha = 'new-commit' }; break }
            '/git/refs$' { @{ ref = $body.ref }; break }
            '/compare/' {
                $files = @($state.expectedPaths | ForEach-Object { @{ filename = $_; status = 'added' } })
                if ($state.unrelatedChanges) { $files += @{ filename = 'README.md'; status = 'modified' } }
                @{ files = $files }; break
            }
            '/pulls$' { @{ html_url = "https://github.com/$($state.upstream)/pull/123" }; break }
            default { throw "Unexpected GitHub request: $method $endpoint" }
        }
        if ($endpoint -match '/pulls\?|/git/matching-refs/') {
            if ($null -eq $result) { return '[]' }
            return ConvertTo-Json -InputObject @($result) -Depth 20 -Compress
        }
        ConvertTo-Json -InputObject $result -Depth 20 -Compress
    }
}

try {
    Describe 'Manifest generation' {
        BeforeEach {
            $global:SignalBoxManifestTestState = @{ badChecksum = $false; missingChecksum = $false }
            Mock Invoke-WebRequest {
                if ($Uri -like '*/SHA256SUMS.txt') {
                    $hash = 'f' * 64
                    if (-not $global:SignalBoxManifestTestState.badChecksum) {
                        $archive = Join-Path (Split-Path $OutFile) 'signalbox-v1.2.3-windows-amd64.zip'
                        $hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
                    }
                    $filename = if ($global:SignalBoxManifestTestState.missingChecksum) { 'other.zip' } else { 'signalbox-v1.2.3-windows-amd64.zip' }
                    [IO.File]::WriteAllText($OutFile, "$hash  $filename`n")
                } else {
                    [IO.File]::WriteAllText($OutFile, 'release archive fixture')
                }
            }
        }

        It 'generates all winget manifests using portable installer and default locale fields' {
            & "$packaging\winget\New-WingetManifest.ps1" -Tag v1.2.3 -OutputDirectory "$TestDrive\winget" -Repository example/SignalBox
            $path = "$TestDrive\winget\kaladinstorm84.SignalBox\1.2.3"
            @(Get-ChildItem $path -Filter '*.yaml').Count | Should Be 3
            $installer = Get-Content "$path\kaladinstorm84.SignalBox.installer.yaml" -Raw
            $installer | Should Match 'RelativeFilePath: signalbox.exe'
            $installer | Should Match 'PortableCommandAlias: signalbox'
            $installer | Should Match 'NestedInstallerType: portable'
            $installer | Should Match 'https://github.com/example/SignalBox/releases/download/v1.2.3/'
            $locale = Get-Content "$path\kaladinstorm84.SignalBox.locale.en-US.yaml" -Raw
            $locale | Should Match 'ManifestType: defaultLocale'
            $locale | Should Match 'https://github.com/example/SignalBox/blob/v1.2.3/LICENSE'
            Assert-MockCalled Invoke-WebRequest -Times 2 -Exactly -Scope It
        }

        It 'generates a 64-bit Scoop manifest with usable update checksum matching' {
            & "$packaging\scoop\New-ScoopManifest.ps1" -Tag v1.2.3 -OutputDirectory "$TestDrive\scoop"
            $manifest = Get-Content "$TestDrive\scoop\signalbox.json" -Raw | ConvertFrom-Json
            $manifest.version | Should Be '1.2.3'
            $manifest.architecture.'64bit'.url | Should Match '/v1.2.3/signalbox-v1.2.3-windows-amd64.zip$'
            $manifest.checkver | Should Be 'github'
            $url = $manifest.autoupdate.architecture.'64bit'.url.Replace('$version', '1.2.4')
            $url | Should Match '/v1.2.4/signalbox-v1.2.4-windows-amd64.zip$'
            $regex = $manifest.autoupdate.hash.regex.Replace('$sha256', '([a-fA-F0-9]{64})').Replace('$basename', [regex]::Escape('signalbox-v1.2.4-windows-amd64.zip'))
            ("$('a' * 64)  signalbox-v1.2.4-windows-amd64.zip`r`n" -match $regex) | Should Be $true
            ("$('a' * 64)  signalbox-v1.2.4-linux-amd64.tar.gz`n" -match $regex) | Should Be $false
            Assert-MockCalled Invoke-WebRequest -Times 2 -Exactly -Scope It
        }

        foreach ($manager in 'winget', 'scoop') {
            It "rejects a mismatched $manager archive before writing manifests" {
                $global:SignalBoxManifestTestState.badChecksum = $true
                $scriptPath = Join-Path $packaging "$manager\New-${manager}Manifest.ps1"
                { & $scriptPath -Tag v1.2.3 -OutputDirectory "$TestDrive\bad-$manager" } | Should Throw 'Checksum mismatch'
                Test-Path "$TestDrive\bad-$manager" | Should Be $false
            }
            It "rejects a missing checksum for $manager" {
                $global:SignalBoxManifestTestState.missingChecksum = $true
                $scriptPath = Join-Path $packaging "$manager\New-${manager}Manifest.ps1"
                { & $scriptPath -Tag v1.2.3 -OutputDirectory "$TestDrive\missing-$manager" } | Should Throw 'has no entry'
            }
            It "rejects prereleases for $manager" {
                $scriptPath = Join-Path $packaging "$manager\New-${manager}Manifest.ps1"
                { & $scriptPath -Tag v1.2.3-rc.1 -OutputDirectory "$TestDrive\prerelease" } | Should Throw
                Assert-MockCalled Invoke-WebRequest -Times 0 -Exactly -Scope It
            }
        }
    }

    Describe 'Manifest pull request submission' {
        BeforeEach {
            $env:GH_TOKEN = 'test-only-not-a-token'
            $env:GITHUB_STEP_SUMMARY = "$TestDrive\summary.txt"
            $global:SignalBoxManifestTestState = @{
                calls = New-Object 'System.Collections.Generic.List[object]'
                forkArguments = @()
                upstream = 'ScoopInstaller/Main'
                expectedPaths = @('bucket/signalbox.json')
                pulls = @()
                branchExists = $false
                changedBranch = $false
                unrelatedChanges = $false
                alreadyUpstream = $false
                failEndpoint = ''
                failFork = $false
            }
            $state = $global:SignalBoxManifestTestState
            [IO.File]::WriteAllText("$TestDrive\signalbox.json", '{"version":"1.2.3"}')
        }

        It 'forks Scoop Main, commits only the manifest from upstream and opens a PR' {
            & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive
            ($state.forkArguments -join ' ') | Should Be 'repo fork ScoopInstaller/Main --clone=false --remote=false'
            $tree = $state.calls | Where-Object endpoint -eq 'repos/release-bot/Main/git/trees'
            $tree.body.base_tree | Should Be 'upstream-tree'
            @($tree.body.tree).Count | Should Be 1
            $tree.body.tree[0].path | Should Be 'bucket/signalbox.json'
            $tree.body.tree[0].content | Should Be '{"version":"1.2.3"}'
            $commit = $state.calls | Where-Object endpoint -eq 'repos/release-bot/Main/git/commits'
            $commit.body.parents[0] | Should Be 'upstream-commit'
            $pr = $state.calls | Where-Object endpoint -eq 'repos/ScoopInstaller/Main/pulls'
            $pr.body.base | Should Be 'upstream-default'
            $pr.body.head | Should Be 'release-bot:signalbox-v1.2.3'
            (Get-Content $env:GITHUB_STEP_SUMMARY -Raw) | Should Match '/ScoopInstaller/Main/pull/123'
            @($state.calls | Where-Object method -eq 'PATCH').Count | Should Be 0
        }

        It 'submits the three winget files under the versioned community path' {
            $state.upstream = 'microsoft/winget-pkgs'
            $source = "$TestDrive\kaladinstorm84.SignalBox\1.2.3"
            New-Item -ItemType Directory $source -Force | Out-Null
            foreach ($suffix in '', '.installer', '.locale.en-US') {
                [IO.File]::WriteAllText("$source\kaladinstorm84.SignalBox$suffix.yaml", 'PackageVersion: 1.2.3')
            }
            & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager winget -Tag v1.2.3 -ManifestDirectory $TestDrive
            $tree = $state.calls | Where-Object endpoint -eq 'repos/release-bot/winget-pkgs/git/trees'
            @($tree.body.tree).Count | Should Be 3
            foreach ($entry in $tree.body.tree) {
                $entry.path | Should Match '^manifests/k/kaladinstorm84/SignalBox/1.2.3/kaladinstorm84.SignalBox.*\.yaml$'
            }
            @($state.calls | Where-Object endpoint -eq 'repos/microsoft/winget-pkgs/pulls').Count | Should Be 1
        }

        foreach ($prState in 'open', 'merged') {
            It "reuses a $prState PR without altering the branch or creating a fork" {
                $mergedAt = if ($prState -eq 'merged') { '2026-01-01T00:00:00Z' } else { $null }
                $global:SignalBoxManifestTestState.pulls = @(@{ state = 'open'; merged_at = $mergedAt; html_url = 'https://github.com/ScoopInstaller/Main/pull/123' })
                if ($prState -eq 'merged') { $global:SignalBoxManifestTestState.pulls[0].state = 'closed' }
                & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive
                @($global:SignalBoxManifestTestState.calls | Where-Object method -ne 'GET').Count | Should Be 0
                $global:SignalBoxManifestTestState.forkArguments.Count | Should Be 0
            }
        }

        It 'does not resubmit a closed, unmerged PR' {
            $state.pulls = @(@{ state = 'closed'; merged_at = $null; html_url = 'https://github.com/ScoopInstaller/Main/pull/123' })
            { & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive } | Should Throw 'closed without merging'
            @($state.calls | Where-Object method -ne 'GET').Count | Should Be 0
        }

        It 'resumes after branch creation without writing a second commit or ref' {
            $state.branchExists = $true
            & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive
            @($state.calls | Where-Object endpoint -eq 'repos/release-bot/Main/git/commits').Count | Should Be 0
            @($state.calls | Where-Object endpoint -eq 'repos/release-bot/Main/git/refs').Count | Should Be 0
            @($state.calls | Where-Object endpoint -eq 'repos/ScoopInstaller/Main/pulls').Count | Should Be 1
        }

        It 'does not overwrite a changed branch' {
            $state.branchExists = $true
            $state.changedBranch = $true
            { & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive } | Should Throw 'different manifests'
            @($state.calls | Where-Object endpoint -eq 'repos/ScoopInstaller/Main/pulls').Count | Should Be 0
        }

        It 'does not submit unrelated changes from an existing branch' {
            $state.branchExists = $true
            $state.unrelatedChanges = $true
            { & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive } | Should Throw 'unrelated changes'
        }

        It 'does not open an empty PR when upstream already has identical manifests' {
            $state.alreadyUpstream = $true
            & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive
            @($state.calls | Where-Object endpoint -eq 'repos/ScoopInstaller/Main/pulls').Count | Should Be 0
            @($state.calls | Where-Object endpoint -eq 'repos/release-bot/Main/git/commits').Count | Should Be 0
        }

        It 'requires an explicit token before invoking GitHub' {
            $env:GH_TOKEN = ''
            { & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive } | Should Throw 'GH_TOKEN is required'
            $state.calls.Count | Should Be 0
        }

        It 'stops on a fork failure' {
            $state.failFork = $true
            { & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive } | Should Throw 'Could not create or reuse a fork'
            @($state.calls | Where-Object method -ne 'GET').Count | Should Be 0
        }

        foreach ($endpoint in 'repos/release-bot/Main/git/commits', 'repos/release-bot/Main/git/refs', 'repos/ScoopInstaller/Main/pulls') {
            It "surfaces API failure at $endpoint without executing later requests" {
                $state.failEndpoint = $endpoint
                { & "$packaging\Submit-ManifestPullRequest.ps1" -PackageManager scoop -Tag v1.2.3 -ManifestDirectory $TestDrive } | Should Throw 'GitHub API failed'
                $state.calls[$state.calls.Count - 1].endpoint | Should Be $endpoint
            }
        }
    }
} finally {
    $env:GH_TOKEN = $savedToken
    $env:GITHUB_STEP_SUMMARY = $savedSummary
    $global:SignalBoxManifestTestState = $savedTestState
}

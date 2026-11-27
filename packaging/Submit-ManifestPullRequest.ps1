<#
.SYNOPSIS
Forks a community repository and opens a PR containing generated manifests.

.DESCRIPTION
Requires gh and GH_TOKEN for a personal GitHub account. Forks are created under
that account. Existing open or merged PRs are reused without changing them.
No default branches are changed and no branches are force-pushed.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory)]
    [ValidateSet('winget', 'scoop')]
    [string] $PackageManager,

    [Parameter(Mandatory)]
    [ValidatePattern('^v[0-9]+\.[0-9]+\.[0-9]+$', Options = 'None')]
    [string] $Tag,

    [Parameter(Mandatory)]
    [string] $ManifestDirectory,

    [ValidatePattern('^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$')]
    [string] $Repository = 'kaladinstorm84/SignalBox'
)

$ErrorActionPreference = 'Stop'
if ([string]::IsNullOrWhiteSpace($env:GH_TOKEN)) {
    throw 'GH_TOKEN is required. Configure the PACKAGE_MANAGER_TOKEN Actions secret for cross-repository submissions.'
}
if (-not (Get-Command gh -ErrorAction SilentlyContinue)) {
    throw 'gh was not found. Install GitHub CLI: https://cli.github.com/'
}

function Invoke-GitHubApi([string] $Endpoint, [string] $Method = 'GET', [hashtable] $Body) {
    $arguments = @('api', '--hostname', 'github.com', '--method', $Method, $Endpoint)
    if ($null -ne $Body) {
        $OutputEncoding = New-Object System.Text.UTF8Encoding($false)
        $output = $Body | ConvertTo-Json -Depth 20 -Compress | & gh @arguments --input -
    } else {
        $output = & gh @arguments
    }
    if ($LASTEXITCODE -ne 0) {
        throw "GitHub API failed: $Method $Endpoint (exit code $LASTEXITCODE). Check the token permissions and the gh error above."
    }
    # Unroll JSON arrays consistently in Windows PowerShell and pwsh.
    return ($output | ConvertFrom-Json)
}

function Write-SubmissionResult([string] $Message) {
    Write-Host $Message
    if ($env:GITHUB_STEP_SUMMARY) {
        $Message | Add-Content -LiteralPath $env:GITHUB_STEP_SUMMARY -Encoding utf8
    }
}

$version = $Tag.Substring(1)
$branch = "signalbox-$Tag"
if ($PackageManager -eq 'winget') {
    $upstream = 'microsoft/winget-pkgs'
    $source = Join-Path (Join-Path $ManifestDirectory 'kaladinstorm84.SignalBox') $version
    $destination = "manifests/k/kaladinstorm84/SignalBox/$version"
    $names = @('kaladinstorm84.SignalBox.yaml', 'kaladinstorm84.SignalBox.installer.yaml', 'kaladinstorm84.SignalBox.locale.en-US.yaml')
    $title = "New version: kaladinstorm84.SignalBox version $version"
} else {
    $upstream = 'ScoopInstaller/Main'
    $source = $ManifestDirectory
    $destination = 'bucket'
    $names = @('signalbox.json')
    $title = "signalbox: $version"
}
$entries = @(
    foreach ($name in $names) {
        $path = Join-Path $source $name
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
            throw "Manifest not found: $path. Generate the manifests before submitting."
        }
        @{
            path = "$destination/$name"
            mode = '100644'
            type = 'blob'
            content = [IO.File]::ReadAllText((Resolve-Path -LiteralPath $path).Path)
        }
    }
)

$login = (Invoke-GitHubApi 'user').login
if ([string]::IsNullOrWhiteSpace($login)) { throw 'GitHub did not return the authenticated account login.' }
$head = "${login}:$branch"
$pulls = @(Invoke-GitHubApi "repos/$upstream/pulls?state=all&head=$head&per_page=100")
if ($pulls.Count -gt 1) { throw "Multiple PRs found for $head in $upstream. Resolve them manually before retrying." }
if ($pulls.Count -eq 1) {
    $pull = $pulls[0]
    if ($pull.state -eq 'open' -or $pull.merged_at) {
        Write-SubmissionResult "$PackageManager submission already exists (preserved unchanged): $($pull.html_url)"
        return
    }
    throw "The submission PR was closed without merging: $($pull.html_url). Review the maintainer feedback and reopen it manually if appropriate."
}

& gh repo fork $upstream --clone=false --remote=false | Out-Host
if ($LASTEXITCODE -ne 0) { throw "Could not create or reuse a fork of $upstream (exit code $LASTEXITCODE)." }
$fork = "$login/$(($upstream -split '/')[1])"
$forkInfo = Invoke-GitHubApi "repos/$fork"
if (-not $forkInfo.fork -or $forkInfo.parent.full_name -ine $upstream) {
    throw "$fork is not a direct fork of $upstream. Resolve the repository name conflict before retrying."
}

$baseBranch = (Invoke-GitHubApi "repos/$upstream").default_branch
if ([string]::IsNullOrWhiteSpace($baseBranch)) { throw "No default branch returned for $upstream." }
$baseRef = Invoke-GitHubApi "repos/$upstream/git/ref/heads/$baseBranch"
$baseCommit = Invoke-GitHubApi "repos/$upstream/git/commits/$($baseRef.object.sha)"
$refs = @(Invoke-GitHubApi "repos/$fork/git/matching-refs/heads/$branch")
$existing = @($refs | Where-Object { $_.ref -ceq "refs/heads/$branch" })
if ($existing.Count -gt 0) {
    # A previous run may have created the branch but failed before opening its PR.
    $commit = Invoke-GitHubApi "repos/$fork/git/commits/$($existing[0].object.sha)"
    $tree = Invoke-GitHubApi "repos/$fork/git/trees" 'POST' @{ base_tree = $commit.tree.sha; tree = $entries }
    if ($tree.sha -ne $commit.tree.sha) {
        throw "$fork branch $branch has different manifests. Inspect it manually; it will not be overwritten."
    }
    $comparison = Invoke-GitHubApi "repos/$upstream/compare/$($baseRef.object.sha)...$head"
    if (@($comparison.files).Count -eq 0) {
        Write-SubmissionResult "$PackageManager manifests for $Tag are already present upstream; no PR needed."
        return
    }
    foreach ($file in $comparison.files) {
        if ($file.filename -cnotin $entries.path -or $file.status -notin @('added', 'modified')) {
            throw "$fork branch $branch includes unrelated changes. Inspect it manually before submitting."
        }
    }
} else {
    # Use the current upstream tree, not the fork's potentially stale default branch.
    $tree = Invoke-GitHubApi "repos/$fork/git/trees" 'POST' @{ base_tree = $baseCommit.tree.sha; tree = $entries }
    if ($tree.sha -eq $baseCommit.tree.sha) {
        Write-SubmissionResult "$PackageManager manifests for $Tag are already present upstream; no PR needed."
        return
    }
    $commit = Invoke-GitHubApi "repos/$fork/git/commits" 'POST' @{
        message = "$title`n`nCo-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>"
        tree = $tree.sha
        parents = @($baseRef.object.sha)
    }
    $null = Invoke-GitHubApi "repos/$fork/git/refs" 'POST' @{ ref = "refs/heads/$branch"; sha = $commit.sha }
}

$pull = Invoke-GitHubApi "repos/$upstream/pulls" 'POST' @{
    title = $title
    head = $head
    base = $baseBranch
    body = "Release: https://github.com/$Repository/releases/tag/$Tag`n`nGenerated from the published Windows x64 archive after verifying its SHA-256 against SHA256SUMS.txt. Community validation and maintainer review are still required."
}
Write-SubmissionResult "$PackageManager submission opened: $($pull.html_url)"

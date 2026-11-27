# Package manager scripts

Run these PowerShell 5.1+ scripts from the repository root for an already
published stable `vMAJOR.MINOR.PATCH` tag:

```powershell
.\packaging\chocolatey\New-ChocolateyPackage.ps1 -Tag v1.2.3 -OutputDirectory dist\choco
.\packaging\winget\New-WingetManifest.ps1 -Tag v1.2.3 -OutputDirectory dist\winget
.\packaging\scoop\New-ScoopManifest.ps1 -Tag v1.2.3 -OutputDirectory dist\scoop
```

All three generators download the Windows x64 ZIP and `SHA256SUMS.txt`, check the
downloaded archive's SHA-256, and fail on missing or mismatched checksums.
`-Repository owner/repo` overrides the release source (default:
`kaladinstorm84/SignalBox`).

| Script | Output under `-OutputDirectory` | Extra prerequisite |
| --- | --- | --- |
| [New-ChocolateyPackage.ps1](chocolatey/New-ChocolateyPackage.ps1) | `signalbox.MAJOR.MINOR.PATCH.nupkg` | Chocolatey |
| [New-WingetManifest.ps1](winget/New-WingetManifest.ps1) | Three YAML files in `kaladinstorm84.SignalBox/MAJOR.MINOR.PATCH/` | None |
| [New-ScoopManifest.ps1](scoop/New-ScoopManifest.ps1) | `signalbox.json` | None |

The Chocolatey script runs `choco pack`. Install/uninstall testing and `choco push`
are separate release workflow steps, not actions performed by that script.

## Automatic fork and PR submission

[Submit-ManifestPullRequest.ps1](Submit-ManifestPullRequest.ps1) accepts:

- `-PackageManager winget|scoop`
- `-Tag vMAJOR.MINOR.PATCH`
- `-ManifestDirectory`: the output root passed to the corresponding generator
- `-Repository owner/repo`: release repository used in the PR description

It requires GitHub CLI and `GH_TOKEN` in the environment. These commands **write
to GitHub**:

```powershell
.\packaging\Submit-ManifestPullRequest.ps1 -PackageManager winget -Tag v1.2.3 -ManifestDirectory dist\winget
.\packaging\Submit-ManifestPullRequest.ps1 -PackageManager scoop -Tag v1.2.3 -ManifestDirectory dist\scoop
```

The fixed targets are `microsoft/winget-pkgs` and `ScoopInstaller/Main`.
The script creates/reuses a personal fork, commits the generated files on a
release-specific branch, and opens a PR. Existing open/merged PRs are preserved;
closed, unmerged PRs and conflicting branch contents require manual intervention.
No branch is force-pushed.

See [Package managers](../help/package-managers.md) for the
`PACKAGE_MANAGER_TOKEN` secret, per-channel enable switches, retries, and
community acceptance requirements. Artifact generation works without that secret.

## Validation

The focused Pester tests mock downloads and all GitHub writes:

```powershell
$result = Invoke-Pester -Script .\packaging\Manifests.Tests.ps1 -PassThru
if ($result.FailedCount -gt 0) { throw 'Packaging tests failed' }
```

The tests use Pester 3/4 syntax (Windows PowerShell includes Pester 3.4).
For a generated winget manifest, validate the **directory**, not only the version
file:

```powershell
winget validate --manifest .\dist\winget\kaladinstorm84.SignalBox\1.2.3
```

See [Releasing](../help/releasing.md) for the full release process.

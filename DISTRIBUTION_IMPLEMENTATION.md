# winget and Scoop distribution

The release workflow generates manifests and can automatically create forks,
commit the manifests, and open PRs to `microsoft/winget-pkgs` and
`ScoopInstaller/Main`. This automates submission, not community approval.

## Setup

Configure the `PACKAGE_MANAGER_TOKEN` repository secret with a personal account's
classic GitHub PAT (`public_repo` scope), then set `WINGET_SUBMIT_PR=true` and
`SCOOP_SUBMIT_PR=true` as repository variables. Forks belong to the token owner.
Each channel can be disabled independently, retaining artifact generation.

See [Package managers](help/package-managers.md) for full setup, permission
requirements, retry behavior, and manual commands.

## Implementation

- [Release workflow](.github/workflows/release.yml): stable-only manifest jobs
  run after GitHub publication. Artifacts are uploaded before submission so they
  remain available if submission fails.
- [Winget generator](packaging/winget/New-WingetManifest.ps1): generates version,
  installer, and default-locale manifests for the portable Windows x64 executable.
- [Scoop generator](packaging/scoop/New-ScoopManifest.ps1): generates the 64-bit
  manifest with version discovery and checksum-based update settings.
- [Submission script](packaging/Submit-ManifestPullRequest.ps1): uses `gh` and the
  GitHub Git data API to avoid cloning the large community repositories.
- [Packaging tests](packaging/Manifests.Tests.ps1): cover generation, checksum
  failures, both PR targets, retries, existing PRs, conflicting branches, and API
  failures with mocked network calls.

Both generators download the Windows ZIP and compare its actual SHA-256 with
the published checksum before emitting manifests.

New branches start from the current upstream default branch, not a stale fork.
Only manifest files are committed. Neither upstream nor fork default branches
are changed, and no branch is force-pushed. Existing open or merged PRs are
reported unchanged; a rejected PR is not automatically resubmitted. A branch
left by a failed submission is reused only if its manifests still match and it
has no unrelated changes.

GitHub release publication, native builds/tests, and Chocolatey behavior are
unchanged. Prereleases skip both manifest jobs.

## Validation and availability

Run the focused tests and validate generated winget files using the commands in
[Packaging](packaging/README.md#validation). Tests do not submit public PRs or
install packages. End-to-end community CI and acceptance still require a real
submission with the configured token.

Only advertise the public installation commands after the relevant package has
been accepted and indexed. In particular, Scoop Main's inclusion criteria still
apply even when a PR is generated automatically.

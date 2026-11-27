# Distribution to winget and Scoop

[Back to releasing](releasing.md)

Stable releases generate manifests from the published Windows x64 ZIP and verify
its SHA-256 against `SHA256SUMS.txt`. The release workflow retains the
`winget-manifest` and `scoop-manifest` artifacts for 90 days.

The same jobs can **create forks, commit manifests, and open pull requests** to:

- [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs)
- [ScoopInstaller/Main](https://github.com/ScoopInstaller/Main)

Submission is not acceptance: community checks and maintainer review still apply.
Scoop Main has [inclusion criteria](https://github.com/ScoopInstaller/Scoop/wiki/Criteria-for-including-apps-in-the-main-bucket);
automation does not bypass them. If the package is rejected, disable Scoop
submission and consider a custom bucket instead. No custom bucket is created by
this workflow.

## One-time setup

Under **Settings > Secrets and variables > Actions** in the SignalBox repository:

1. Add the repository secret **`PACKAGE_MANAGER_TOKEN`**: a classic GitHub personal
   access token with the **`public_repo`** scope. Use a personal account permitted
   to fork both upstream repositories. The token must be able to create public
   forks, write commits/branches in those forks, and open upstream PRs.
2. Add the repository variable **`WINGET_SUBMIT_PR`** with value **`true`**.
3. Add the repository variable **`SCOOP_SUBMIT_PR`** with value **`true`**.

Use an expiration date and rotate the secret when needed. Never put a token in
source files or pass it as a command-line argument. The built-in `GITHUB_TOKEN`
is scoped to SignalBox and cannot perform these cross-repository operations.
The documented setup uses a classic PAT because fine-grained tokens have
limitations for contributions to public repositories the token owner does not
own. Organization policies may restrict classic tokens or forking.

Forks are created under the **token owner's account**, using the names
`winget-pkgs` and `Main`. Existing forks are reused; a repository with the same
name that is not a direct fork causes an explicit error. Renamed forks are not
automatically discovered.

The switches are independent. Leave either variable unset or set it to `false`
to keep that channel in generation-only mode. The job summary explicitly reports
disabled submission. If submission is enabled but the token is absent, expired,
or insufficiently privileged, the job fails rather than pretending it submitted.

## What happens on a stable release

After GitHub publication succeeds, each manifest job:

1. Downloads and verifies the published Windows ZIP.
2. Generates manifests and uploads the artifact.
3. If enabled, runs [Submit-ManifestPullRequest.ps1](../packaging/Submit-ManifestPullRequest.ps1).
4. Creates or reuses the token owner's fork.
5. Creates a `signalbox-vMAJOR.MINOR.PATCH` branch based on the **current upstream
   default branch**, committing only the generated manifests.
6. Opens a PR and writes its URL to the job summary.

The submission uses GitHub's Git data API via `gh`, avoiding a checkout of the
large winget repository. It does not modify either repository's default branch,
force-push branches, merge PRs, or publish a package directly.

Paths submitted upstream:

- winget: `manifests/k/kaladinstorm84/SignalBox/MAJOR.MINOR.PATCH/` (three YAML files)
- Scoop: `bucket/signalbox.json` (one JSON file, Windows 64-bit)

Prerelease tags skip both jobs. GitHub release creation and Chocolatey submission
remain unchanged. A submission failure does not undo an already published release,
and manifests are still available as artifacts.

## Retries and maintainer feedback

Re-run **only the failed manifest job**, not the whole release workflow:

- An existing open or merged PR for the same account and release branch is
  reported without changing it. This preserves any maintainer edits.
- If a previous run created a branch but failed before opening the PR, a retry
  reuses it only if its manifests match and it contains no unrelated changes.
- A closed, unmerged PR causes a failure. Review feedback and reopen it manually
  if appropriate; the job does not create replacement PRs to bypass rejection.
- A changed branch is not overwritten. Inspect it manually before retrying.
- Transient GitHub errors, including a newly created fork not yet being ready,
  are reported as failures and can be retried safely.

If a maintainer requests manifest changes, edit the PR branch directly. Re-running
the job deliberately does not replace an existing PR's contents. Never replace a
published release archive: its checksum is already referenced by package managers.

## Manual generation and submission

Run from the SignalBox repository root using PowerShell 5.1 or later:

```powershell
.\packaging\winget\New-WingetManifest.ps1 -Tag v1.2.3 -OutputDirectory dist\winget
.\packaging\scoop\New-ScoopManifest.ps1 -Tag v1.2.3 -OutputDirectory dist\scoop
winget validate --manifest .\dist\winget\kaladinstorm84.SignalBox\1.2.3
```

With `gh` installed and `GH_TOKEN` supplied securely in the environment, these
commands perform the same fork/commit/PR operations as CI:

```powershell
.\packaging\Submit-ManifestPullRequest.ps1 -PackageManager winget -Tag v1.2.3 -ManifestDirectory dist\winget
.\packaging\Submit-ManifestPullRequest.ps1 -PackageManager scoop -Tag v1.2.3 -ManifestDirectory dist\scoop
```

Alternatively, download the artifacts and submit the files at the upstream paths
listed above yourself. The winget artifact contains the version directory and its
three files; the Scoop artifact contains `signalbox.json`.

For Scoop installation testing on a disposable Windows environment:

```powershell
scoop install .\dist\scoop\signalbox.json
signalbox version
scoop uninstall signalbox
```

The Scoop manifest includes `checkver` and `autoupdate` settings for **bucket
maintainer tooling**; those settings do not themselves submit updates to GitHub.
You can test version discovery using Scoop's `bin\checkver.ps1` script.

## Installation after acceptance

Once the relevant PR is merged and the package is available in the public source:

```powershell
winget install --id kaladinstorm84.SignalBox --exact
scoop install signalbox
```

Approval and indexing times vary; no availability date is guaranteed.

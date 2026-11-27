# Quick start: winget and Scoop submission

1. In repository **Settings > Secrets and variables > Actions**, add:
   - Secret `PACKAGE_MANAGER_TOKEN`: a personal account's classic GitHub PAT with
     `public_repo` permission.
   - Variable `WINGET_SUBMIT_PR`: `true`.
   - Variable `SCOOP_SUBMIT_PR`: `true`.
2. Commit and push the release changes, then create and push a new stable tag:

   ```powershell
   git tag v1.2.3
   git push origin v1.2.3
   ```

3. After GitHub publication, the jobs generate manifests, upload artifacts, create
   or reuse the token owner's forks, and open PRs to `microsoft/winget-pkgs` and
   `ScoopInstaller/Main`. The job summaries contain the PR URLs.
4. Follow community checks and review. Submission does not guarantee acceptance
   or make the package immediately installable.

Without the enable variables, jobs only generate artifacts for manual submission.
With a switch enabled but a missing/invalid token, submission fails explicitly.
Prerelease tags skip both jobs.

Re-run only a failed manifest job. Existing PRs are reused without overwriting
reviewer changes; closed, unmerged PRs require manual attention.

See [Package managers](help/package-managers.md) for setup and retries,
[Packaging](packaging/README.md) for local commands/tests, and
[Releasing](help/releasing.md) for the complete release procedure.

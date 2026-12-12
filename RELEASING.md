<!-- SPDX-License-Identifier: MPL-2.0 -->

# Releasing

Releases are published by the **Release provider** workflow when the owner pushes a `v`-prefixed prerelease tag, such as `v0.2.0-alpha.2`.

1. Add a `## <version>` section to `CHANGELOG.md` and merge it to `main`.
2. Tag the merged commit and push the tag:

   ```sh
   git tag v0.2.0-alpha.2 origin/main
   git push origin v0.2.0-alpha.2
   ```

3. Approve the `registry-release` environment deployment when the package jobs pass.

The workflow first waits for the Tests workflow on `main` to pass for the tagged commit, so tag a commit whose `main` CI is green or running. It then builds the Darwin and Linux amd64/arm64 packages twice and compares them, signs the checksums, publishes the GitHub release, then waits for the Terraform Registry to ingest it and runs `terraform init` against the published version. The changelog section becomes the release notes.

Releases are not flagged as pre-releases on GitHub, because the Terraform Registry ignores those; the `-alpha` version still keeps Terraform from selecting them automatically.

Never move or reuse a tag; release a new version instead. If a run fails after creating a draft release, inspect the draft before retrying.

## One-time setup

- `registry-release` environment: `nicholas-r-king` as required reviewer, a tag rule for `v*`, secrets `GPG_PRIVATE_KEY` and `PASSPHRASE`, and variables `GPG_FINGERPRINT` and `IRU_RELEASE_SETUP=reviewers-and-signing-configured`.
- Repository variable `IRU_RELEASE_ENABLED=true`.
- The signing key's public half registered with the Terraform Registry namespace.

If the release published but its Registry checks didn't run, run the **Verify Registry release** workflow with the tag, its full commit SHA and the signing key fingerprint.

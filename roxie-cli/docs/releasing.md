# Releasing Roxie CLI

This document explains the release automation files and how to use them.

## Files Added

### `.goreleaser.yml`

Defines how release artifacts are built and packaged.

- Builds `roxie-cli` from `main: .`
- Targets:
  - `darwin/amd64`
  - `darwin/arm64`
  - `linux/amd64`
  - `linux/arm64`
  - `windows/amd64`
  - `windows/arm64`
- Uses `CGO_ENABLED=0` for portable binaries
- Creates archives named like `roxie-cli_<version>_<os>_<arch>`
- Includes `README.md` in each archive
- Generates `checksums.txt`

### `.github/workflows/release.yml`

Defines CI release publishing in GitHub Actions.

- Triggers on git tags that match `v*` (example: `v0.1.0`)
- Can also be started manually with `workflow_dispatch`
- Runs GoReleaser with:
  - `release --clean`
- Publishes artifacts to GitHub Releases using `GITHUB_TOKEN`

## How to Publish

1. Commit and push your latest code.
2. Create and push a version tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

3. Open the repository's **Actions** tab and confirm the release workflow passes.
4. Open the new GitHub Release and verify assets were uploaded.

## Local Dry Run (Optional)

If you have GoReleaser installed locally, you can test packaging without publishing:

```bash
goreleaser release --snapshot --clean
```

Artifacts are generated locally in `dist/`.

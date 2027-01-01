# Releases

perfgo follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html). A release is an annotated `v1.2.3` tag on `main`; pushing the tag triggers GitHub Actions.

Removed/renamed API fields, environment variables, CLI options or exit codes, and destructive migrations require a major version. Backward-compatible features require a minor version; fixes and documentation require a patch version.

## Publish

1. Move `[Unreleased]` entries in [CHANGELOG.md](../CHANGELOG.md) into a dated version section and update its comparison links.
2. Commit as `chore(release): 1.2.3`, open a pull request and merge after CI passes.
3. Tag and push:

   ```sh
   git switch main && git pull
   git tag -a v1.2.3 -m v1.2.3
   git push origin v1.2.3
   ```

4. Watch the Release workflow. Re-run failed jobs when the cause is external; never move a tag to fix code. Publish a patch release instead.

The workflow:

- builds `perfgo-api` and `perfgo-worker` for `linux/amd64` and `linux/arm64`, then pushes them to GHCR;
- runs [scripts/dist.sh](../scripts/dist.sh) to build Linux/macOS amd64/arm64 CLI archives and SHA-256 checksums;
- verifies each binary reports the tag version;
- creates the GitHub release with the changelog section and installation commands;
- moves the compatible major Action tag with [scripts/move-major-tag.sh](../scripts/move-major-tag.sh).

There is no native Windows archive because benchmark cancellation uses Unix process groups; use WSL.

## Check locally

From the exact tagged commit:

```sh
make dist VERSION=v1.2.3
```

Archives are written to `dist/` as `perfgo_1.2.3_<os>_<arch>.tar.gz`. The script refuses a dirty or different commit because the embedded version would not match the tag.

## GitHub Marketplace

Marketplace publication is a manual step on the GitHub release; GitHub provides no API for it. Open the release, choose **Edit**, enable **Publish this Action to the GitHub Marketplace**, select categories and update the release. Validate that the `action.yml` name is available before publishing. Repeat for each version that should be listed.

The Action itself is referenced by repository and tag, for example `malo-42/perfgo@v1`, independently of its Marketplace display name.

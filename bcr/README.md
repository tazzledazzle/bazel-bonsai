# Bazel Central Registry files

This directory contains the metadata files used when publishing `bazel_bonsai`
to the [Bazel Central Registry](https://registry.bazel.build) (BCR).

## Files

| File | Purpose |
|---|---|
| `metadata.json` | Module-level metadata (maintainers, versions list). Updated when a new version is added. |
| `source.json.tmpl` | Template for per-version `source.json`. The release workflow fills `{VERSION}` and the SHA-256 integrity hash. |

## How a release reaches the BCR

1. Push a tag (`v0.2.0`) — the release workflow fires.
2. GoReleaser builds binaries and creates a GitHub Release with a source archive.
3. The workflow computes the SHA-256 of the `.tar.gz` archive and renders `source.json`.
4. The `publish-to-bcr` action opens a pull request against
   `bazelbuild/bazel-central-registry` adding:
   ```
   modules/bazel_bonsai/
   ├── metadata.json          ← updated versions list
   └── 0.2.0/
       ├── MODULE.bazel       ← copy of this repo's MODULE.bazel at the tag
       └── source.json        ← rendered from source.json.tmpl
   ```
5. BCR maintainers review and merge the PR.
6. Users can then write `bazel_dep(name = "bazel_bonsai", version = "0.2.0")`.

## Manual submission

If the automated workflow fails, submit manually:

```bash
# 1. Fork bazelbuild/bazel-central-registry
# 2. Create the version directory
mkdir -p modules/bazel_bonsai/0.2.0

# 3. Copy MODULE.bazel from the tag
curl -sL https://raw.githubusercontent.com/tazzledazzle/bazel-bonsai/v0.2.0/MODULE.bazel \
  > modules/bazel_bonsai/0.2.0/MODULE.bazel

# 4. Compute integrity
curl -sL https://github.com/tazzledazzle/bazel-bonsai/archive/refs/tags/v0.2.0.tar.gz \
  | sha256sum

# 5. Write source.json (substitute SHA from step 4, converted to base64)
# 6. Update metadata.json versions list
# 7. Open a PR against bazelbuild/bazel-central-registry
```

See the [BCR contributing guide](https://github.com/bazelbuild/bazel-central-registry/blob/main/docs/README.md)
for full instructions.

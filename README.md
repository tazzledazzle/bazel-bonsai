# bazel-bonsai 🌿

[![CI](https://github.com/tazzledazzle/bazel-bonsai/actions/workflows/ci.yml/badge.svg)](https://github.com/tazzledazzle/bazel-bonsai/actions/workflows/ci.yml)
[![Release](https://github.com/tazzledazzle/bazel-bonsai/actions/workflows/release.yml/badge.svg)](https://github.com/tazzledazzle/bazel-bonsai/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/tazzledazzle/bazel-bonsai.svg)](https://pkg.go.dev/github.com/tazzledazzle/bazel-bonsai)
[![BCR](https://img.shields.io/badge/Bazel%20Central%20Registry-bazel__bonsai-blue)](https://registry.bazel.build/modules/bazel_bonsai)

A CLI that detects, lists, and removes unused targets from a Bazel workspace.

```
$ bonsai detect --workspace=.
✗ 3 unused targets (total: 142, reachable: 139)

  //legacy:old_parser    (go_library)
  //tools:debug_helper   (go_library)
  //vendor/x:unused_lib  (go_library)
```

## Why

Large Bazel monorepos accumulate targets that nothing depends on — dead libraries, superseded utilities, copy-paste skeletons. These targets slow down `bazel query //...`, bloat build graphs, and confuse new contributors. `bazel-bonsai` finds them and removes them safely.

## Installation

### Homebrew (macOS / Linux)

```bash
brew install tazzledazzle/tap/bazel-bonsai
```

### go install

```bash
go install github.com/tazzledazzle/bazel-bonsai/cmd/bonsai@latest
```

### Download a binary

Grab a pre-built binary from the [releases page](https://github.com/tazzledazzle/bazel-bonsai/releases).  
Builds are available for Linux (amd64, arm64), macOS (amd64, arm64), and Windows (amd64).

### Bazel (via Bazel Central Registry)

Add to your `MODULE.bazel`:

```starlark
bazel_dep(name = "bazel_bonsai", version = "0.1.0")
```

Then run the tool as a Bazel target:

```bash
bazel run @bazel_bonsai//cmd/bonsai -- detect --workspace=$BUILD_WORKSPACE_DIRECTORY
```

Or add CI enforcement with the `bonsai_unused_check` macro (see [CI Enforcement](#ci-enforcement)).

## Usage

### Detect unused targets

```bash
# Auto-detect roots (binaries + tests) and report unused targets
bonsai detect --workspace=/path/to/repo

# Specify roots explicitly
bonsai detect --workspace=. --root=//app:server --root=//app:cli

# JSON output for scripting
bonsai detect --workspace=. --json

# Fail with exit code 1 if any unused targets are found (for CI)
bonsai detect --workspace=. --fail-if-found
```

### Remove unused targets

```bash
# Dry-run (default): preview what would be removed
bonsai remove --workspace=.

# Interactive: shows plan, asks for confirmation
bonsai remove --workspace=. --dry-run=false

# Non-interactive: apply immediately (for scripts / CI)
bonsai remove --workspace=. --dry-run=false --force

# Safety limit: abort if more than N targets would be removed
bonsai remove --workspace=. --dry-run=false --force --max-remove=20

# Exclude specific targets from removal
bonsai remove --workspace=. --exclude=//legacy:kept_for_now
```

> **Note:** `--dry-run` is `true` by default. You must pass `--dry-run=false` to modify any files.

### Common flags

| Flag | Default | Description |
|---|---|---|
| `--workspace` | `.` | Path to Bazel workspace root |
| `--root` | _(auto)_ | Root labels (repeatable); overrides auto-detection |
| `--auto-detect-roots` | `true` | Treat `*_binary` and `*_test` targets as roots |
| `--exclude` | _(none)_ | Labels to omit from results (repeatable) |
| `--json` | `false` | Emit JSON instead of terminal output |
| `--dry-run` | `true` | Preview only; do not modify files |
| `--force` | `false` | Skip confirmation prompt |
| `--max-remove` | `10` | Abort if unused count exceeds this (`0` = unlimited) |

## CI Enforcement

### Option 1: `--fail-if-found` flag

```yaml
# .github/workflows/ci.yml excerpt
- name: Check for unused Bazel targets
  run: bonsai detect --workspace=. --fail-if-found
```

### Option 2: Native Bazel target via the Starlark macro

After adding `bazel_bonsai` to your `MODULE.bazel`, load the macro:

```starlark
# BUILD.bazel
load("@bazel_bonsai//starlark:defs.bzl", "bonsai_unused_check")

bonsai_unused_check(
    name = "unused_targets_check",
    bonsai_bin = "@bazel_bonsai//cmd/bonsai",
    roots = [
        "//app:server",
        "//app:worker",
    ],
    exclude = [
        "//legacy:deprecated_lib",
    ],
)
```

```bash
bazel test //:unused_targets_check
```

This creates a standard `sh_test` target that plugs into `bazel test //...` and your existing CI.

### Option 3: Reachability aspect (build-time manifest)

For large repos where `bazel query` is slow, the reachability aspect generates manifests at build time:

```bash
bazel build //... \
  --aspects=@bazel_bonsai//starlark:aspect.bzl%reachability_aspect \
  --output_groups=reachability_manifest
```

Then feed the manifests to the CLI to skip the query step:

```bash
bonsai detect --manifest-dir=$(bazel info bazel-bin) --workspace=.
```

## Architecture

```
bazel-bonsai/
├── cmd/bonsai/          ← CLI entrypoint (cobra)
├── internal/
│   ├── graph/           ← DAG: BFS reachability, root detection
│   ├── query/           ← bazel query runner + output parser
│   ├── analysis/        ← unused target detection (set difference)
│   └── mutator/
│       └── buildfile/   ← BUILD file AST editing (bazelbuild/buildtools)
├── pkg/reporter/        ← JSON + terminal output
└── starlark/
    ├── aspect.bzl       ← reachability_aspect (build-time manifests)
    ├── defs.bzl         ← bonsai_unused_check() macro
    └── tests/           ← Starlark unit tests
```

Detection uses `bazel query //... --output=label_kind` for the full target universe, then BFS from the root set to find the reachable subset. Unused = universe − reachable.

Removal uses [`github.com/bazelbuild/buildtools/build`](https://github.com/bazelbuild/buildtools) to parse and rewrite BUILD files as ASTs — the same library used by `buildozer` and `gazelle` — which preserves formatting, comments, and `load()` statements.

## Development

### Prerequisites

- Go 1.23+
- Bazel 7+ (Bzlmod)

### Build and test

```bash
# Run all Go tests
go test ./...

# Build the binary
go build -o bonsai ./cmd/bonsai

# Run with Bazel
bazel test //...
```

### Project layout conventions

- `internal/` packages are not part of the public API
- `pkg/` packages are stable and importable by other modules
- Tests live alongside their packages (`*_test.go`)
- The `Runner` interface in `internal/query` is the seam for testing without spawning Bazel

### Adding a new language's root kinds

Edit `internal/graph/roots.go` and add entries to `rootKinds`. The fallback suffix match (`_binary`, `_test`) covers most language rules already.

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feat/my-change`
3. Add tests for new behaviour (the project follows TDD)
4. Run `go test ./...` and ensure all tests pass
5. Open a pull request — CI will run tests across Linux, macOS, and Windows

Please open an issue before starting significant work so we can discuss the approach.

## License

Apache 2.0 — see [LICENSE](LICENSE).

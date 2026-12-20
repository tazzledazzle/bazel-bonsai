"""
bazel-bonsai: Starlark definitions for unused-target CI enforcement.

Usage in a BUILD.bazel file:
    load("//starlark:defs.bzl", "bonsai_unused_check")

    bonsai_unused_check(
        name = "unused_targets_check",
        bonsai_bin = "//cmd/bonsai",
        roots = [
            "//app:server",
            "//app:cli",
        ],
        # Optional: labels to exclude from the unused report.
        exclude = [
            "//legacy:deprecated_lib",
        ],
    )

Then run in CI:
    bazel test //:unused_targets_check
"""

def bonsai_unused_check(
        name,
        bonsai_bin,
        roots,
        exclude = [],
        size = "small",
        tags = [],
        **kwargs):
    """Creates a sh_test that fails if unused targets are detected.

    The test shells out to the bonsai binary with --fail-if-found, which
    exits non-zero when unused targets exist. This gives you a standard
    `bazel test` target for CI enforcement without custom rule machinery.

    Args:
        name:       Name of the generated sh_test target.
        bonsai_bin: Label of the bonsai go_binary (e.g. "//cmd/bonsai").
        roots:      List of root target labels to anchor the reachability walk.
        exclude:    List of target labels to exclude from the unused report.
        size:       Bazel test size (default "small"; may need "medium" for large repos).
        tags:       Extra tags forwarded to the sh_test.
        **kwargs:   Additional attrs forwarded to sh_test.
    """
    if not roots:
        fail("bonsai_unused_check requires at least one entry in 'roots'")

    roots_flags = " ".join(["--root=" + r for r in roots])
    exclude_flags = " ".join(["--exclude=" + e for e in exclude])

    # Generate the test script as a genrule so the binary path is resolved
    # at build time by Bazel's label expansion.
    script_name = name + "_script"
    native.genrule(
        name = script_name,
        srcs = [],
        outs = [name + "_runner.sh"],
        cmd = """cat > $@ << 'SCRIPT'
#!/usr/bin/env bash
set -euo pipefail
exec "$(rlocation {bin})" detect \\
  --workspace="$$BUILD_WORKSPACE_DIRECTORY" \\
  --fail-if-found \\
  {roots} \\
  {exclude}
SCRIPT
chmod +x $@""".format(
            bin = label_to_rlocation(bonsai_bin),
            roots = roots_flags,
            exclude = exclude_flags,
        ),
        executable = True,
        visibility = ["//visibility:private"],
    )

    native.sh_test(
        name = name,
        srcs = [script_name],
        data = [bonsai_bin],
        size = size,
        tags = tags + ["bonsai", "unused-check"],
        **kwargs
    )

def label_to_rlocation(label):
    """Converts a Bazel label to a runfiles path suitable for rlocation().

    Examples:
        //cmd/bonsai:bonsai  →  cmd/bonsai/bonsai
        //app:server         →  app/server
        //:root              →  root
    """
    # Strip the leading // exactly, split on the : package/target separator,
    # then join with / — handles the root-package case (//:foo → foo).
    if label.startswith("//"):
        label = label[2:]
    parts = label.split(":", 1)
    if len(parts) == 2 and parts[0] == "":
        # Root package: //:target → target
        return parts[1]
    return "/".join(parts)

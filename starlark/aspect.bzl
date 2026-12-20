"""
Reachability aspect: marks every target visited during a build as reachable.

This aspect is an optional complement to the Go CLI detector. It can be used
to generate a reachability manifest at build time, which the CLI can consume
instead of running `bazel query` itself — useful in environments where
query is slow or restricted.

Usage:
    bazel build //... \
      --aspects=//starlark:aspect.bzl%reachability_aspect \
      --output_groups=reachability_manifest

The manifest files can then be fed to `bonsai detect --manifest-dir=<path>`.
"""

ReachabilityInfo = provider(
    doc = "Carries the set of transitively reachable target labels.",
    fields = {
        "reachable": "depset of label strings reachable from this target",
    },
)

def _reachability_aspect_impl(target, ctx):
    """Collect transitive reachability and write a per-target manifest."""

    # Gather reachability from all deps that also carry ReachabilityInfo.
    transitive_sets = []
    for attr in _dep_attrs(ctx):
        for dep in attr:
            if ReachabilityInfo in dep:
                transitive_sets.append(dep[ReachabilityInfo].reachable)

    reachable = depset(
        direct = [str(target.label)],
        transitive = transitive_sets,
    )

    # Write the reachable set for this target to a manifest file.
    manifest = ctx.actions.declare_file(
        "{}.reachable.txt".format(target.label.name),
    )
    ctx.actions.write(
        output = manifest,
        content = "\n".join(reachable.to_list()),
    )

    return [
        ReachabilityInfo(reachable = reachable),
        OutputGroupInfo(reachability_manifest = depset([manifest])),
    ]

def _dep_attrs(ctx):
    """Yields lists of deps from common dependency attributes."""
    result = []
    for attr_name in ("deps", "srcs", "data", "exports"):
        attr = getattr(ctx.rule.attr, attr_name, None)
        if attr and type(attr) == type([]):
            result.append(attr)
    return result

reachability_aspect = aspect(
    implementation = _reachability_aspect_impl,
    # Propagate along all common dep-carrying attributes.
    attr_aspects = ["deps", "srcs", "data", "exports"],
    doc = """\
Aspect that walks the dependency graph and emits a reachability manifest
for each visited target. Run with --aspects=//starlark:aspect.bzl%reachability_aspect
and collect via --output_groups=reachability_manifest.
""",
)

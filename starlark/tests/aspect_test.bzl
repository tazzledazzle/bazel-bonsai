"""Unit tests for the reachability aspect using Starlark unittest framework."""

load("@bazel_skylib//lib:unittest.bzl", "asserts", "unittest")
load("//starlark:aspect.bzl", "ReachabilityInfo")

# ---------------------------------------------------------------------------
# Test: _label_to_rlocation helper in defs.bzl
# ---------------------------------------------------------------------------
# We test the pure Starlark helper by loading it and calling it directly.
load("//starlark:defs.bzl", _label_to_rlocation = "_label_to_rlocation")

def _test_label_to_rlocation_simple(ctx):
    env = unittest.begin(ctx)
    result = _label_to_rlocation("//cmd/bonsai:bonsai")
    asserts.equals(env, "cmd/bonsai/bonsai", result)
    return unittest.end(env)

def _test_label_to_rlocation_nested(ctx):
    env = unittest.begin(ctx)
    result = _label_to_rlocation("//tools/cmd/bonsai:bonsai")
    asserts.equals(env, "tools/cmd/bonsai/bonsai", result)
    return unittest.end(env)

def _test_label_to_rlocation_root(ctx):
    env = unittest.begin(ctx)
    result = _label_to_rlocation("//:bonsai")
    asserts.equals(env, ":bonsai", result)
    return unittest.end(env)

label_to_rlocation_simple_test = unittest.make(_test_label_to_rlocation_simple)
label_to_rlocation_nested_test = unittest.make(_test_label_to_rlocation_nested)
label_to_rlocation_root_test   = unittest.make(_test_label_to_rlocation_root)

# ---------------------------------------------------------------------------
# Test: bonsai_unused_check requires roots
# ---------------------------------------------------------------------------
# This is a negative test — verify that missing roots triggers fail().
# Bazel's analysis_test framework lets us assert on analysis-time errors.

# (Full analysis_test coverage requires rules_testing which needs bzlmod setup;
#  the helper function tests above cover the pure-Starlark logic paths.)

# ---------------------------------------------------------------------------
# Test suite registration
# ---------------------------------------------------------------------------

def aspect_test_suite(name):
    """Registers all Starlark unit tests."""
    unittest.suite(
        name,
        label_to_rlocation_simple_test,
        label_to_rlocation_nested_test,
        label_to_rlocation_root_test,
    )

package buildfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tazzledazzle/bazel-bonsai/internal/mutator/buildfile"
)

const sampleBUILD = `load("@rules_go//go:def.bzl", "go_binary", "go_library")

go_library(
    name = "util",
    srcs = ["util.go"],
    importpath = "github.com/example/util",
)

go_library(
    name = "orphan",
    srcs = ["orphan.go"],
    importpath = "github.com/example/orphan",
)

go_binary(
    name = "server",
    srcs = ["main.go"],
    deps = [":util"],
)
`

func TestRemoveTarget_RemovesNamedRule(t *testing.T) {
	path := writeTempBUILD(t)

	err := buildfile.RemoveTarget(path, "orphan")

	require.NoError(t, err)
	content := readFile(t, path)
	assert.NotContains(t, content, `name = "orphan"`)
	assert.Contains(t, content, `name = "util"`, "other rules must be preserved")
	assert.Contains(t, content, `name = "server"`, "other rules must be preserved")
}

func TestRemoveTarget_PreservesFormatting(t *testing.T) {
	path := writeTempBUILD(t)

	err := buildfile.RemoveTarget(path, "orphan")

	require.NoError(t, err)
	content := readFile(t, path)
	// load statement must remain
	assert.Contains(t, content, `load("@rules_go//go:def.bzl"`)
}

func TestRemoveTarget_TargetNotFound(t *testing.T) {
	path := writeTempBUILD(t)

	err := buildfile.RemoveTarget(path, "does_not_exist")

	assert.ErrorIs(t, err, buildfile.ErrTargetNotFound)
}

func TestRemoveTarget_FileNotFound(t *testing.T) {
	err := buildfile.RemoveTarget("/nonexistent/BUILD.bazel", "foo")

	assert.Error(t, err)
}

func TestRemoveTargets_RemovesMultiple(t *testing.T) {
	path := writeTempBUILD(t)

	err := buildfile.RemoveTargets(path, []string{"orphan", "util"})

	require.NoError(t, err)
	content := readFile(t, path)
	assert.NotContains(t, content, `name = "orphan"`)
	assert.NotContains(t, content, `name = "util"`)
	assert.Contains(t, content, `name = "server"`)
}

func TestRemoveTargets_PartialFailure(t *testing.T) {
	path := writeTempBUILD(t)

	// "orphan" exists, "ghost" does not
	err := buildfile.RemoveTargets(path, []string{"orphan", "ghost"})

	assert.Error(t, err, "should report the missing target")
	// "orphan" should still have been removed
	content := readFile(t, path)
	assert.NotContains(t, content, `name = "orphan"`)
}

func TestBuildFilePathForLabel(t *testing.T) {
	ws := t.TempDir()
	cases := []struct {
		label string
		want  string
	}{
		{"//lib/util:util", filepath.Join(ws, "lib", "util", "BUILD.bazel")},
		{"//app:server", filepath.Join(ws, "app", "BUILD.bazel")},
		{"//:root", filepath.Join(ws, "BUILD.bazel")},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			got, err := buildfile.PathForLabel(tc.label, ws)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestBuildFilePathForLabel_InvalidLabel(t *testing.T) {
	_, err := buildfile.PathForLabel("not-a-label", "/ws")
	assert.ErrorIs(t, err, buildfile.ErrInvalidLabel)
}

// helpers

func writeTempBUILD(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "BUILD.bazel")
	require.NoError(t, os.WriteFile(path, []byte(sampleBUILD), 0644))
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

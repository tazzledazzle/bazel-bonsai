package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tazzledazzle/bazel-bonsai/internal/analysis"
	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
)

const sampleBUILD = `load("@rules_go//go:def.bzl", "go_library")

go_library(
    name = "util",
    srcs = ["util.go"],
    importpath = "example.com/util",
)

go_library(
    name = "orphan",
    srcs = ["orphan.go"],
    importpath = "example.com/orphan",
)
`

func TestRunRemove_DryRun_NoFilesChanged(t *testing.T) {
	ws := writeTempWorkspace(t, sampleBUILD)
	result := resultWithOrphan(ws)

	opts := removeOpts{
		workspace: ws,
		dryRun:    true,
	}
	err := runRemove(opts, result)

	require.NoError(t, err)
	// File must be unchanged.
	content := readBUILD(t, ws)
	assert.Contains(t, content, `name = "orphan"`, "dry-run must not modify BUILD files")
}

func TestRunRemove_Force_RemovesTarget(t *testing.T) {
	ws := writeTempWorkspace(t, sampleBUILD)
	result := resultWithOrphan(ws)

	opts := removeOpts{
		workspace: ws,
		dryRun:    false,
		force:     true,
		maxRemove: 10,
	}
	err := runRemove(opts, result)

	require.NoError(t, err)
	content := readBUILD(t, ws)
	assert.NotContains(t, content, `name = "orphan"`)
	assert.Contains(t, content, `name = "util"`, "non-orphan targets must be preserved")
}

func TestRunRemove_MaxRemoveGuard(t *testing.T) {
	ws := writeTempWorkspace(t, sampleBUILD)

	// Two unused targets, but maxRemove=1 → should abort.
	result := &analysis.Result{
		Unused: []*graph.Target{
			{Label: "//pkg:orphan_a", Kind: "go_library"},
			{Label: "//pkg:orphan_b", Kind: "go_library"},
		},
		Reachable: map[string]struct{}{},
	}

	opts := removeOpts{
		workspace: ws,
		dryRun:    false,
		force:     true,
		maxRemove: 1,
	}
	err := runRemove(opts, result)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "refusing to remove")
}

func TestRunRemove_MaxRemoveZeroMeansUnlimited(t *testing.T) {
	ws := writeTempWorkspace(t, sampleBUILD)
	result := resultWithOrphan(ws)

	opts := removeOpts{
		workspace: ws,
		dryRun:    false,
		force:     true,
		maxRemove: 0, // unlimited
	}
	err := runRemove(opts, result)

	require.NoError(t, err)
	content := readBUILD(t, ws)
	assert.NotContains(t, content, `name = "orphan"`)
}

func TestRunRemove_NothingToRemove(t *testing.T) {
	ws := t.TempDir()

	result := &analysis.Result{
		Unused:    []*graph.Target{},
		Reachable: map[string]struct{}{"//app:server": {}},
	}

	opts := removeOpts{workspace: ws, dryRun: false, force: true}
	err := runRemove(opts, result)

	assert.NoError(t, err)
}

func TestRunRemove_DryRunPrintsLabels(t *testing.T) {
	// Capture stdout by redirecting os.Stdout temporarily.
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	ws := writeTempWorkspace(t, sampleBUILD)
	result := resultWithOrphan(ws)
	opts := removeOpts{workspace: ws, dryRun: true}
	_ = runRemove(opts, result)

	w.Close()
	os.Stdout = old
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			break
		}
	}

	out := sb.String()
	assert.Contains(t, out, "//pkg:orphan")
	assert.Contains(t, out, "dry-run")
}

// helpers

func writeTempWorkspace(t *testing.T, buildContent string) string {
	t.Helper()
	ws := t.TempDir()
	pkgDir := filepath.Join(ws, "pkg")
	require.NoError(t, os.MkdirAll(pkgDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "BUILD.bazel"), []byte(buildContent), 0644))
	return ws
}

func resultWithOrphan(_ string) *analysis.Result {
	return &analysis.Result{
		Unused: []*graph.Target{
			{Label: "//pkg:orphan", Kind: "go_library"},
		},
		Reachable: map[string]struct{}{"//pkg:util": {}},
	}
}

func readBUILD(t *testing.T, workspace string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(workspace, "pkg", "BUILD.bazel"))
	require.NoError(t, err)
	return string(b)
}

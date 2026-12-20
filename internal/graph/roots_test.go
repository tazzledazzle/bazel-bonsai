package graph_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
)

func TestDetectRoots_Binaries(t *testing.T) {
	targets := []graph.Target{
		{Label: "//app:server", Kind: "go_binary"},
		{Label: "//app:cli", Kind: "go_binary"},
		{Label: "//lib:util", Kind: "go_library"},
	}

	roots := graph.DetectRoots(targets)

	labels := rootLabels(roots)
	sort.Strings(labels)
	assert.Equal(t, []string{"//app:cli", "//app:server"}, labels)
}

func TestDetectRoots_Tests(t *testing.T) {
	targets := []graph.Target{
		{Label: "//lib:util_test", Kind: "go_test"},
		{Label: "//lib:util", Kind: "go_library"},
	}

	roots := graph.DetectRoots(targets)

	labels := rootLabels(roots)
	assert.Contains(t, labels, "//lib:util_test")
	assert.NotContains(t, labels, "//lib:util")
}

func TestDetectRoots_MultiLanguage(t *testing.T) {
	targets := []graph.Target{
		{Label: "//app:server", Kind: "go_binary"},
		{Label: "//web:app", Kind: "py_binary"},
		{Label: "//svc:handler_test", Kind: "py_test"},
		{Label: "//lib:shared", Kind: "go_library"},
	}

	roots := graph.DetectRoots(targets)

	labels := rootLabels(roots)
	sort.Strings(labels)
	assert.Equal(t, []string{"//app:server", "//svc:handler_test", "//web:app"}, labels)
}

func TestDetectRoots_EmptyInput(t *testing.T) {
	roots := graph.DetectRoots([]graph.Target{})
	assert.Empty(t, roots)
}

func TestDetectRoots_OnlyLibraries(t *testing.T) {
	targets := []graph.Target{
		{Label: "//lib:a", Kind: "go_library"},
		{Label: "//lib:b", Kind: "go_library"},
	}

	roots := graph.DetectRoots(targets)

	assert.Empty(t, roots, "pure libraries are not roots unless explicitly declared")
}

func TestIsRootKind(t *testing.T) {
	cases := []struct {
		kind string
		want bool
	}{
		{"go_binary", true},
		{"go_test", true},
		{"py_binary", true},
		{"py_test", true},
		{"java_binary", true},
		{"java_test", true},
		{"sh_binary", true},
		{"sh_test", true},
		{"go_library", false},
		{"py_library", false},
		{"filegroup", false},
		{"genrule", false},
	}

	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			assert.Equal(t, tc.want, graph.IsRootKind(tc.kind))
		})
	}
}

func rootLabels(targets []graph.Target) []string {
	out := make([]string, len(targets))
	for i, t := range targets {
		out[i] = t.Label
	}
	return out
}

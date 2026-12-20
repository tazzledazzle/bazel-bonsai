package analysis_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tazzledazzle/bazel-bonsai/internal/analysis"
	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
)

func TestDetect_BasicUnused(t *testing.T) {
	g := buildTestGraph()

	result, err := analysis.Detect(g, analysis.Options{
		Roots: []string{"//app:server"},
	})

	assert.NoError(t, err)

	labels := resultLabels(result.Unused)
	sort.Strings(labels)
	assert.Equal(t, []string{"//lib:dead_code", "//lib:orphan"}, labels)
}

func TestDetect_AutoRoots(t *testing.T) {
	g := buildTestGraph()

	// AutoDetectRoots=true should find go_binary/go_test as roots automatically.
	result, err := analysis.Detect(g, analysis.Options{
		AutoDetectRoots: true,
	})

	assert.NoError(t, err)
	// //app:server is auto-detected as root, so its deps are reachable.
	labels := resultLabels(result.Unused)
	for _, l := range labels {
		assert.NotEqual(t, "//lib:used", l)
	}
}

func TestDetect_ExplicitRootsOverrideAutoDetect(t *testing.T) {
	g := buildTestGraph()

	result, err := analysis.Detect(g, analysis.Options{
		Roots:           []string{"//app:server"},
		AutoDetectRoots: true, // explicit roots win
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestDetect_EmptyGraph(t *testing.T) {
	g := graph.New()

	result, err := analysis.Detect(g, analysis.Options{AutoDetectRoots: true})

	assert.NoError(t, err)
	assert.Empty(t, result.Unused)
}

func TestDetect_NoRootsError(t *testing.T) {
	g := buildTestGraph()

	_, err := analysis.Detect(g, analysis.Options{
		Roots:           []string{},
		AutoDetectRoots: false,
	})

	assert.ErrorIs(t, err, analysis.ErrNoRoots)
}

func TestDetect_ExcludePatterns(t *testing.T) {
	g := buildTestGraph()

	result, err := analysis.Detect(g, analysis.Options{
		Roots:           []string{"//app:server"},
		ExcludePatterns: []string{"//lib:orphan"},
	})

	assert.NoError(t, err)
	labels := resultLabels(result.Unused)
	assert.NotContains(t, labels, "//lib:orphan", "excluded targets should not appear in unused")
}

func TestResult_Summary(t *testing.T) {
	result := &analysis.Result{
		Unused:    []*graph.Target{{Label: "//a:a"}, {Label: "//b:b"}},
		Reachable: map[string]struct{}{"//c:c": {}},
	}

	sum := result.Summary()
	assert.Equal(t, 2, sum.UnusedCount)
	assert.Equal(t, 1, sum.ReachableCount)
	assert.Equal(t, 3, sum.TotalCount)
}

// helpers

func buildTestGraph() *graph.Graph {
	g := graph.New()
	g.AddTarget(graph.Target{Label: "//app:server", Kind: "go_binary"})
	g.AddTarget(graph.Target{Label: "//lib:used", Kind: "go_library"})
	g.AddTarget(graph.Target{Label: "//lib:orphan", Kind: "go_library"})
	g.AddTarget(graph.Target{Label: "//lib:dead_code", Kind: "go_library"})
	//nolint:errcheck
	g.AddEdge("//app:server", "//lib:used") //nolint:errcheck
	return g
}

func resultLabels(targets []*graph.Target) []string {
	out := make([]string, len(targets))
	for i, t := range targets {
		out[i] = t.Label
	}
	return out
}

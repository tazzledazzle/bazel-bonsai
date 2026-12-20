package graph_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
)

func TestNewGraph(t *testing.T) {
	g := graph.New()
	assert.NotNil(t, g)
	assert.Equal(t, 0, g.Len())
}

func TestGraph_AddTarget(t *testing.T) {
	g := graph.New()

	g.AddTarget(graph.Target{
		Label: "//foo:bar",
		Kind:  "go_library",
	})

	assert.Equal(t, 1, g.Len())
}

func TestGraph_AddTarget_Duplicate(t *testing.T) {
	g := graph.New()

	g.AddTarget(graph.Target{Label: "//foo:bar", Kind: "go_library"})
	g.AddTarget(graph.Target{Label: "//foo:bar", Kind: "go_library"})

	assert.Equal(t, 1, g.Len(), "duplicate targets should not inflate count")
}

func TestGraph_AddEdge(t *testing.T) {
	g := graph.New()
	g.AddTarget(graph.Target{Label: "//app:main", Kind: "go_binary"})
	g.AddTarget(graph.Target{Label: "//lib:util", Kind: "go_library"})

	err := g.AddEdge("//app:main", "//lib:util")

	require.NoError(t, err)
}

func TestGraph_AddEdge_UnknownFrom(t *testing.T) {
	g := graph.New()
	g.AddTarget(graph.Target{Label: "//lib:util", Kind: "go_library"})

	err := g.AddEdge("//unknown:target", "//lib:util")

	assert.ErrorIs(t, err, graph.ErrUnknownLabel)
}

func TestGraph_AddEdge_UnknownTo(t *testing.T) {
	g := graph.New()
	g.AddTarget(graph.Target{Label: "//app:main", Kind: "go_binary"})

	err := g.AddEdge("//app:main", "//unknown:target")

	assert.ErrorIs(t, err, graph.ErrUnknownLabel)
}

func TestGraph_Reachable_DirectDep(t *testing.T) {
	//   //app:main → //lib:a
	g := buildGraph(t,
		[]graph.Target{
			{Label: "//app:main", Kind: "go_binary"},
			{Label: "//lib:a", Kind: "go_library"},
			{Label: "//lib:orphan", Kind: "go_library"},
		},
		[][2]string{
			{"//app:main", "//lib:a"},
		},
	)

	reachable := g.Reachable([]string{"//app:main"})

	assert.Contains(t, reachable, "//app:main")
	assert.Contains(t, reachable, "//lib:a")
	assert.NotContains(t, reachable, "//lib:orphan")
}

func TestGraph_Reachable_Transitive(t *testing.T) {
	//   //app:main → //lib:a → //lib:b → //lib:c
	//   //lib:orphan (unreachable)
	g := buildGraph(t,
		[]graph.Target{
			{Label: "//app:main", Kind: "go_binary"},
			{Label: "//lib:a", Kind: "go_library"},
			{Label: "//lib:b", Kind: "go_library"},
			{Label: "//lib:c", Kind: "go_library"},
			{Label: "//lib:orphan", Kind: "go_library"},
		},
		[][2]string{
			{"//app:main", "//lib:a"},
			{"//lib:a", "//lib:b"},
			{"//lib:b", "//lib:c"},
		},
	)

	reachable := g.Reachable([]string{"//app:main"})

	assert.Len(t, reachable, 4)
	assert.NotContains(t, reachable, "//lib:orphan")
}

func TestGraph_Reachable_DiamondDep(t *testing.T) {
	//   //app:main → //lib:a
	//   //app:main → //lib:b
	//   //lib:a    → //lib:common
	//   //lib:b    → //lib:common
	g := buildGraph(t,
		[]graph.Target{
			{Label: "//app:main", Kind: "go_binary"},
			{Label: "//lib:a", Kind: "go_library"},
			{Label: "//lib:b", Kind: "go_library"},
			{Label: "//lib:common", Kind: "go_library"},
		},
		[][2]string{
			{"//app:main", "//lib:a"},
			{"//app:main", "//lib:b"},
			{"//lib:a", "//lib:common"},
			{"//lib:b", "//lib:common"},
		},
	)

	reachable := g.Reachable([]string{"//app:main"})

	assert.Len(t, reachable, 4, "diamond deps must not be double-counted")
}

func TestGraph_Reachable_Cycle(t *testing.T) {
	// Bazel disallows dep cycles but query output can include unusual graphs;
	// the traversal must not infinite-loop.
	g := graph.New()
	g.AddTarget(graph.Target{Label: "//a:a", Kind: "go_library"})
	g.AddTarget(graph.Target{Label: "//b:b", Kind: "go_library"})
	// Force a cycle by bypassing AddEdge validation — test the traversal, not validation.
	g.ForceEdge("//a:a", "//b:b")
	g.ForceEdge("//b:b", "//a:a")

	reachable := g.Reachable([]string{"//a:a"})
	assert.Contains(t, reachable, "//a:a")
	assert.Contains(t, reachable, "//b:b")
}

func TestGraph_Unused(t *testing.T) {
	g := buildGraph(t,
		[]graph.Target{
			{Label: "//app:main", Kind: "go_binary"},
			{Label: "//lib:used", Kind: "go_library"},
			{Label: "//lib:unused_a", Kind: "go_library"},
			{Label: "//lib:unused_b", Kind: "go_library"},
		},
		[][2]string{
			{"//app:main", "//lib:used"},
		},
	)

	unused := g.Unused([]string{"//app:main"})

	labels := targetLabels(unused)
	sort.Strings(labels)
	assert.Equal(t, []string{"//lib:unused_a", "//lib:unused_b"}, labels)
}

func TestGraph_Unused_MultipleRoots(t *testing.T) {
	g := buildGraph(t,
		[]graph.Target{
			{Label: "//app:main", Kind: "go_binary"},
			{Label: "//app:test", Kind: "go_test"},
			{Label: "//lib:a", Kind: "go_library"},
			{Label: "//lib:b", Kind: "go_library"},
			{Label: "//lib:orphan", Kind: "go_library"},
		},
		[][2]string{
			{"//app:main", "//lib:a"},
			{"//app:test", "//lib:b"},
		},
	)

	unused := g.Unused([]string{"//app:main", "//app:test"})

	labels := targetLabels(unused)
	assert.Equal(t, []string{"//lib:orphan"}, labels)
}

func TestGraph_AllTargets(t *testing.T) {
	g := graph.New()
	g.AddTarget(graph.Target{Label: "//a:a", Kind: "go_library"})
	g.AddTarget(graph.Target{Label: "//b:b", Kind: "go_binary"})

	all := g.AllTargets()
	labels := targetLabels(all)
	sort.Strings(labels)

	assert.Equal(t, []string{"//a:a", "//b:b"}, labels)
}

// helpers

func buildGraph(t *testing.T, targets []graph.Target, edges [][2]string) *graph.Graph {
	t.Helper()
	g := graph.New()
	for _, tgt := range targets {
		g.AddTarget(tgt)
	}
	for _, e := range edges {
		require.NoError(t, g.AddEdge(e[0], e[1]))
	}
	return g
}

func targetLabels(targets []*graph.Target) []string {
	out := make([]string, len(targets))
	for i, t := range targets {
		out[i] = t.Label
	}
	return out
}

package graph

import (
	"errors"
	"slices"
)

var ErrUnknownLabel = errors.New("unknown target label")

// Target represents a single node in the Bazel dependency graph.
type Target struct {
	Label     string
	Kind      string
	BuildFile string
}

// Graph is a directed acyclic graph of Bazel targets.
type Graph struct {
	nodes map[string]*Target
	edges map[string][]string // from label → []to labels
}

func New() *Graph {
	return &Graph{
		nodes: make(map[string]*Target),
		edges: make(map[string][]string),
	}
}

func (g *Graph) AddTarget(t Target) {
	if _, exists := g.nodes[t.Label]; exists {
		return
	}
	cp := t
	g.nodes[t.Label] = &cp
	if _, ok := g.edges[t.Label]; !ok {
		g.edges[t.Label] = nil
	}
}

func (g *Graph) AddEdge(from, to string) error {
	if _, ok := g.nodes[from]; !ok {
		return ErrUnknownLabel
	}
	if _, ok := g.nodes[to]; !ok {
		return ErrUnknownLabel
	}
	g.edges[from] = append(g.edges[from], to)
	return nil
}

// ForceEdge bypasses label validation — used in tests to inject cycles.
func (g *Graph) ForceEdge(from, to string) {
	g.edges[from] = append(g.edges[from], to)
}

func (g *Graph) Len() int {
	return len(g.nodes)
}

// Reachable returns the set of labels reachable from roots via BFS.
func (g *Graph) Reachable(roots []string) map[string]struct{} {
	visited := make(map[string]struct{}, len(g.nodes))
	queue := make([]string, 0, len(roots))
	queue = append(queue, roots...)

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if _, seen := visited[cur]; seen {
			continue
		}
		visited[cur] = struct{}{}
		queue = append(queue, g.edges[cur]...)
	}
	return visited
}

// Unused returns targets not reachable from any root.
func (g *Graph) Unused(roots []string) []*Target {
	reachable := g.Reachable(roots)
	unused := make([]*Target, 0)
	for label, t := range g.nodes {
		if _, ok := reachable[label]; !ok {
			unused = append(unused, t)
		}
	}
	return unused
}

// AllTargets returns all targets in the graph.
func (g *Graph) AllTargets() []*Target {
	out := make([]*Target, 0, len(g.nodes))
	for _, t := range g.nodes {
		out = append(out, t)
	}
	return out
}

// Target returns a single target by label, or nil.
func (g *Graph) Target(label string) *Target {
	return g.nodes[label]
}

// Labels returns all target labels in the graph.
func (g *Graph) Labels() []string {
	labels := make([]string, 0, len(g.nodes))
	for l := range g.nodes {
		labels = append(labels, l)
	}
	return labels
}

// HasLabel reports whether the graph contains a target with the given label.
func (g *Graph) HasLabel(label string) bool {
	_, ok := g.nodes[label]
	return ok
}

// Edges returns the outgoing dep labels for a target.
func (g *Graph) Edges(label string) []string {
	return slices.Clone(g.edges[label])
}

package analysis

import (
	"errors"

	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
)

var ErrNoRoots = errors.New("no root targets: provide --roots or use --auto-detect-roots")

// Options controls how detection is performed.
type Options struct {
	// Roots lists explicit root labels (take precedence over AutoDetectRoots).
	Roots []string
	// AutoDetectRoots automatically detects roots from binary/test kinds.
	AutoDetectRoots bool
	// ExcludePatterns lists labels to omit from the unused results.
	ExcludePatterns []string
}

// Result holds detection output.
type Result struct {
	Unused    []*graph.Target
	Reachable map[string]struct{}
}

// Summary is a compact statistics view of a Result.
type Summary struct {
	UnusedCount    int
	ReachableCount int
	TotalCount     int
}

func (r *Result) Summary() Summary {
	return Summary{
		UnusedCount:    len(r.Unused),
		ReachableCount: len(r.Reachable),
		TotalCount:     len(r.Unused) + len(r.Reachable),
	}
}

// Detect finds unused targets in g given opts.
func Detect(g *graph.Graph, opts Options) (*Result, error) {
	roots, err := resolveRoots(g, opts)
	if err != nil {
		return nil, err
	}

	exclude := makeExcludeSet(opts.ExcludePatterns)
	reachable := g.Reachable(roots)
	unused := filterUnused(g.Unused(roots), exclude)

	return &Result{
		Unused:    unused,
		Reachable: reachable,
	}, nil
}

func resolveRoots(g *graph.Graph, opts Options) ([]string, error) {
	if len(opts.Roots) > 0 {
		return opts.Roots, nil
	}
	if opts.AutoDetectRoots {
		all := g.AllTargets()
		flat := make([]graph.Target, len(all))
		for i, t := range all {
			flat[i] = *t
		}
		roots := graph.DetectRoots(flat)
		labels := make([]string, len(roots))
		for i, r := range roots {
			labels[i] = r.Label
		}
		return labels, nil
	}
	return nil, ErrNoRoots
}

func makeExcludeSet(patterns []string) map[string]bool {
	s := make(map[string]bool, len(patterns))
	for _, p := range patterns {
		s[p] = true
	}
	return s
}

func filterUnused(targets []*graph.Target, exclude map[string]bool) []*graph.Target {
	if len(exclude) == 0 {
		return targets
	}
	out := targets[:0]
	for _, t := range targets {
		if !exclude[t.Label] {
			out = append(out, t)
		}
	}
	return out
}

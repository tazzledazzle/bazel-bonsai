package query

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
)

var (
	ErrMalformedOutput = errors.New("malformed bazel query output")
)

// Runner executes a command and returns its combined stdout.
// The interface seam allows tests to inject stub output.
type Runner interface {
	Run(name string, args ...string) ([]byte, error)
}

// ExecRunner is the production Runner that shells out to the real bazel binary.
type ExecRunner struct{}

func (e *ExecRunner) Run(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	return cmd.Output()
}

// Querier executes Bazel queries and builds a Graph from the results.
type Querier struct {
	runner Runner
}

func New(runner Runner) *Querier {
	return &Querier{runner: runner}
}

// NewDefault returns a Querier backed by the real bazel binary.
func NewDefault() *Querier {
	return New(&ExecRunner{})
}

// AllTargets queries the full set of targets in a workspace (//...).
func (q *Querier) AllTargets(workspace string) ([]graph.Target, error) {
	out, err := q.runner.Run("bazel", "--output_base=/tmp/bonsai-query",
		"query", "//...", "--output=label_kind")
	if err != nil {
		return nil, fmt.Errorf("bazel query //...: %w", err)
	}
	return ParseTargetOutput(out)
}

// Deps queries the transitive closure of deps for the given root labels.
func (q *Querier) Deps(workspace string, roots []string) ([]graph.Target, error) {
	expr := fmt.Sprintf("deps(%s)", strings.Join(roots, " union "))
	out, err := q.runner.Run("bazel", "--output_base=/tmp/bonsai-query",
		"query", expr, "--output=label_kind")
	if err != nil {
		return nil, fmt.Errorf("bazel query deps(%v): %w", roots, err)
	}
	return ParseTargetOutput(out)
}

// BuildGraph fetches all targets and their edges, returning a populated Graph.
func (q *Querier) BuildGraph(workspace string) (*graph.Graph, error) {
	targets, err := q.AllTargets(workspace)
	if err != nil {
		return nil, err
	}

	g := graph.New()
	for _, t := range targets {
		g.AddTarget(t)
	}

	// Fetch edges: query all deps pairs using `deps(//...)` with --output=minrank
	// to get a flat from→to edge list.
	out, err := q.runner.Run("bazel", "--output_base=/tmp/bonsai-query",
		"query", "deps(//...)", "--output=minrank")
	if err != nil {
		// Non-fatal: return graph without edges if edge query fails.
		return g, nil
	}

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 2 {
			from, to := parts[0], parts[1]
			if g.HasLabel(from) && g.HasLabel(to) {
				_ = g.AddEdge(from, to)
			}
		}
	}

	return g, nil
}

// ParseTargetOutput parses the `--output=label_kind` format:
//
//	<kind> rule <label>
func ParseTargetOutput(data []byte) ([]graph.Target, error) {
	var targets []graph.Target

	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			return nil, fmt.Errorf("%w: %q", ErrMalformedOutput, line)
		}
		// format: <kind> rule <label>
		targets = append(targets, graph.Target{
			Kind:  parts[0],
			Label: parts[2],
		})
	}
	return targets, nil
}

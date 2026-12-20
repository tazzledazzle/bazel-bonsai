package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/tazzledazzle/bazel-bonsai/internal/analysis"
	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
)

// Reporter writes an analysis.Result to an output stream.
type Reporter interface {
	Write(result *analysis.Result) error
}

// JSONOutput is the schema written by JSONReporter.
type JSONOutput struct {
	Unused  []JSONTarget `json:"unused"`
	Summary JSONSummary  `json:"summary"`
}

type JSONTarget struct {
	Label string `json:"label"`
	Kind  string `json:"kind"`
}

type JSONSummary struct {
	UnusedCount    int `json:"unused_count"`
	ReachableCount int `json:"reachable_count"`
	TotalCount     int `json:"total_count"`
}

// JSONReporter writes machine-readable JSON.
type JSONReporter struct{ w io.Writer }

func NewJSON(w io.Writer) *JSONReporter { return &JSONReporter{w: w} }

func (r *JSONReporter) Write(result *analysis.Result) error {
	sum := result.Summary()
	out := JSONOutput{
		Unused: toJSONTargets(result.Unused),
		Summary: JSONSummary{
			UnusedCount:    sum.UnusedCount,
			ReachableCount: sum.ReachableCount,
			TotalCount:     sum.TotalCount,
		},
	}
	enc := json.NewEncoder(r.w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// TerminalReporter writes a human-readable summary to a terminal.
type TerminalReporter struct{ w io.Writer }

func NewTerminal(w io.Writer) *TerminalReporter { return &TerminalReporter{w: w} }

func (r *TerminalReporter) Write(result *analysis.Result) error {
	sum := result.Summary()

	unused := make([]*graph.Target, len(result.Unused))
	copy(unused, result.Unused)
	sort.Slice(unused, func(i, j int) bool {
		return unused[i].Label < unused[j].Label
	})

	if len(unused) == 0 {
		_, err := fmt.Fprintf(r.w, "✓ 0 unused targets (total: %d)\n", sum.TotalCount)
		return err
	}

	if _, err := fmt.Fprintf(r.w, "✗ %d unused targets (total: %d, reachable: %d)\n\n",
		sum.UnusedCount, sum.TotalCount, sum.ReachableCount); err != nil {
		return err
	}
	for _, t := range unused {
		if _, err := fmt.Fprintf(r.w, "  %s  (%s)\n", t.Label, t.Kind); err != nil {
			return err
		}
	}
	return nil
}

func toJSONTargets(targets []*graph.Target) []JSONTarget {
	out := make([]JSONTarget, len(targets))
	for i, t := range targets {
		out[i] = JSONTarget{Label: t.Label, Kind: t.Kind}
	}
	return out
}

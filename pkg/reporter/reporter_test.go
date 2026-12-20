package reporter_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tazzledazzle/bazel-bonsai/internal/analysis"
	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
	"github.com/tazzledazzle/bazel-bonsai/pkg/reporter"
)

func sampleResult() *analysis.Result {
	return &analysis.Result{
		Unused: []*graph.Target{
			{Label: "//lib:orphan", Kind: "go_library"},
			{Label: "//lib:dead", Kind: "go_library"},
		},
		Reachable: map[string]struct{}{
			"//app:server": {},
			"//lib:used":   {},
		},
	}
}

func TestJSONReporter_WritesValidJSON(t *testing.T) {
	var buf bytes.Buffer
	r := reporter.NewJSON(&buf)

	err := r.Write(sampleResult())

	require.NoError(t, err)
	var out reporter.JSONOutput
	require.NoError(t, json.Unmarshal(buf.Bytes(), &out))
	assert.Len(t, out.Unused, 2)
	assert.Equal(t, 2, out.Summary.ReachableCount)
	assert.Equal(t, 2, out.Summary.UnusedCount)
	assert.Equal(t, 4, out.Summary.TotalCount)
}

func TestJSONReporter_UnusedContainsLabel(t *testing.T) {
	var buf bytes.Buffer
	r := reporter.NewJSON(&buf)
	require.NoError(t, r.Write(sampleResult()))

	var out reporter.JSONOutput
	require.NoError(t, json.Unmarshal(buf.Bytes(), &out))

	labels := make([]string, len(out.Unused))
	for i, u := range out.Unused {
		labels[i] = u.Label
	}
	assert.Contains(t, labels, "//lib:orphan")
	assert.Contains(t, labels, "//lib:dead")
}

func TestTerminalReporter_ContainsUnusedLabels(t *testing.T) {
	var buf bytes.Buffer
	r := reporter.NewTerminal(&buf)

	err := r.Write(sampleResult())

	require.NoError(t, err)
	out := buf.String()
	assert.Contains(t, out, "//lib:orphan")
	assert.Contains(t, out, "//lib:dead")
}

func TestTerminalReporter_ShowsSummary(t *testing.T) {
	var buf bytes.Buffer
	r := reporter.NewTerminal(&buf)
	require.NoError(t, r.Write(sampleResult()))

	out := buf.String()
	assert.True(t,
		strings.Contains(out, "2 unused") || strings.Contains(out, "unused: 2"),
		"terminal output should show unused count",
	)
}

func TestTerminalReporter_EmptyResult(t *testing.T) {
	var buf bytes.Buffer
	r := reporter.NewTerminal(&buf)

	err := r.Write(&analysis.Result{
		Unused:    []*graph.Target{},
		Reachable: map[string]struct{}{"//app:server": {}},
	})

	require.NoError(t, err)
	out := buf.String()
	assert.True(t,
		strings.Contains(out, "0 unused") || strings.Contains(out, "no unused"),
		"empty result should indicate no unused targets",
	)
}

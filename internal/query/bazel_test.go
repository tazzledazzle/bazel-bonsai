package query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tazzledazzle/bazel-bonsai/internal/graph"
	"github.com/tazzledazzle/bazel-bonsai/internal/query"
)

// stubRunner lets tests inject fake `bazel query` output without spawning a process.
type stubRunner struct {
	output string
	err    error
}

func (s *stubRunner) Run(_ string, _ ...string) ([]byte, error) {
	return []byte(s.output), s.err
}

func TestParseTargetOutput(t *testing.T) {
	raw := `go_library rule //lib:util
go_binary rule //app:server
go_test rule //lib:util_test
`
	targets, err := query.ParseTargetOutput([]byte(raw))

	require.NoError(t, err)
	require.Len(t, targets, 3)

	assert.Equal(t, "//lib:util", targets[0].Label)
	assert.Equal(t, "go_library", targets[0].Kind)

	assert.Equal(t, "//app:server", targets[1].Label)
	assert.Equal(t, "go_binary", targets[1].Kind)
}

func TestParseTargetOutput_SkipsBlankLines(t *testing.T) {
	raw := `go_library rule //lib:util

go_binary rule //app:server
`
	targets, err := query.ParseTargetOutput([]byte(raw))

	require.NoError(t, err)
	assert.Len(t, targets, 2)
}

func TestParseTargetOutput_MalformedLine(t *testing.T) {
	raw := `not_enough_fields
go_library rule //lib:util`

	_, err := query.ParseTargetOutput([]byte(raw))

	assert.ErrorIs(t, err, query.ErrMalformedOutput)
}

func TestBazelQuerier_AllTargets(t *testing.T) {
	runner := &stubRunner{
		output: `go_library rule //lib:util
go_binary rule //app:server
`,
	}
	q := query.New(runner)

	targets, err := q.AllTargets("/fake/workspace")

	require.NoError(t, err)
	assert.Len(t, targets, 2)
}

func TestBazelQuerier_Deps(t *testing.T) {
	runner := &stubRunner{
		output: `go_library rule //lib:util
go_binary rule //app:server
`,
	}
	q := query.New(runner)

	targets, err := q.Deps("/fake/workspace", []string{"//app:server"})

	require.NoError(t, err)
	assert.Len(t, targets, 2)
}

func TestBazelQuerier_BuildGraph(t *testing.T) {
	// Two calls: AllTargets then per-dep edges.
	// We use a sequenced stub that returns different outputs per call.
	seq := &sequencedRunner{outputs: []string{
		// call 1: all targets
		`go_library rule //lib:util
go_binary rule //app:server
go_library rule //lib:orphan
`,
		// call 2: deps of all targets (edge list via rdeps/deps query)
		`//app:server //lib:util
`,
	}}
	q := query.New(seq)

	g, err := q.BuildGraph("/fake/workspace")

	require.NoError(t, err)
	assert.Equal(t, 3, g.Len())

	unused := g.Unused([]string{"//app:server"})
	labels := make([]string, len(unused))
	for i, u := range unused {
		labels[i] = u.Label
	}
	assert.Contains(t, labels, "//lib:orphan")
}

func TestBazelQuerier_RunnerError(t *testing.T) {
	runner := &stubRunner{err: assert.AnError}
	q := query.New(runner)

	_, err := q.AllTargets("/fake/workspace")

	assert.Error(t, err)
}

// sequencedRunner returns outputs in order, cycling on the last one.
type sequencedRunner struct {
	outputs []string
	call    int
}

func (s *sequencedRunner) Run(_ string, _ ...string) ([]byte, error) {
	idx := s.call
	if idx >= len(s.outputs) {
		idx = len(s.outputs) - 1
	}
	s.call++
	return []byte(s.outputs[idx]), nil
}

// Ensure stubRunner and sequencedRunner satisfy the Runner interface.
var _ query.Runner = (*stubRunner)(nil)
var _ query.Runner = (*sequencedRunner)(nil)
var _ = graph.Target{} // import used

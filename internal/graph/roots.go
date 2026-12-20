package graph

import "strings"

// rootKinds lists the Bazel rule kinds treated as dependency-graph roots.
// A root is a target that is "consumed" directly — binaries, tests, and scripts.
var rootKinds = map[string]bool{
	"go_binary":    true,
	"go_test":      true,
	"py_binary":    true,
	"py_test":      true,
	"java_binary":  true,
	"java_test":    true,
	"sh_binary":    true,
	"sh_test":      true,
	"cc_binary":    true,
	"cc_test":      true,
	"rust_binary":  true,
	"rust_test":    true,
	"nodejs_binary": true,
}

// IsRootKind reports whether a Bazel rule kind should be treated as a root.
func IsRootKind(kind string) bool {
	if rootKinds[kind] {
		return true
	}
	// Also match any kind ending in "_binary" or "_test" for language-agnostic coverage.
	return strings.HasSuffix(kind, "_binary") || strings.HasSuffix(kind, "_test")
}

// DetectRoots returns targets whose kind qualifies them as dependency-graph roots.
func DetectRoots(targets []Target) []Target {
	var roots []Target
	for _, t := range targets {
		if IsRootKind(t.Kind) {
			roots = append(roots, t)
		}
	}
	return roots
}

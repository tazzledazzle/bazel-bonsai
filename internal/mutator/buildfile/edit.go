package buildfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bazel-contrib/buildtools/v10/build"
)

var (
	ErrTargetNotFound = errors.New("target not found in BUILD file")
	ErrInvalidLabel   = errors.New("invalid Bazel label")
)

// RemoveTarget deletes the named rule from a BUILD file and rewrites it.
// Uses File.DelRules("", name) which handles all rule kinds.
func RemoveTarget(buildFilePath, targetName string) error {
	data, err := os.ReadFile(buildFilePath)
	if err != nil {
		return err
	}

	f, err := build.ParseBuild(buildFilePath, data)
	if err != nil {
		return fmt.Errorf("parse %s: %w", buildFilePath, err)
	}

	// DelRules returns the count of removed rules; "" matches any kind.
	removed := f.DelRules("", targetName)
	if removed == 0 {
		return fmt.Errorf("%w: %q in %s", ErrTargetNotFound, targetName, buildFilePath)
	}

	return os.WriteFile(buildFilePath, build.Format(f), 0644)
}

// RemoveTargets removes multiple named rules from a BUILD file in one pass.
// All existing targets are removed even if some names are not found; errors
// for missing names are collected and returned as a combined error.
func RemoveTargets(buildFilePath string, targetNames []string) error {
	data, err := os.ReadFile(buildFilePath)
	if err != nil {
		return err
	}

	f, err := build.ParseBuild(buildFilePath, data)
	if err != nil {
		return fmt.Errorf("parse %s: %w", buildFilePath, err)
	}

	var missing []string
	for _, name := range targetNames {
		if f.DelRules("", name) == 0 {
			missing = append(missing, name)
		}
	}

	if err := os.WriteFile(buildFilePath, build.Format(f), 0644); err != nil {
		return err
	}

	if len(missing) > 0 {
		return fmt.Errorf("%w: %v in %s", ErrTargetNotFound, missing, buildFilePath)
	}
	return nil
}

// PathForLabel converts a Bazel label to the BUILD file path within workspace.
//
//	//lib/util:util  →  <workspace>/lib/util/BUILD.bazel
//	//app:server     →  <workspace>/app/BUILD.bazel
//	//:root          →  <workspace>/BUILD.bazel
func PathForLabel(label, workspace string) (string, error) {
	if !strings.HasPrefix(label, "//") {
		return "", fmt.Errorf("%w: %q", ErrInvalidLabel, label)
	}

	withoutSlashes := strings.TrimPrefix(label, "//")
	pkgPart := withoutSlashes
	if idx := strings.Index(withoutSlashes, ":"); idx >= 0 {
		pkgPart = withoutSlashes[:idx]
	}

	return filepath.Join(workspace, filepath.FromSlash(pkgPart), "BUILD.bazel"), nil
}

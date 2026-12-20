package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tazzledazzle/bazel-bonsai/internal/analysis"
	"github.com/tazzledazzle/bazel-bonsai/internal/mutator/buildfile"
	"github.com/tazzledazzle/bazel-bonsai/internal/query"
	"github.com/tazzledazzle/bazel-bonsai/pkg/reporter"
)

// Populated by goreleaser via -ldflags "-X main.version=..."
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "bonsai",
		Short:   "Detect and remove unused Bazel targets",
		Version: fmt.Sprintf("%s (commit %s, built %s)", version, commit, date),
	}
	root.AddCommand(detectCmd(), removeCmd())
	return root
}

// ── detect ────────────────────────────────────────────────────────────────

type detectOpts struct {
	workspace       string
	roots           []string
	exclude         []string
	autoDetectRoots bool
	failIfFound     bool
	jsonOutput      bool
}

func detectCmd() *cobra.Command {
	var opts detectOpts

	cmd := &cobra.Command{
		Use:   "detect",
		Short: "Detect unused targets in a Bazel workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDetect(opts)
		},
	}

	cmd.Flags().StringVar(&opts.workspace, "workspace", ".", "Path to the Bazel workspace root")
	cmd.Flags().StringSliceVar(&opts.roots, "root", nil, "Root target labels (repeatable)")
	cmd.Flags().StringSliceVar(&opts.exclude, "exclude", nil, "Labels to exclude from results")
	cmd.Flags().BoolVar(&opts.autoDetectRoots, "auto-detect-roots", true, "Auto-detect roots from binaries/tests")
	cmd.Flags().BoolVar(&opts.failIfFound, "fail-if-found", false, "Exit non-zero if unused targets are found (for CI)")
	cmd.Flags().BoolVar(&opts.jsonOutput, "json", false, "Output results as JSON")

	return cmd
}

func runDetect(opts detectOpts) error {
	q := query.NewDefault()
	g, err := q.BuildGraph(opts.workspace)
	if err != nil {
		return fmt.Errorf("build graph: %w", err)
	}

	result, err := analysis.Detect(g, analysis.Options{
		Roots:           opts.roots,
		AutoDetectRoots: opts.autoDetectRoots,
		ExcludePatterns: opts.exclude,
	})
	if err != nil {
		return err
	}

	var r reporter.Reporter
	if opts.jsonOutput {
		r = reporter.NewJSON(os.Stdout)
	} else {
		r = reporter.NewTerminal(os.Stdout)
	}
	if err := r.Write(result); err != nil {
		return err
	}

	if opts.failIfFound && len(result.Unused) > 0 {
		return fmt.Errorf("found %d unused targets", len(result.Unused))
	}
	return nil
}

// ── remove ────────────────────────────────────────────────────────────────

type removeOpts struct {
	workspace       string
	roots           []string
	exclude         []string
	autoDetectRoots bool
	dryRun          bool
	force           bool
	maxRemove       int
}

func removeCmd() *cobra.Command {
	var opts removeOpts

	cmd := &cobra.Command{
		Use:   "remove",
		Short: "Remove unused targets from BUILD files",
		RunE: func(cmd *cobra.Command, args []string) error {
			q := query.NewDefault()
			g, err := q.BuildGraph(opts.workspace)
			if err != nil {
				return fmt.Errorf("build graph: %w", err)
			}
			result, err := analysis.Detect(g, analysis.Options{
				Roots:           opts.roots,
				AutoDetectRoots: opts.autoDetectRoots,
				ExcludePatterns: opts.exclude,
			})
			if err != nil {
				return err
			}
			return runRemove(opts, result)
		},
	}

	cmd.Flags().StringVar(&opts.workspace, "workspace", ".", "Path to the Bazel workspace root")
	cmd.Flags().StringSliceVar(&opts.roots, "root", nil, "Root target labels (repeatable)")
	cmd.Flags().StringSliceVar(&opts.exclude, "exclude", nil, "Labels to exclude from results")
	cmd.Flags().BoolVar(&opts.autoDetectRoots, "auto-detect-roots", true, "Auto-detect roots from binaries/tests")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", true, "Print what would be removed without changing files")
	cmd.Flags().BoolVar(&opts.force, "force", false, "Skip confirmation prompt")
	cmd.Flags().IntVar(&opts.maxRemove, "max-remove", 10, "Abort if unused count exceeds this (0 = unlimited)")

	return cmd
}

func runRemove(opts removeOpts, result *analysis.Result) error {
	unused := result.Unused
	if len(unused) == 0 {
		fmt.Println("nothing to remove: no unused targets found")
		return nil
	}

	// Guard: abort before touching files if the count looks unexpectedly large.
	if opts.maxRemove > 0 && len(unused) > opts.maxRemove {
		return fmt.Errorf(
			"refusing to remove %d targets (--max-remove=%d); review with 'bonsai detect' first, or raise --max-remove",
			len(unused), opts.maxRemove,
		)
	}

	// Group targets by BUILD file so each file is parsed and written at most once.
	byFile := make(map[string][]string) // buildFilePath → []targetName
	for _, t := range unused {
		path, err := buildfile.PathForLabel(t.Label, opts.workspace)
		if err != nil {
			return fmt.Errorf("resolve path for %s: %w", t.Label, err)
		}
		name := t.Label[strings.LastIndex(t.Label, ":")+1:]
		byFile[path] = append(byFile[path], name)
	}

	// Dry-run: print what would happen and exit cleanly.
	if opts.dryRun {
		fmt.Printf("dry-run: would remove %d target(s) across %d file(s):\n\n", len(unused), len(byFile))
		for _, t := range unused {
			fmt.Printf("  - %s  (%s)\n", t.Label, t.Kind)
		}
		fmt.Println("\nrerun with --dry-run=false --force to apply, or --dry-run=false for a confirmation prompt")
		return nil
	}

	// Interactive confirmation: show the plan and ask once before touching any file.
	if !opts.force {
		fmt.Printf("about to remove %d target(s) from %d BUILD file(s):\n\n", len(unused), len(byFile))
		for _, t := range unused {
			fmt.Printf("  - %s  (%s)\n", t.Label, t.Kind)
		}
		fmt.Print("\nproceed? [y/N] ")
		answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return fmt.Errorf("read confirmation: %w", err)
		}
		if strings.ToLower(strings.TrimSpace(answer)) != "y" {
			fmt.Println("aborted — no files changed")
			return nil
		}
	}

	// Apply removals file-by-file; collect errors so partial success is reported.
	var errs []string
	removed := 0
	for path, names := range byFile {
		if err := buildfile.RemoveTargets(path, names); err != nil {
			errs = append(errs, err.Error())
		} else {
			removed += len(names)
			fmt.Printf("  removed %d target(s) from %s\n", len(names), path)
		}
	}

	fmt.Printf("\n%d removed", removed)
	if len(errs) > 0 {
		fmt.Printf(", %d failed\n", len(errs))
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "  error: %s\n", e)
		}
		return fmt.Errorf("%d removal(s) failed", len(errs))
	}
	fmt.Println()
	return nil
}

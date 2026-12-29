package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/loustack17/content-i18n/internal/core"
)

func groupFlag(flags *flag.FlagSet) *string {
	return flags.String("group", "", "filter by group name (e.g. DevOps)")
}

func runNext(flags *flag.FlagSet, args []string) error {
	group := groupFlag(flags)
	cfg, err := parseAndLoad(flags, args)
	if err != nil {
		return err
	}

	entry, err := core.NextTranslation(cfg, *group)
	if err != nil {
		return err
	}

	if entry == nil {
		fmt.Println("queue empty")
		return nil
	}

	fmt.Printf("source: %s\n", entry.SourcePath)
	fmt.Printf("target: %s\n", entry.TargetPath)
	fmt.Printf("language: %s\n", entry.Language)
	fmt.Printf("status: %s\n", entry.Status)
	fmt.Printf("source_hash: %s\n", entry.SourceHash)
	return nil
}

func runBatchStatus(flags *flag.FlagSet, args []string) error {
	group := groupFlag(flags)
	cfg, err := parseAndLoad(flags, args)
	if err != nil {
		return err
	}

	status, err := core.TranslationQueue(cfg, *group)
	if err != nil {
		return err
	}

	fmt.Printf("total: %d\n", status.Total)
	fmt.Printf("completed: %d\n", status.Completed)
	fmt.Printf("stale: %d\n", status.Stale)
	fmt.Printf("missing: %d\n", status.Missing)
	if status.Next != nil {
		fmt.Printf("next: %s [%s]\n", status.Next.SourcePath, status.Next.Language)
	} else {
		fmt.Println("next: none")
	}
	return nil
}

func runTranslateBatch(flags *flag.FlagSet, args []string) error {
	group := groupFlag(flags)
	provider := flags.String("provider", "", "ai-harness, deepl, google, or auto (default: translation.default_provider)")
	limit := flags.Int("limit", 0, "max files to process (0 = all)")
	stopOnFail := flags.Bool("stop-on-fail", false, "stop processing on first failure")
	overwrite := flags.Bool("overwrite", false, "let a machine provider replace existing targets")
	dryRun := flags.Bool("dry-run", false, "show plan without executing")
	cfg, err := parseAndLoad(flags, args)
	if err != nil {
		return err
	}

	report, err := core.TranslateBatch(cfg, core.BatchOptions{
		Group:      *group,
		Provider:   *provider,
		Limit:      *limit,
		StopOnFail: *stopOnFail,
		Overwrite:  *overwrite,
		DryRun:     *dryRun,
	})
	if err != nil {
		return err
	}

	for _, w := range report.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}

	fmt.Printf("total in queue: %d\n", report.Total)
	fmt.Printf("completed: %d\n", len(report.Completed))
	fmt.Printf("failed: %d\n", len(report.Failed))
	fmt.Printf("remaining: %d\n", len(report.Remaining))

	for _, r := range report.Planned {
		fmt.Printf("  [planned] %s [%s] -> %s\n", filepath.Base(r.SourcePath), r.Language, r.TargetPath)
	}
	for _, r := range report.Completed {
		fmt.Printf("  [ok] %s [%s] %s\n", filepath.Base(r.SourcePath), r.Language, r.Provider)
	}
	for _, r := range report.Failed {
		fmt.Printf("  [fail] %s [%s]: %s\n", filepath.Base(r.SourcePath), r.Language, r.Error)
	}
	for _, r := range report.Remaining {
		fmt.Printf("  [pending] %s [%s]: %s\n", filepath.Base(r.SourcePath), r.Language, r.Error)
	}

	if len(report.Failed) > 0 {
		return errFailed
	}
	return nil
}

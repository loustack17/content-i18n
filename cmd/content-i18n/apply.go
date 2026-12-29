package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/loustack17/content-i18n/internal/core"
)

func runApplyWork(flags *flag.FlagSet, args []string) error {
	slug := flags.String("slug", "", "content slug to translate")
	dryRun := flags.Bool("dry-run", false, "show plan without executing")
	force := flags.Bool("force", false, "override validation errors")
	configPath := parseFlags(flags, args)

	if *slug == "" {
		return usageError("usage: content-i18n apply-work --slug <slug> [--dry-run] [--force]")
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	result, err := core.ApplyWork(cfg, *slug, *dryRun, *force)
	// The warning is shown even when a later step failed.
	if result != nil && len(result.Overridden) > 0 {
		fmt.Printf("warning: validation issues, overriding with --force: %v\n", result.Overridden)
	}
	if err != nil {
		return err
	}

	if !*dryRun {
		fmt.Printf("wrote: %s\n", result.TargetPath)
		return nil
	}
	fmt.Printf("would write: %s\n", result.TargetPath)
	if len(result.Existing) > 0 {
		fmt.Printf("--- existing\n+++ new\n")
		diffLines(os.Stdout, result.Existing, result.New)
	} else {
		fmt.Printf("(new file, %d bytes)\n", len(result.New))
	}
	return nil
}

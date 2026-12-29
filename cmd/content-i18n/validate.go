package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/loustack17/content-i18n/internal/core"
)

func runValidateContent(flags *flag.FlagSet, args []string) error {
	file := flags.String("file", "", "target file to validate")
	source := flags.String("source", "", "source file for comparison")
	glossary := flags.String("glossary", "", "glossary file path")
	configPath := parseFlags(flags, args)

	if *file == "" {
		return usageError("usage: content-i18n validate-content --file <target.md> [--source <source.md>] [--glossary <path>]")
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	result, err := core.ValidateContent(*file, &core.ValidateOptions{
		SourcePath:   *source,
		GlossaryPath: *glossary,
		Config:       cfg,
	})
	if err != nil {
		return err
	}

	fmt.Printf("validate-content: %s\n", *file)
	if result.Passed {
		fmt.Println("PASS")
		return nil
	}
	fmt.Println("FAIL")
	for _, v := range result.Violations {
		fmt.Printf("  [%s] %s: %s (fix: %s)\n", v.Field, v.Section, v.Message, v.SuggestedFix)
	}
	return errFailed
}

func runValidateSite(flags *flag.FlagSet, args []string) error {
	cfg, err := parseAndLoad(flags, args)
	if err != nil {
		return err
	}

	if cfg.Adapter.Name != core.AdapterHugo {
		return usageError(fmt.Sprintf("error: validate-site only supports hugo adapter (got: %s)", cfg.Adapter.Name))
	}

	for _, w := range core.ValidateSiteConfig(cfg) {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}

	result, err := core.ValidateSite(cfg, cfg.ConfigDir)
	if err != nil {
		return err
	}

	fmt.Printf("validate-site: hugo output: %s\n", result.HugoOutput)
	if result.Passed {
		fmt.Println("PASS")
		return nil
	}
	fmt.Println("FAIL")
	for _, v := range result.Violations {
		fmt.Printf("  %s\n", v)
	}
	return errFailed
}

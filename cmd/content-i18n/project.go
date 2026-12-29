package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/loustack17/content-i18n/internal/core"
)

func runStatus(flags *flag.FlagSet, args []string) error {
	cfg, err := parseAndLoad(flags, args)
	if err != nil {
		return err
	}

	report, err := core.Status(cfg)
	if err != nil {
		return err
	}

	fmt.Printf("project_type: %s\n", report.ProjectType)
	fmt.Printf("source_language: %s\n", report.SourceLanguage)
	fmt.Printf("source_path: %s\n", report.SourcePath)
	fmt.Printf("target_languages: %s\n", strings.Join(report.TargetLanguages, ", "))
	for lang, path := range report.TargetPaths {
		fmt.Printf("target_path[%s]: %s\n", lang, path)
	}
	fmt.Printf("source_file_count: %d\n", report.SourceFileCount)
	fmt.Printf("target_file_count: %d\n", report.TargetFileCount)
	fmt.Printf("missing_translation_count: %d\n", report.MissingCount)
	return nil
}

func runList(flags *flag.FlagSet, args []string) error {
	cfg, err := parseAndLoad(flags, args)
	if err != nil {
		return err
	}

	files, err := core.List(cfg)
	if err != nil {
		return err
	}

	fmt.Printf("%-60s %-10s %-60s %s\n", "source_path", "language", "target_path", "status")
	for _, f := range files {
		fmt.Printf("%-60s %-10s %-60s %s\n", f.SourcePath, f.Language, f.TargetPath, f.Status)
	}
	return nil
}

func runPlan(flags *flag.FlagSet, args []string) error {
	file := flags.String("file", "", "source file to plan")
	to := flags.String("to", "", "target language")
	cfg, err := parseAndLoad(flags, args)
	if err != nil {
		return err
	}

	if (*file != "") != (*to != "") {
		return usageError("error: --file and --to must be used together")
	}

	source := *file
	if source != "" {
		if source, err = filepath.Abs(source); err != nil {
			return err
		}
	}
	plans, err := core.Plan(cfg, source, *to)
	if err != nil {
		return err
	}

	for _, p := range plans {
		fmt.Printf("%s -> %s [%s] %s\n", p.SourcePath, p.Language, p.Status, p.TargetPath)
	}
	return nil
}

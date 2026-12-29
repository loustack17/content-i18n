package main

import (
	"flag"
	"fmt"
	"path/filepath"

	"github.com/loustack17/content-i18n/internal/core"
)

func runPrepare(flags *flag.FlagSet, args []string) error {
	file := flags.String("file", "", "source file to prepare for translation")
	to := flags.String("to", "", "target language")
	configPath := parseFlags(flags, args)

	if *file == "" || *to == "" {
		return usageError("usage: content-i18n prepare --file <source.md> --to <lang>")
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	absFile, err := filepath.Abs(*file)
	if err != nil {
		return err
	}

	result, err := core.TranslatePrepare(cfg, absFile, *to)
	if err != nil {
		return err
	}

	fmt.Printf("slug: %s\n", result.Slug)
	fmt.Printf("target_path: %s\n", result.TargetPath)
	fmt.Printf("\n--- source ---\n%s\n", result.Source)
	printSection("prompt", result.Prompt)
	fmt.Printf("\n--- review prompt ---\n%s\n", result.Review)
	fmt.Printf("\n--- polish prompt ---\n%s\n", result.Polish)
	printSection("glossary", result.Glossary)
	printSection("style", result.Style)
	printSection("context", result.Context)
	return nil
}

// printSection prints an optional section, or nothing when it is empty.
func printSection(title, body string) {
	if body != "" {
		fmt.Printf("\n--- %s ---\n%s\n", title, body)
	}
}

// reviewPair parses --file and --source, which are both required, and reviews them.
func reviewPair(flags *flag.FlagSet, args []string, fileHelp string) (*core.ReviewResult, error) {
	file := flags.String("file", "", fileHelp)
	source := flags.String("source", "", "source file for comparison")
	configPath := parseFlags(flags, args)

	if *file == "" || *source == "" {
		return nil, pairUsage(flags.Name())
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		return nil, err
	}

	return core.TranslateReview(cfg, *source, *file)
}

func pairUsage(command string) usageError {
	return usageError("usage: content-i18n " + command + " --file <target.md> --source <source.md>")
}

func runReview(flags *flag.FlagSet, args []string) error {
	result, err := reviewPair(flags, args, "target file to review")
	if err != nil {
		return err
	}

	fmt.Printf("source_words: %d\n", result.SourceWords)
	fmt.Printf("target_words: %d\n", result.TargetWords)
	fmt.Printf("word_ratio: %s\n", result.WordRatio)
	fmt.Printf("passed: %v\n", result.Passed)

	if len(result.Issues) > 0 {
		fmt.Println("\nissues:")
		for _, issue := range result.Issues {
			fmt.Printf("  [%s] [%s] %s: %s (fix: %s)\n", issue.Severity, issue.Field, issue.Section, issue.Message, issue.SuggestedFix)
		}
	}

	if !result.Passed {
		return errFailed
	}
	return nil
}

func runRepairPlan(flags *flag.FlagSet, args []string) error {
	result, err := reviewPair(flags, args, "target file with repaired content")
	if err != nil {
		return err
	}

	if result.Passed {
		fmt.Println("REPAIR OK")
		fmt.Printf("source_words: %d, target_words: %d, ratio: %s\n", result.SourceWords, result.TargetWords, result.WordRatio)
		return nil
	}

	fmt.Println("REPAIR FAILED")
	for _, issue := range result.Issues {
		fmt.Printf("  [%s] [%s] %s: %s\n", issue.Severity, issue.Field, issue.Section, issue.Message)
	}
	return errFailed
}

func runSyncStatus(flags *flag.FlagSet, args []string) error {
	file := flags.String("file", "", "target file that was translated")
	source := flags.String("source", "", "source file for comparison")
	configPath := parseFlags(flags, args)

	if *file == "" || *source == "" {
		return pairUsage(flags.Name())
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	result, err := core.SyncStatus(cfg, *file, *source)
	if err != nil {
		return err
	}

	fmt.Printf("source: %s\n", result.SourcePath)
	fmt.Printf("target: %s\n", result.TargetPath)
	fmt.Printf("language: %s\n", result.Language)
	fmt.Printf("source_hash: %s\n", result.SourceHash)
	fmt.Println("status: synced")
	return nil
}

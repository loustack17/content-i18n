package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/loustack17/content-i18n/internal/core"
	"github.com/loustack17/content-i18n/internal/mcp"
	"github.com/loustack17/content-i18n/internal/version"
)

func runInit(flags *flag.FlagSet, args []string) error {
	typ := flags.String("type", "generic-markdown", "project type: hugo or generic-markdown")
	output := flags.String("output", "content-i18n.yaml", "output config file path")
	force := flags.Bool("force", false, "overwrite existing files")
	flags.Parse(args)

	result, err := core.Init(core.InitOptions{
		Type:   *typ,
		Output: *output,
		Force:  *force,
	})
	if err != nil {
		return err
	}

	for _, f := range result.Created {
		fmt.Printf("created: %s\n", f)
	}
	for _, f := range result.Skipped {
		fmt.Printf("skipped (exists): %s\n", f)
	}
	return nil
}

// runVersion ignores its arguments.
func runVersion(*flag.FlagSet, []string) error {
	fmt.Println(version.Print())
	return nil
}

func runMCP(flags *flag.FlagSet, args []string) error {
	configPath := parseFlags(flags, args)
	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	if err := mcp.NewServer(cfg, configPath).ServeStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "mcp server error: %v\n", err)
		return errFailed
	}
	return nil
}

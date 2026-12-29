package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
)

type command struct {
	name string
	// run gets an empty flag set named after the command.
	run func(flags *flag.FlagSet, args []string) error
}

// commands is listed in usage order.
var commands = []command{
	{"status", runStatus},
	{"list", runList},
	{"plan", runPlan},
	{"apply-work", runApplyWork},
	{"validate-content", runValidateContent},
	{"validate-site", runValidateSite},
	{"prepare", runPrepare},
	{"review", runReview},
	{"repair-plan", runRepairPlan},
	{"next", runNext},
	{"batch-status", runBatchStatus},
	{"sync-status", runSyncStatus},
	{"translate-batch", runTranslateBatch},
	{"init", runInit},
	{"version", runVersion},
	{"mcp", runMCP},
}

// usageError is printed as is and exits with code 2.
type usageError string

func (e usageError) Error() string { return string(e) }

// errFailed exits with code 1. The command has already printed why.
var errFailed = errors.New("failed")

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	name, rest := parseCommand(args)
	if name == "help" {
		printUsage()
		return 0
	}

	i := findCommand(name)
	if i < 0 {
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", name)
		printUsage()
		return 2
	}

	err := commands[i].run(flag.NewFlagSet(name, flag.ExitOnError), rest)
	var usage usageError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &usage):
		fmt.Fprintln(os.Stderr, usage)
		return 2
	case errors.Is(err, errFailed):
		return 1
	default:
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
}

func findCommand(name string) int {
	return slices.IndexFunc(commands, func(c command) bool { return c.name == name })
}

// parseCommand picks the first known command name, so flags may come before it.
func parseCommand(args []string) (string, []string) {
	if len(args) == 0 {
		return "help", nil
	}

	for i, arg := range args {
		if arg == "help" || findCommand(arg) >= 0 {
			return arg, slices.Concat(args[:i], args[i+1:])
		}
	}

	return args[0], args[1:]
}

func printUsage() {
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = c.name
	}
	fmt.Printf("usage: content-i18n [--config path] <%s>\n", strings.Join(names, "|"))
}

// parseFlags adds --config, parses args, and returns the config path.
func parseFlags(flags *flag.FlagSet, args []string) string {
	configPath := flags.String("config", "content-i18n.yaml", "path to content-i18n config")
	flags.Parse(args)
	return *configPath
}

func loadConfig(configPath string) (*config.Config, error) {
	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return nil, err
	}
	return config.Load(absPath)
}

// parseAndLoad is for commands with nothing to check before loading the config.
func parseAndLoad(flags *flag.FlagSet, args []string) (*config.Config, error) {
	return loadConfig(parseFlags(flags, args))
}

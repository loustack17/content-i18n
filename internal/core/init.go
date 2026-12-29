package core

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed templates
var templates embed.FS

var configTemplates = map[string]string{
	"hugo":             "templates/hugo.yaml",
	"generic-markdown": "templates/generic-markdown.yaml",
}

type InitOptions struct {
	Type   string
	Output string
	Force  bool
}

type InitResult struct {
	Created []string
	Skipped []string
}

func Init(opts InitOptions) (*InitResult, error) {
	configTemplate, ok := configTemplates[opts.Type]
	if !ok {
		return nil, fmt.Errorf("unknown type %q (use hugo or generic-markdown)", opts.Type)
	}
	out := opts.Output
	if out == "" {
		out = "content-i18n.yaml"
	}
	dir := filepath.Join(filepath.Dir(out), ".content-i18n")

	var result InitResult
	for _, file := range []struct{ path, template string }{
		{out, configTemplate},
		{filepath.Join(dir, "glossary.yaml"), "templates/glossary.yaml"},
		{filepath.Join(dir, "style", "technical-english.yaml"), "templates/technical-english.yaml"},
	} {
		data, err := templates.ReadFile(file.template)
		if err != nil {
			return &result, err
		}
		if err := writeIfAbsent(file.path, data, opts.Force, &result); err != nil {
			return &result, err
		}
	}
	return &result, nil
}

func writeIfAbsent(path string, data []byte, force bool, result *InitResult) error {
	if !force {
		if _, err := os.Stat(path); err == nil {
			result.Skipped = append(result.Skipped, path)
			return nil
		}
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir %s: %w", dir, err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	result.Created = append(result.Created, path)
	return nil
}

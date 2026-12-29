package core

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/frontmatter"
	"github.com/loustack17/content-i18n/internal/providers/deepl"
	"github.com/loustack17/content-i18n/internal/providers/google"
	"github.com/loustack17/content-i18n/internal/translator"
	"github.com/loustack17/content-i18n/internal/validator"
)

const providerAI = "ai-harness"

// NamedProvider is a machine translation provider and its configured name.
type NamedProvider struct {
	Name string
	translator.Provider
}

// providerNames returns the machine providers to try, in order. None means the
// AI agent writes the target.
func providerNames(cfg *config.Config, requested string) []string {
	switch requested {
	case "":
		if cfg.Translation.DefaultProvider == providerAI {
			return nil
		}
	case "auto":
	case providerAI:
		return nil
	default:
		return []string{requested}
	}

	var names []string
	seen := map[string]bool{providerAI: true}
	for _, name := range append([]string{cfg.Translation.DefaultProvider}, cfg.Translation.FallbackProviders...) {
		if !seen[name] && name != "" {
			seen[name] = true
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return []string{"deepl", "google"}
	}
	return names
}

// openProviders creates the named providers. One that is not configured is
// reported as a warning as long as another one is available.
func openProviders(names []string) ([]NamedProvider, []string, error) {
	var providers []NamedProvider
	var warnings []string
	for _, name := range names {
		provider, err := openProvider(name)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s unavailable: %v", name, err))
			continue
		}
		providers = append(providers, NamedProvider{Name: name, Provider: provider})
	}
	if len(providers) == 0 {
		return nil, nil, errors.New(strings.Join(warnings, "; "))
	}
	return providers, warnings, nil
}

func openProvider(name string) (translator.Provider, error) {
	switch name {
	case "deepl":
		return deepl.New()
	case "google":
		return google.New()
	default:
		return nil, fmt.Errorf("unknown provider")
	}
}

func closeProviders(providers []NamedProvider) {
	for _, p := range providers {
		if closer, ok := p.Provider.(io.Closer); ok {
			closer.Close()
		}
	}
}

// translateByMachine writes the target from the first provider whose output
// passes validation, and returns that provider's name. Until then the target is
// left alone; the last rejected draft is kept in the work directory.
func translateByMachine(cfg *config.Config, entry QueueEntry, providers []NamedProvider) (string, error) {
	source, err := os.ReadFile(entry.SourcePath)
	if err != nil {
		return "", fmt.Errorf("read source: %w", err)
	}

	draftPath := filepath.Join("work", SlugFromPath(entry.SourcePath, cfg.Paths.Source), "machine-draft."+entry.Language+".md")
	var failures []string
	for _, p := range providers {
		draft, err := machineDraft(cfg, p, string(source), entry.Language)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", p.Name, err))
			continue
		}
		if err := writeFile(draftPath, draft); err != nil {
			return "", err
		}
		if err := checkDraft(cfg, entry, draftPath); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v (draft kept in %s)", p.Name, err, draftPath))
			continue
		}
		if err := writeFile(entry.TargetPath, draft); err != nil {
			return "", err
		}
		os.Remove(draftPath)
		return p.Name, nil
	}
	return "", errors.New(strings.Join(failures, "; "))
}

func machineDraft(cfg *config.Config, p NamedProvider, source string, targetLang string) (string, error) {
	doc, err := frontmatter.Split(source)
	if err != nil {
		return "", fmt.Errorf("parse source frontmatter: %w", err)
	}

	sourceLang := cfg.Project.SourceLanguage
	fields, err := translateFields(p, doc, sourceLang, targetLang)
	if err != nil {
		return "", err
	}
	if tags, changed := traditionalTags(doc.RawMeta["tags"]); changed && validator.IsChinese(targetLang) {
		fields = append(fields, frontmatter.Field{Key: "tags", Value: tags})
	}
	if doc.Metadata.SourceLang == "" {
		fields = append(fields, frontmatter.Field{Key: "source_lang", Value: sourceLang})
	}
	fields = append(fields,
		frontmatter.Field{Key: "target_lang", Value: targetLang},
		frontmatter.Field{Key: "translation_provider", Value: p.Name},
		frontmatter.Field{Key: "translation_quality", Value: "machine_draft"},
		frontmatter.Field{Key: "reviewed", Value: false},
		frontmatter.Field{Key: "draft", Value: true},
	)
	header, err := frontmatter.Update(doc.Frontmatter, fields)
	if err != nil {
		return "", err
	}

	body, err := translator.Markdown(p, doc.Body, sourceLang, targetLang)
	if err != nil {
		return "", err
	}
	return "---\n" + header + "\n---\n" + body, nil
}

func translateFields(p NamedProvider, doc frontmatter.Document, sourceLang, targetLang string) ([]frontmatter.Field, error) {
	var fields []frontmatter.Field
	for _, key := range frontmatter.TranslatedKeys {
		var texts []string
		value := doc.RawMeta[key]
		switch v := value.(type) {
		case string:
			texts = []string{v}
		case []any:
			for _, item := range v {
				texts = append(texts, fmt.Sprint(item))
			}
		default:
			continue
		}

		translated, err := translator.Texts(p, texts, sourceLang, targetLang)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		field := frontmatter.Field{Key: key, Value: translated}
		if _, ok := value.(string); ok {
			field.Value = translated[0]
		}
		fields = append(fields, field)
	}
	return fields, nil
}

// traditionalTags converts Simplified Chinese tags and reports whether any
// changed. Tags are otherwise copied from the source.
func traditionalTags(value any) (any, bool) {
	switch v := value.(type) {
	case string:
		converted := validator.ToTraditional(v)
		return converted, converted != v
	case []any:
		changed := false
		out := make([]any, len(v))
		for i, item := range v {
			var itemChanged bool
			out[i], itemChanged = traditionalTags(item)
			changed = changed || itemChanged
		}
		return out, changed
	}
	return value, false
}

func checkDraft(cfg *config.Config, entry QueueEntry, draftPath string) error {
	result, err := ValidateContent(draftPath, &ValidateOptions{
		SourcePath: entry.SourcePath,
		TargetLang: entry.Language,
		Config:     cfg,
	})
	if err != nil {
		return err
	}
	if !result.Passed {
		return fmt.Errorf("validation failed: %s", violationSummary(result.Violations))
	}
	return checkLeftoverCJK(draftPath, entry.Language)
}

func violationSummary(violations []validator.Violation) string {
	var messages []string
	for _, v := range validator.Blocking(violations) {
		messages = append(messages, v.Message)
	}
	return strings.Join(messages, "; ")
}

func writeFile(path string, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(text), 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	return nil
}

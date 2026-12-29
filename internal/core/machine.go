package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/frontmatter"
	"github.com/loustack17/content-i18n/internal/providers"
	"github.com/loustack17/content-i18n/internal/taiwan"
	"github.com/loustack17/content-i18n/internal/translator"
	"github.com/loustack17/content-i18n/internal/validator"
)

const providerAI = "ai-harness"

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
		return providers.Names()
	}
	return names
}

// translateByMachine writes the target from the first provider whose output
// passes validation, and returns that provider's name. Until then the target is
// left alone; the last rejected draft is kept in the work directory.
func translateByMachine(cfg *config.Config, entry FileInfo, machines []providers.Named) (string, error) {
	source, err := os.ReadFile(entry.SourcePath)
	if err != nil {
		return "", fmt.Errorf("read source: %w", err)
	}

	draftPath := filepath.Join(workDir(workSlug(cfg, entry.SourcePath, entry.Language)), "machine-draft.md")
	var failures []string
	for _, p := range machines {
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

func machineDraft(cfg *config.Config, p providers.Named, source string, targetLang string) (string, error) {
	doc, err := frontmatter.Split(source)
	if err != nil {
		return "", fmt.Errorf("parse source frontmatter: %w", err)
	}

	sourceLang := cfg.Project.SourceLanguage
	fields, err := translateFields(p, doc, sourceLang, targetLang)
	if err != nil {
		return "", err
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
	draft := "---\n" + header + "\n---\n" + body
	if validator.IsChinese(targetLang) {
		draft = taiwan.Convert(draft)
	}
	return draft, nil
}

func translateFields(p providers.Named, doc frontmatter.Document, sourceLang, targetLang string) ([]frontmatter.Field, error) {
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

func checkDraft(cfg *config.Config, entry FileInfo, draftPath string) error {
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

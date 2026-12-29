package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/content"
	"github.com/loustack17/content-i18n/internal/validator"
)

type ApplyResult struct {
	// TargetPath is the file that was, or on a dry run would be, written.
	TargetPath string
	// Overridden holds the blocking violations ignored because of force.
	Overridden []validator.Violation
	// Existing is the current content of TargetPath, set only on a dry run.
	Existing []byte
	New      []byte
}

// ApplyWork validates work/<slug>/target.md and writes it to its target path. The
// result is also returned with an error that follows a forced override.
func ApplyWork(cfg *config.Config, slug string, dryRun bool, force bool) (*ApplyResult, error) {
	dir := filepath.Join("work", slug)
	metaData, err := os.ReadFile(filepath.Join(dir, "meta.json"))
	if err != nil {
		return nil, fmt.Errorf("read meta: %w", err)
	}
	var meta WorkMeta
	if err := json.Unmarshal(metaData, &meta); err != nil {
		return nil, fmt.Errorf("parse meta: %w", err)
	}

	draftPath := filepath.Join(dir, "target.md")
	draft, err := os.ReadFile(draftPath)
	if err != nil {
		return nil, fmt.Errorf("read target: %w", err)
	}
	if strings.TrimSpace(string(draft)) == "" {
		return nil, fmt.Errorf("target.md is empty, nothing to apply")
	}

	validation, err := ValidateContent(draftPath, &ValidateOptions{
		SourcePath: meta.SourcePath,
		TargetLang: meta.TargetLanguage,
		Config:     cfg,
	})
	if err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}
	violations := validator.Blocking(validation.Violations)
	if len(violations) > 0 && !force {
		return nil, fmt.Errorf("validation failed: %v", violations)
	}

	result := &ApplyResult{Overridden: violations, New: draft}
	targetPath, err := content.TargetPath(cfg, meta.SourcePath, meta.TargetLanguage)
	if err != nil {
		return result, fmt.Errorf("compute target path: %w", err)
	}
	result.TargetPath = targetPath
	if dryRun {
		result.Existing, _ = os.ReadFile(targetPath)
		return result, nil
	}

	if err := writeFile(targetPath, string(draft)); err != nil {
		return result, fmt.Errorf("write target: %w", err)
	}
	hash, err := content.FileHash(meta.SourcePath)
	if err != nil {
		return result, fmt.Errorf("compute source hash: %w", err)
	}
	if err := content.WriteStatusEntry(cfg, meta.SourcePath, meta.TargetLanguage, hash); err != nil {
		return result, fmt.Errorf("update status: %w", err)
	}
	return result, nil
}

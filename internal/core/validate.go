package core

import (
	"fmt"
	"path/filepath"

	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/validator"
)

type ValidateOptions struct {
	SourcePath   string
	GlossaryPath string
	TargetLang   string
	Config       *config.Config
}

type ValidateResult struct {
	Passed     bool
	Violations []validator.Violation
}

func ValidateContent(targetFile string, opts *ValidateOptions) (*ValidateResult, error) {
	abs, err := filepath.Abs(targetFile)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	if opts == nil {
		opts = &ValidateOptions{}
	}

	vOpts := &validator.ValidateOptions{
		TargetLang:   opts.TargetLang,
		GlossaryPath: opts.GlossaryPath,
	}
	if cfg := opts.Config; cfg != nil {
		if vOpts.TargetLang == "" {
			vOpts.TargetLang, _ = resolveLanguage(cfg, abs)
		}
		if vOpts.GlossaryPath == "" && cfg.Style.Glossary != "" {
			vOpts.GlossaryPath = cfg.Resolve(cfg.Style.Glossary)
		}
		vOpts.BannedWords = cfg.Style.BannedWords
		vOpts.ToneChecks = validator.ToneCheckOptions(cfg.Style.Tone)
	}

	violations, err := validator.Validate(abs, opts.SourcePath, vOpts)
	if err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	return &ValidateResult{
		Passed:     len(validator.Blocking(violations)) == 0,
		Violations: violations,
	}, nil
}

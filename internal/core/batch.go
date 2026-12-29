package core

import (
	"fmt"
	"os"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/frontmatter"
	"github.com/loustack17/content-i18n/internal/providers"
	"github.com/loustack17/content-i18n/internal/structure"
	"github.com/loustack17/content-i18n/internal/validator"
)

type BatchFileResult struct {
	SourcePath string `json:"source_path"`
	TargetPath string `json:"target_path"`
	Language   string `json:"language"`
	Status     string `json:"status"`
	Provider   string `json:"provider,omitempty"`
	Error      string `json:"error,omitempty"`
}

type BatchReport struct {
	Completed []BatchFileResult `json:"completed"`
	Failed    []BatchFileResult `json:"failed"`
	Remaining []BatchFileResult `json:"remaining"`
	Planned   []BatchFileResult `json:"planned"`
	Warnings  []string          `json:"warnings"`
	Total     int               `json:"total"`
}

type BatchOptions struct {
	Group string
	// Provider is ai-harness, deepl, google, or auto. Empty uses the config.
	Provider   string
	Limit      int
	StopOnFail bool
	DryRun     bool
	// Overwrite lets a machine provider replace an existing target.
	Overwrite bool
	// Providers replaces the providers created from the environment.
	Providers []providers.Named
}

func TranslateBatch(cfg *config.Config, opts BatchOptions) (*BatchReport, error) {
	queueStatus, err := TranslationQueue(cfg, opts.Group)
	if err != nil {
		return nil, err
	}

	entries := queueStatus.Queue
	if opts.Limit > 0 && len(entries) > opts.Limit {
		entries = entries[:opts.Limit]
	}

	report := &BatchReport{Total: queueStatus.Total}
	if len(entries) == 0 {
		return report, nil
	}

	if opts.DryRun {
		report.Planned = pendingResults(entries, "planned")
		return report, nil
	}

	machines := opts.Providers
	if names := providerNames(cfg, opts.Provider); machines == nil && len(names) > 0 {
		machines, report.Warnings, err = providers.Open(names)
		if err != nil {
			return nil, err
		}
		defer providers.Close(machines)
	}

	for i, entry := range entries {
		result := processFile(cfg, entry, machines, opts.Overwrite)
		switch result.Status {
		case "completed":
			report.Completed = append(report.Completed, result)
		case "failed":
			report.Failed = append(report.Failed, result)
			if opts.StopOnFail {
				report.Remaining = append(report.Remaining, pendingResults(entries[i+1:], "remaining")...)
				return report, nil
			}
		case "pending":
			report.Remaining = append(report.Remaining, result)
		}
	}

	return report, nil
}

func processFile(cfg *config.Config, entry FileInfo, machines []providers.Named, overwrite bool) BatchFileResult {
	result := BatchFileResult{
		SourcePath: entry.SourcePath,
		TargetPath: entry.TargetPath,
		Language:   entry.Language,
	}
	finish := func(status string, err error) BatchFileResult {
		result.Status = status
		if err != nil {
			result.Error = err.Error()
		}
		return result
	}

	existing, err := os.ReadFile(entry.TargetPath)
	if err != nil && !os.IsNotExist(err) {
		return finish("failed", fmt.Errorf("read target: %w", err))
	}
	hasTarget := len(strings.TrimSpace(string(existing))) > 0

	if len(machines) > 0 {
		if hasTarget && !overwrite {
			return finish("pending", fmt.Errorf("target already exists, use overwrite to replace it"))
		}
		if result.Provider, err = translateByMachine(cfg, entry, machines); err != nil {
			return finish("failed", err)
		}
	} else {
		if _, err := GenerateWorkPacket(cfg, entry.SourcePath, entry.Language); err != nil {
			return finish("failed", fmt.Errorf("prepare: %w", err))
		}
		if !hasTarget {
			return finish("pending", fmt.Errorf("target not filled by AI agent"))
		}
		if err := checkLeftoverCJK(entry.TargetPath, entry.Language); err != nil {
			return finish("failed", err)
		}
	}

	if _, err := SyncStatus(cfg, entry.TargetPath, entry.SourcePath); err != nil {
		return finish("failed", fmt.Errorf("sync-status: %w", err))
	}
	return finish("completed", nil)
}

// checkLeftoverCJK rejects any CJK prose in a target whose language does not
// use it, including in the translated frontmatter fields.
func checkLeftoverCJK(targetPath string, targetLang string) error {
	if validator.UsesCJK(targetLang) {
		return nil
	}
	data, err := os.ReadFile(targetPath)
	if err != nil {
		return fmt.Errorf("read target for CJK check: %w", err)
	}
	doc, err := frontmatter.Split(string(data))
	if err != nil {
		return fmt.Errorf("parse target frontmatter for CJK check: %w", err)
	}

	prose := doc.Body
	for _, key := range frontmatter.TranslatedKeys {
		if value, ok := doc.RawMeta[key]; ok {
			prose += "\n" + fmt.Sprint(value)
		}
	}
	if cjk, _ := structure.CountWords(structure.Prose(prose)); cjk > 0 {
		return fmt.Errorf("%d CJK characters remain in target", cjk)
	}
	return nil
}

func pendingResults(entries []FileInfo, status string) []BatchFileResult {
	results := make([]BatchFileResult, 0, len(entries))
	for _, entry := range entries {
		results = append(results, BatchFileResult{
			SourcePath: entry.SourcePath,
			TargetPath: entry.TargetPath,
			Language:   entry.Language,
			Status:     status,
		})
	}
	return results
}

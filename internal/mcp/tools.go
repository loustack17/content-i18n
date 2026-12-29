package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/loustack17/content-i18n/internal/core"
)

type toolSpec struct {
	def     mcp.Tool
	handler func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

func (s *Server) registerTools() {
	for _, spec := range allToolSpecs(s) {
		s.mcp.AddTool(spec.def, spec.handler)
	}
}

func allToolSpecs(s *Server) []toolSpec {
	return []toolSpec{
		{
			def: mcp.NewTool("content_i18n_status",
				mcp.WithDescription("Return project status: source/target counts, missing translations"),
			),
			handler: s.handleStatus,
		},
		{
			def: mcp.NewTool("content_i18n_prepare_translation",
				mcp.WithDescription("Prepare everything needed to translate a source file. Returns source content, prompt, glossary, style rules, structure fingerprint, and target path. Follow prompt and write the file to target_path, then apply review_prompt to check meaning against the source, then polish_prompt, then recheck meaning before content_i18n_review_translation."),
				mcp.WithString("source",
					mcp.Required(),
					mcp.Description("Absolute path to source file"),
				),
				mcp.WithString("language",
					mcp.Required(),
					mcp.Description("Target language code"),
				),
			),
			handler: s.handlePrepareTranslation,
		},
		{
			def: mcp.NewTool("content_i18n_review_translation",
				mcp.WithDescription("Review a translation against its source. Returns passed, ready_to_sync, word ratio, and severity-tagged issues. Only structure, leftover source text, and Simplified Chinese are checked, not meaning: apply review_prompt from prepare first. Errors block sync; warnings are suggestions and should not be fixed at the cost of natural wording."),
				mcp.WithString("source",
					mcp.Required(),
					mcp.Description("Absolute path to source file"),
				),
				mcp.WithString("target",
					mcp.Required(),
					mcp.Description("Absolute path to translated target file"),
				),
			),
			handler: s.handleReviewTranslation,
		},
		{
			def: mcp.NewTool("content_i18n_sync_status",
				mcp.WithDescription("Sync completion status for a directly-edited translation target. Validates target exists, source exists, path pair matches config, and content passes validation. Updates official status store on success."),
				mcp.WithString("target",
					mcp.Required(),
					mcp.Description("Target translation file path"),
				),
				mcp.WithString("source",
					mcp.Required(),
					mcp.Description("Source file path"),
				),
			),
			handler: s.handleSyncStatus,
		},
		{
			def: mcp.NewTool("content_i18n_translation_queue",
				mcp.WithDescription("Get the full translation queue status: total, completed, stale, missing, and next candidate. Supports group filtering. Replaces next_translation."),
				mcp.WithString("group",
					mcp.Description("Optional group filter (e.g. DevOps)"),
				),
			),
			handler: s.handleTranslationQueue,
		},
		{
			def: mcp.NewTool("content_i18n_translate_batch",
				mcp.WithDescription("Process all queued files. With ai-harness, validates and syncs targets you have already written. With deepl, google, or auto, translates by machine as a backup for when the AI agent is unavailable; results are marked translation_quality: machine_draft. A target is written and synced only after validation passes. Returns completed/failed/remaining/planned/warnings."),
				mcp.WithString("group",
					mcp.Description("Optional group filter (e.g. DevOps)"),
				),
				mcp.WithString("provider",
					mcp.Description("ai-harness, deepl, google, or auto (config order, next provider on failure). Defaults to translation.default_provider"),
				),
				mcp.WithNumber("limit",
					mcp.Description("Max files to process (0 = all)"),
				),
				mcp.WithBoolean("stop_on_fail",
					mcp.Description("Stop on first failure"),
				),
				mcp.WithBoolean("overwrite",
					mcp.Description("Let a machine provider replace existing targets. Off by default so edited translations are kept"),
				),
				mcp.WithBoolean("dry_run",
					mcp.Description("Show plan without executing"),
				),
			),
			handler: s.handleTranslateBatch,
		},
		{
			def: mcp.NewTool("content_i18n_validate_site",
				mcp.WithDescription("Validate Hugo site URL policy and canonical routes"),
			),
			handler: s.handleValidateSite,
		},
	}
}

func (s *Server) handleStatus(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	report, err := core.Status(s.cfg)
	if err != nil {
		return errorResponse(err)
	}

	return jsonResponse(map[string]any{
		"project_type":              report.ProjectType,
		"source_language":           report.SourceLanguage,
		"source_path":               report.SourcePath,
		"target_languages":          report.TargetLanguages,
		"source_file_count":         report.SourceFileCount,
		"target_file_count":         report.TargetFileCount,
		"missing_translation_count": report.MissingCount,
	})
}

func (s *Server) handleValidateSite(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if s.cfg.Adapter.Name != core.AdapterHugo {
		return mcp.NewToolResultText(fmt.Sprintf("validate-site only supports hugo adapter (got: %s)", s.cfg.Adapter.Name)), nil
	}

	warnings := core.ValidateSiteConfig(s.cfg)
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}

	hugoRoot := s.cfg.ConfigDir
	result, err := core.ValidateSite(s.cfg, hugoRoot)
	if err != nil {
		return errorResponse(err)
	}

	if result.Passed {
		return mcp.NewToolResultText("PASS"), nil
	}

	out, err := json.MarshalIndent(map[string]any{
		"hugo_output": result.HugoOutput,
		"violations":  result.Violations,
	}, "", "  ")
	if err != nil {
		return errorResponse(err)
	}
	return mcp.NewToolResultText("FAIL\n" + string(out)), nil
}

func (s *Server) handlePrepareTranslation(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	source, lang, err := requireStrings(req, "source", "language")
	if err != nil {
		return errorResponse(err)
	}

	result, err := core.TranslatePrepare(s.cfg, source, lang)
	if err != nil {
		return errorResponse(err)
	}

	return jsonResponse(result)
}

func (s *Server) handleReviewTranslation(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	source, target, err := requireStrings(req, "source", "target")
	if err != nil {
		return errorResponse(err)
	}

	result, err := core.TranslateReview(s.cfg, source, target)
	if err != nil {
		return errorResponse(err)
	}

	return jsonResponse(result)
}

func (s *Server) handleSyncStatus(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	target, source, err := requireStrings(req, "target", "source")
	if err != nil {
		return errorResponse(err)
	}

	result, err := core.SyncStatus(s.cfg, target, source)
	if err != nil {
		return errorResponse(err)
	}

	return jsonResponse(map[string]any{
		"source":      result.SourcePath,
		"target":      result.TargetPath,
		"language":    result.Language,
		"source_hash": result.SourceHash,
		"status":      "synced",
	})
}

func (s *Server) handleTranslationQueue(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	group := req.GetString("group", "")

	status, err := core.TranslationQueue(s.cfg, group)
	if err != nil {
		return errorResponse(err)
	}

	var next any
	if status.Next != nil {
		next = map[string]any{
			"source":   status.Next.SourcePath,
			"target":   status.Next.TargetPath,
			"language": status.Next.Language,
			"status":   string(status.Next.Status),
		}
	}

	return jsonResponse(map[string]any{
		"total":     status.Total,
		"completed": status.Completed,
		"stale":     status.Stale,
		"missing":   status.Missing,
		"next":      next,
	})
}

func (s *Server) handleTranslateBatch(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	report, err := core.TranslateBatch(s.cfg, core.BatchOptions{
		Group:      req.GetString("group", ""),
		Provider:   req.GetString("provider", ""),
		Limit:      int(req.GetFloat("limit", 0)),
		StopOnFail: req.GetBool("stop_on_fail", false),
		Overwrite:  req.GetBool("overwrite", false),
		DryRun:     req.GetBool("dry_run", false),
	})
	if err != nil {
		return errorResponse(err)
	}

	return jsonResponse(report)
}

func requireStrings(req mcp.CallToolRequest, first, second string) (string, string, error) {
	a, err := req.RequireString(first)
	if err != nil {
		return "", "", err
	}
	b, err := req.RequireString(second)
	return a, b, err
}

func jsonResponse(v any) (*mcp.CallToolResult, error) {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(out)), nil
}

func errorResponse(err error) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError(err.Error()), nil
}

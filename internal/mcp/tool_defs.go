package mcp

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

type toolSpec struct {
	def     mcp.Tool
	handler func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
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

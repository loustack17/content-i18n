# content-i18n

## Boundary

Owns:
- config
- discovery
- init
- prepare/review/sync
- validation
- status sidecar
- queue
- batch orchestration
- CLI
- MCP
- provider adapters
- release/version flow

Does not own:
- consumer routing
- theme behavior
- runtime language switching
- final human editorial review

## Core rules

- translate language only
- preserve structure and technical fidelity
- Chinese output is Traditional Chinese (`zh-TW`) only; Simplified Chinese is rejected in every field, the body, and code; use Taiwan terms
- do not summarize, compress, or restructure
- do not invent facts, examples, or commentary
- do not fake completion by editing status files manually

## Completion rule

A file is complete only when:
1. review or validation passes
2. no leftover source-language prose remains where translation should exist
3. `sync-status` succeeds

## Preserve exactly

Exception: in Chinese targets, Simplified Chinese in these is converted, except in URLs.

- code blocks
- technical inline code
- URLs
- commands
- identifiers
- API names
- paths
- error strings

## MCP tools

- `content_i18n_status`
- `content_i18n_prepare_translation`
- `content_i18n_review_translation`
- `content_i18n_sync_status`
- `content_i18n_translation_queue`
- `content_i18n_translate_batch`
- `content_i18n_validate_site`

## Built-in starter types

- `hugo`
- `generic-markdown`

Current site validation implementation is Hugo-oriented. Core engine is not.

## Workflow

Single file:
1. prepare
2. write target to `target_path`, following `prompt`
3. check meaning against the source with `review_prompt`
4. polish with `polish_prompt`, then recheck the meaning of changed sentences
5. review, and fix errors until `ready_to_sync=true` (warnings are suggestions)
6. sync-status

Batch:
- queue = `batch-status` / `next`
- orchestration = `translate-batch`

## Secret handling

- keep provider secrets out of `content-i18n.yaml`
- use environment variables or local secret manager
- never commit API keys or service-account files

## Verify

```bash
gofmt -w cmd internal prompts
go test ./...
go build ./cmd/content-i18n
```

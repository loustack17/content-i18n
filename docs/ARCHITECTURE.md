# Architecture

## Goal

Translate documents across languages without changing structure or technical meaning.

## Layers

```text
consumer repo
  ├─ content roots
  ├─ content-i18n.yaml
  ├─ glossary
  └─ style pack
        │
        ▼
CLI / MCP
        │
        ▼
internal/core
  ├─ init
  ├─ prepare/review/sync
  ├─ queue
  ├─ batch orchestration
  └─ site validation entrypoint
        │
        ├─ validator
        ├─ structure
        ├─ frontmatter
        ├─ content
        ├─ translator (Markdown <-> provider markup)
        └─ providers
```

## Boundaries

Core owns:
- config load and validation
- content discovery
- prepare/review/sync
- queue and batch control
- provider integration
- CLI and MCP

Core does not own:
- consumer routing
- theme behavior
- runtime language switching
- final editorial approval

Provider secrets are not stored in config.
Runtime reads them from process environment.

## Where to add things

| To add | Edit |
|---|---|
| CLI command | one entry in `commands` in `cmd/content-i18n/main.go`, plus its run function |
| MCP tool | one entry in `allToolSpecs` in `internal/mcp/tools.go`, plus its handler |
| validation rule | one function, listed in `targetChecks`, `sourceChecks`, or `styleChecks` in `internal/validator/validator.go` |
| translation provider | one package with `TranslateBatch`, listed in `registry` in `internal/providers/providers.go` |
| starter type | one template in `internal/core/templates`, listed in `configTemplates` in `internal/core/init.go` |

## Main flows

### Init

```text
init
  -> write content-i18n.yaml
  -> write glossary
  -> write style pack
```

### Single file

```text
source
  -> prepare
  -> external translation or manual edit
  -> meaning check against source (review_prompt)
  -> polish (polish_prompt)
  -> review
  -> sync-status
```

### Queue

```text
discover source/target pairs
  -> compare source hash with status sidecar
  -> classify completed / stale / missing
  -> expose next candidate
```

### Batch

```text
queue
  -> ai-harness: load the target written by the agent
     deepl/google/auto: translate to a draft, next provider on failure
  -> validate
  -> leftover-source-language check
  -> write target (machine providers)
  -> sync-status
```

## Completion rule

A file is complete only when:
1. review or validation passes
2. no leftover source-language prose remains where translation should exist
3. `sync-status` succeeds

## Validation scope

- heading and section order
- paragraph/list/table/blockquote shape
- code block preservation
- technical inline literal preservation
- URL preservation
- leftover source language, ignoring code and URLs
- Simplified Chinese in Chinese targets, in every frontmatter field, the body, and code; only URLs and link targets are exempt
- terms not used in Taiwan (`internal/taiwan/terms.txt`); terms that depend on context only warn
- omission checks

Advisory only, reported as warnings:
- paragraph count
- title case, glossary, and tone rules

Meaning is not checked by the validator. `review_prompt` covers it.

## Queue state

Derived from:
- discovered source files
- expected target files
- `.content-i18n/status.json`

States:
- `completed`
- `stale`
- `missing`

## MCP surface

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

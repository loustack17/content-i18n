# Guidelines

## Core rules

- Translate language only.
- Preserve structure and technical fidelity.
- Do not summarize, compress, or restructure.
- Do not invent facts, examples, or commentary.
- Do not fake completion by editing status files manually.

## Completion rules

A file is complete only when:
1. review or validation passes
2. no leftover source-language prose remains where translation should exist
3. `sync-status` succeeds

## Preserve exactly

- code blocks
- technical inline code
- URLs
- commands
- identifiers
- API names
- paths
- error strings

## Single-file workflow

1. `prepare`
2. write target
3. `review`
4. fix until `ready_to_sync=true`
5. `sync-status`

## Queue workflow

Use:
- `batch-status`
- `next`

## Batch workflow

Use:
- `translate-batch`

## Agent rules

Agents should:
- treat `content-i18n` as workflow authority
- use MCP/CLI outputs instead of inventing completion rules
- stop and report real blockers

Agents should not:
- inspect internals first if public workflow is enough
- work around validator conflicts by corrupting documents
- claim completion without review and sync

## Install/release rules

Install paths:
- `go install`
- clone + build

Release scope:
- source release only
- no per-OS binary packaging in current release flow

# Guidelines

## Core rules

- translate language only
- preserve structure and technical fidelity
- do not summarize, compress, or restructure
- do not invent facts, examples, or commentary
- do not fake completion by editing status files manually

## Completion rule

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

- `batch-status`
- `next`

## Batch workflow

- `translate-batch`

## Agent rules

Do:
- treat `content-i18n` as workflow authority
- use MCP/CLI outputs as source of truth
- stop and report real blockers

Do not:
- inspect internals first if public workflow is enough
- work around validator conflicts by corrupting documents
- claim completion without review and sync

## Secret handling

- keep provider secrets out of `content-i18n.yaml`
- keep API keys and service-account files out of the repo
- use environment variables or a local secret manager

## Install and release

Install:
- `go install`
- clone + build

Release:
- source release only
- no per-OS binary packaging

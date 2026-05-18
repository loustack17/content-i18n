# content-i18n

Standalone fidelity-first translation tool.

## Scope

Translates language only.
Preserves structure, technical literals, references, and meaning.

Does not own:
- consumer routing
- theme behavior
- runtime language switching
- final human editorial review

## Install

### go install

```bash
go install github.com/loustack17/content-i18n/cmd/content-i18n@latest
content-i18n version
```

### manual

```bash
git clone https://github.com/loustack17/content-i18n.git
cd content-i18n
go build -o ./content-i18n ./cmd/content-i18n
./content-i18n version
```

## First run

In the consumer repo root:

```bash
content-i18n init --type hugo --output ./content-i18n.yaml
content-i18n status --config ./content-i18n.yaml
```

Built-in starter types:
- `hugo`
- `generic-markdown`

`init` creates:
- `content-i18n.yaml`
- `.content-i18n/glossary.yaml`
- `.content-i18n/style/technical-english.yaml`

## Commands

```bash
content-i18n init --type hugo --output ./content-i18n.yaml
content-i18n init --type generic-markdown --output ./content-i18n.yaml
content-i18n version
content-i18n status --config content-i18n.yaml
content-i18n prepare --config content-i18n.yaml --file <source.md> --to <lang>
content-i18n review --config content-i18n.yaml --file <target.md> --source <source.md>
content-i18n sync-status --config content-i18n.yaml --file <target.md> --source <source.md>
content-i18n batch-status --config content-i18n.yaml [--group <group>]
content-i18n next --config content-i18n.yaml [--group <group>]
content-i18n translate-batch --config content-i18n.yaml --provider deepl [--group <group>]
content-i18n validate-site --config content-i18n.yaml
content-i18n mcp --config content-i18n.yaml
```

## Completion rule

A file is complete only when:
1. review or validation passes
2. no leftover source-language prose remains where translation should exist
3. `sync-status` succeeds

## MCP tools

- `content_i18n_status`
- `content_i18n_prepare_translation`
- `content_i18n_review_translation`
- `content_i18n_sync_status`
- `content_i18n_translation_queue`
- `content_i18n_translate_batch`
- `content_i18n_validate_site`

## Docs

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- [docs/CONFIG.md](docs/CONFIG.md)
- [docs/GUIDELINES.md](docs/GUIDELINES.md)

## Verify

```bash
gofmt -w cmd internal
go test ./...
go build ./cmd/content-i18n
```

# Config

## Location

`content-i18n.yaml` belongs in the consumer repo root.

Support files created by `init`:

```text
.content-i18n/glossary.yaml
.content-i18n/style/technical-english.yaml
```

## Init

```bash
content-i18n init --type hugo --output ./content-i18n.yaml
content-i18n init --type generic-markdown --output ./content-i18n.yaml
```

## Built-in starter types

- `hugo`
- `generic-markdown`

## Top-level sections

- `project`
- `paths`
- `adapter`
- `url_policy` for Hugo starter
- `translation`
- `style`

## Required fields

- `project.type`
- `project.source_language`
- `project.target_languages`
- `paths.source`
- `paths.targets`
- `translation.default_provider`

## Path rules

- YAML paths are consumer-relative
- loader resolves them from config directory
- source root must exist
- target root can be created later

## Minimal example

```yaml
project:
  type: generic-markdown
  source_language: zh-TW
  target_languages:
    - en

paths:
  source: docs/zh-TW
  targets:
    en: docs/en

adapter:
  name: generic-markdown
  preserve_relative_paths: true

translation:
  default_provider: ai-harness

style:
  pack: .content-i18n/style/technical-english.yaml
  glossary: .content-i18n/glossary.yaml
```

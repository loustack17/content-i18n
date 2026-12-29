# Config

## Location

`content-i18n.yaml` belongs in the consumer repo root.

Support files from `init`:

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

- paths are consumer-relative
- loader resolves from config directory
- source root must exist
- target root can be created later

## Target languages

Chinese output must be `zh-TW` or `zh-Hant`. `zh` and `zh-CN` targets are rejected.

## Prompts

`prepare` returns built-in prompts. To override one, create it next to `content-i18n.yaml`:

- `prompts/translate-section.md`
- `prompts/review-translation.md`
- `prompts/polish.md`

## Provider secrets

Set provider names in `content-i18n.yaml`.
Keep secrets outside the repo.

```yaml
translation:
  default_provider: deepl
  fallback_providers:
    - google
    - ai-harness
```

### DeepL

```text
DEEPL_API_KEY
DEEPL_API_URL   optional
```

### Google

```text
GOOGLE_APPLICATION_CREDENTIALS
GOOGLE_CLOUD_PROJECT
GOOGLE_TRANSLATE_LOCATION   optional
```

Rules:
- keep secrets in OS environment variables or a local secret manager
- keep Google service-account JSON outside the repo
- never commit API keys, service-account JSON, or private env files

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

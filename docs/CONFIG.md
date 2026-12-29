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
DEEPL_API_URL   optional; chosen from the key type by default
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

## Backup when the AI is unavailable

Run from a terminal; no AI agent is needed.

```bash
content-i18n translate-batch --config content-i18n.yaml --provider auto --dry-run
content-i18n translate-batch --config content-i18n.yaml --provider auto
```

- `auto` tries `default_provider`, then `fallback_providers`, in order. It moves on when a provider fails, runs out of quota, or returns text that fails validation. `ai-harness` is skipped. With no machine provider configured it tries `deepl`, then `google`.
- Code, inline code, and URLs are never translated. Only `title`, `description`, `summary`, and `keywords` are translated in the frontmatter. For Chinese targets, the whole draft, including all frontmatter fields and code, is converted to Traditional Chinese with Taiwan terms. URLs and link targets are kept.
- An existing target is kept unless you pass `--overwrite`.
- A target is written only after validation passes. A rejected draft stays in `work/<slug>/machine-draft.md`. The slug is the source path without `.md`, plus the language, such as `posts/intro.en`.
- Results are marked `translation_quality: machine_draft`. Find them later with `grep -rl "translation_quality: machine_draft" <target dir>`.
- The glossary is not sent to DeepL or Google.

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

translation:
  default_provider: ai-harness

style:
  pack: .content-i18n/style/technical-english.yaml
  glossary: .content-i18n/glossary.yaml
```

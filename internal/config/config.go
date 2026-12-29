package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Project     ProjectConfig     `yaml:"project" json:"project"`
	Paths       PathsConfig       `yaml:"paths" json:"paths"`
	Adapter     AdapterConfig     `yaml:"adapter" json:"adapter"`
	URLPolicy   URLPolicyConfig   `yaml:"url_policy" json:"url_policy"`
	Translation TranslationConfig `yaml:"translation" json:"translation"`
	Style       StyleConfig       `yaml:"style" json:"style"`
	ConfigDir   string
}

type ProjectConfig struct {
	Type            string   `yaml:"type" json:"type"`
	SourceLanguage  string   `yaml:"source_language" json:"source_language"`
	TargetLanguages []string `yaml:"target_languages" json:"target_languages"`
}

type PathsConfig struct {
	Source  string            `yaml:"source" json:"source"`
	Targets map[string]string `yaml:"targets" json:"targets"`
}

type AdapterConfig struct {
	Name                  string `yaml:"name" json:"name"`
	Mode                  string `yaml:"mode" json:"mode"`
	PreserveRelativePaths bool   `yaml:"preserve_relative_paths" json:"preserve_relative_paths"`
	TranslationKey        string `yaml:"translation_key" json:"translation_key"`
}

type URLPolicyConfig struct {
	Canonical          map[string]string        `yaml:"canonical" json:"canonical"`
	RuntimeTranslation RuntimeTranslationConfig `yaml:"runtime_translation" json:"runtime_translation"`
}

type RuntimeTranslationConfig struct {
	Enabled            bool     `yaml:"enabled" json:"enabled"`
	Route              string   `yaml:"route" json:"route"`
	QueryParam         string   `yaml:"query_param" json:"query_param"`
	CanonicalLanguages []string `yaml:"canonical_languages" json:"canonical_languages"`
}

type TranslationConfig struct {
	DefaultProvider   string       `yaml:"default_provider" json:"default_provider"`
	FallbackProviders []string     `yaml:"fallback_providers" json:"fallback_providers"`
	Output            OutputConfig `yaml:"output" json:"output"`
}

type OutputConfig struct {
	Draft                   bool `yaml:"draft" json:"draft"`
	Reviewed                bool `yaml:"reviewed" json:"reviewed"`
	PreserveCodeBlocks      bool `yaml:"preserve_code_blocks" json:"preserve_code_blocks"`
	PreserveInlineCode      bool `yaml:"preserve_inline_code" json:"preserve_inline_code"`
	PreserveFrontmatterKeys bool `yaml:"preserve_frontmatter_keys" json:"preserve_frontmatter_keys"`
	PreserveLinks           bool `yaml:"preserve_links" json:"preserve_links"`
}

type StyleConfig struct {
	Pack        string     `yaml:"pack" json:"pack"`
	Glossary    string     `yaml:"glossary" json:"glossary"`
	BannedWords []string   `yaml:"banned_words" json:"banned_words"`
	Tone        ToneConfig `yaml:"tone" json:"tone"`
}

type ToneConfig struct {
	AbstractOpenerThreshold int      `yaml:"abstract_opener_threshold" json:"abstract_opener_threshold"`
	AbstractTerms           []string `yaml:"abstract_terms" json:"abstract_terms"`
	HeadingDocLikePrefixes  []string `yaml:"heading_doc_like_prefixes" json:"heading_doc_like_prefixes"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	cfgDir := filepath.Dir(path)
	cfg.ConfigDir = cfgDir
	cfg.Paths.Source = cfg.Resolve(cfg.Paths.Source)
	for lang, target := range cfg.Paths.Targets {
		cfg.Paths.Targets[lang] = cfg.Resolve(target)
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}
	setDefaults(&cfg)

	return &cfg, nil
}

func (c *Config) StatusFilePath() string {
	return filepath.Join(c.ConfigDir, ".content-i18n", "status.json")
}

// Resolve returns path relative to the config file's directory.
func (c *Config) Resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(c.ConfigDir, path)
}

// validateTargetLanguage allows Chinese output only in Traditional Chinese.
func validateTargetLanguage(lang string) error {
	switch lower := strings.ToLower(lang); {
	case lower == "zh-tw", lower == "zh-hant", lower == "zh-hant-tw":
		return nil
	case lower == "zh", strings.HasPrefix(lower, "zh-"):
		return fmt.Errorf("project.target_languages: %q is not supported, Chinese output must be zh-TW", lang)
	}
	return nil
}

func validate(cfg *Config) error {
	if cfg.Project.Type == "" {
		return fmt.Errorf("project.type required")
	}
	if cfg.Project.SourceLanguage == "" {
		return fmt.Errorf("project.source_language required")
	}
	if len(cfg.Project.TargetLanguages) == 0 {
		return fmt.Errorf("project.target_languages required")
	}
	for _, lang := range cfg.Project.TargetLanguages {
		if err := validateTargetLanguage(lang); err != nil {
			return err
		}
	}
	if cfg.Paths.Source == "" {
		return fmt.Errorf("paths.source required")
	}
	if len(cfg.Paths.Targets) == 0 {
		return fmt.Errorf("paths.targets required")
	}
	if cfg.Translation.DefaultProvider == "" {
		return fmt.Errorf("translation.default_provider required")
	}

	if _, err := os.Stat(cfg.Paths.Source); err != nil {
		return fmt.Errorf("paths.source not found: %w", err)
	}

	for lang, target := range cfg.Paths.Targets {
		dir := filepath.Dir(target)
		if _, err := os.Stat(dir); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("paths.targets[%s] error: %w", lang, err)
		}
	}

	return nil
}

func setDefaults(cfg *Config) {
	if cfg.Style.Tone.AbstractOpenerThreshold == 0 {
		cfg.Style.Tone.AbstractOpenerThreshold = 3
	}
	if len(cfg.Style.Tone.AbstractTerms) == 0 {
		cfg.Style.Tone.AbstractTerms = []string{"identity", "solution", "approach", "mechanism", "paradigm", "methodology"}
	}
	if len(cfg.Style.Tone.HeadingDocLikePrefixes) == 0 {
		cfg.Style.Tone.HeadingDocLikePrefixes = []string{"overview of", "introduction to", "prerequisites for", "what is", "definition of"}
	}
}

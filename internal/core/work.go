package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/structure"
	"github.com/loustack17/content-i18n/prompts"
)

// WorkPacket is what a translator needs for one source file. It is also written
// to Dir, except for empty parts.
type WorkPacket struct {
	Dir         string
	Source      string
	Prompt      string
	Glossary    string
	Style       string
	Context     string
	Fingerprint structure.StructureFingerprint
}

type WorkMeta struct {
	SourcePath     string                         `json:"source_path"`
	TargetLanguage string                         `json:"target_language"`
	Provider       string                         `json:"provider,omitempty"`
	StructureHash  string                         `json:"structure_hash"`
	Fingerprint    structure.StructureFingerprint `json:"fingerprint"`
	Headings       []string                       `json:"headings"`
	URLs           []string                       `json:"urls"`
}

func SlugFromPath(sourcePath string, sourceRoot string) string {
	rel, err := filepath.Rel(sourceRoot, sourcePath)
	if err != nil {
		rel = sourcePath
	}
	rel = strings.TrimSuffix(rel, ".md")
	return strings.ReplaceAll(rel, string(filepath.Separator), "-")
}

func workDir(cfg *config.Config, sourcePath string) string {
	return filepath.Join("work", SlugFromPath(sourcePath, cfg.Paths.Source))
}

func GenerateWorkPacket(cfg *config.Config, sourceFile string, targetLang string) (*WorkPacket, error) {
	source, err := os.ReadFile(sourceFile)
	if err != nil {
		return nil, fmt.Errorf("read source: %w", err)
	}
	prompt, err := loadPrompt(cfg, "translate-section.md", prompts.Translate(cfg.Project.SourceLanguage, targetLang))
	if err != nil {
		return nil, err
	}
	glossary, err := readOptional(cfg, cfg.Style.Glossary)
	if err != nil {
		return nil, fmt.Errorf("read glossary: %w", err)
	}
	style, err := readOptional(cfg, cfg.Style.Pack)
	if err != nil {
		return nil, fmt.Errorf("read style: %w", err)
	}

	fp := structure.ComputeFingerprint(string(source))
	meta := WorkMeta{
		SourcePath:     sourceFile,
		TargetLanguage: targetLang,
		Provider:       "manual",
		StructureHash:  fp.Hash,
		Fingerprint:    fp.Fingerprint,
		Headings:       structure.ExtractHeadings(string(source)),
		URLs:           structure.UniqueStrings(structure.URLs(string(source))),
	}
	metaData, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal meta: %w", err)
	}

	packet := &WorkPacket{
		Dir:         workDir(cfg, sourceFile),
		Source:      string(source),
		Prompt:      prompt,
		Glossary:    glossary,
		Style:       style,
		Context:     buildHarnessContext(meta),
		Fingerprint: fp.Fingerprint,
	}
	for _, file := range []struct{ name, text string }{
		{"source.md", packet.Source},
		{"prompt.md", packet.Prompt},
		{"glossary.md", packet.Glossary},
		{"style.md", packet.Style},
		{"meta.json", string(metaData)},
		{"context.md", packet.Context},
	} {
		if file.text == "" {
			continue
		}
		if err := writeFile(filepath.Join(packet.Dir, file.name), file.text); err != nil {
			return nil, err
		}
	}

	targetPath := filepath.Join(packet.Dir, "target.md")
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		if err := writeFile(targetPath, ""); err != nil {
			return nil, err
		}
	}
	return packet, nil
}

// readOptional returns the content of a file named in the config, or "" when it
// is not set or does not exist.
func readOptional(cfg *config.Config, path string) (string, error) {
	if path == "" {
		return "", nil
	}
	data, err := os.ReadFile(cfg.Resolve(path))
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	return string(data), nil
}

func writeFile(path string, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(text), 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	return nil
}

// loadPrompt returns prompts/<name> from the consumer repo, or fallback when the
// consumer does not override it.
func loadPrompt(cfg *config.Config, name string, fallback string) (string, error) {
	data, err := os.ReadFile(filepath.Join(cfg.ConfigDir, "prompts", name))
	if os.IsNotExist(err) {
		return fallback, nil
	}
	if err != nil {
		return "", fmt.Errorf("read prompt: %w", err)
	}
	return string(data), nil
}

func buildHarnessContext(meta WorkMeta) string {
	var b strings.Builder
	b.WriteString("# Translation Harness Context\n\n")
	b.WriteString("## Hard Contract\n\n")
	b.WriteString("- Translate language only.\n")
	b.WriteString("- Preserve structure, content coverage, argument flow, and style class.\n")
	b.WriteString("- Do not summarize, compress, or editorialize. Sentences may be reshaped inside a paragraph.\n")
	b.WriteString("- The target must be the same article in another language.\n\n")
	b.WriteString("## Source Structure Fingerprint\n\n")
	fmt.Fprintf(&b, "- structure_hash: `%s`\n", meta.StructureHash)
	fmt.Fprintf(&b, "- H2 headings: %d\n", meta.Fingerprint.H2Count)
	fmt.Fprintf(&b, "- H3 headings: %d\n", meta.Fingerprint.H3Count)
	fmt.Fprintf(&b, "- H4 headings: %d\n", meta.Fingerprint.H4Count)
	fmt.Fprintf(&b, "- ordered list items: %d\n", meta.Fingerprint.OrderedListCount)
	fmt.Fprintf(&b, "- unordered list items: %d\n", meta.Fingerprint.UnorderedListCount)
	fmt.Fprintf(&b, "- table rows: %d\n", meta.Fingerprint.TableCount)
	fmt.Fprintf(&b, "- paragraphs: %d\n", meta.Fingerprint.ParagraphCount)
	fmt.Fprintf(&b, "- blockquotes: %d\n", meta.Fingerprint.BlockquoteCount)
	fmt.Fprintf(&b, "- fenced code blocks: %d\n\n", meta.Fingerprint.CodeBlockCount)
	b.WriteString("## Heading Order\n\n")
	for i, h := range meta.Headings {
		fmt.Fprintf(&b, "%d. %s\n", i+1, h)
	}
	b.WriteString("\n## Preserved URLs\n\n")
	if len(meta.URLs) == 0 {
		b.WriteString("- none\n")
	} else {
		for _, u := range meta.URLs {
			fmt.Fprintf(&b, "- %s\n", u)
		}
	}
	b.WriteString("\n## Translation Self-Check\n\n")
	b.WriteString("1. Heading hierarchy and order match source.\n")
	b.WriteString("2. Paragraph count per section matches source.\n")
	b.WriteString("3. Lists, tables, examples, references, blockquotes, and URLs remain present.\n")
	b.WriteString("4. Code blocks, inline code, commands, and identifiers remain exact.\n")
	b.WriteString("5. No untranslated source prose remains in the target.\n")
	b.WriteString("6. No section is shortened into a summary.\n")
	b.WriteString("7. Style class matches source.\n")
	return b.String()
}

// Package validator checks a translated document, alone or against its source.
package validator

import (
	"fmt"
	"os"

	"github.com/loustack17/content-i18n/internal/frontmatter"
	"github.com/loustack17/content-i18n/internal/structure"
	"github.com/loustack17/content-i18n/internal/taiwan"
)

type ValidateOptions struct {
	// TargetLang falls back to target_lang in the target frontmatter.
	TargetLang   string
	GlossaryPath string
	BannedWords  []string
	ToneChecks   ToneCheckOptions
}

type ToneCheckOptions struct {
	AbstractOpenerThreshold int
	AbstractTerms           []string
	HeadingDocLikePrefixes  []string
}

// Violation is a validation finding. Advisory findings are reported but do not
// fail the review.
type Violation struct {
	Field        string
	Section      string
	Message      string
	SuggestedFix string
	Advisory     bool
}

// Blocking returns the violations that must be fixed before sync.
func Blocking(violations []Violation) []Violation {
	var out []Violation
	for _, v := range violations {
		if !v.Advisory {
			out = append(out, v)
		}
	}
	return out
}

// page is one markdown file in the forms the checks read.
type page struct {
	raw  string
	body string
	text string // raw without fenced code
	doc  frontmatter.Document
}

func newPage(raw string, doc frontmatter.Document) page {
	return page{raw: raw, body: structure.ExtractBody(raw), text: structure.StripFences(raw), doc: doc}
}

type document struct {
	target     page
	source     page
	targetLang string
	opts       ValidateOptions
	glossary   []glossaryTerm
	// copied returns how text copied from the source must appear in the target.
	copied func(string) string
}

type check func(*document) []Violation

// Violations are reported in the order of these lists.
var (
	targetChecks = []check{
		checkFrontmatterPresent,
		checkTitle,
		checkDraft,
		checkLanguage,
		checkLanguageMetadata,
		checkTitleCase,
	}

	sourceChecks = []check{
		checkTranslationKey,
		checkSourceLang,
		checkCodeBlocks,
		checkInlineCode,
		checkURLs,
		sameCount("headings", "H2 headings", headingFix, textMatches(structure.H2Re)),
		sameCount("headings", "H3 headings", headingFix, textMatches(structure.H3Re)),
		sameCount("headings", "H4 headings", headingFix, textMatches(structure.H4Re)),
		checkHeadingSequence,
		sameCount("lists", "ordered list items", listFix, bodyMatches(structure.OLRe)),
		sameCount("lists", "unordered list items", listFix, bodyMatches(structure.ULRe)),
		sameCount("tables", "table rows", "preserve table structure from source", bodyMatches(structure.TableRe)),
		checkTableColumns,
		sameCount("blockquotes", "blockquotes", "preserve blockquote structure from source", bodyMatches(structure.BQRe)),
		sameCount("code", "fenced code blocks", "preserve all code blocks from source", countFences),
		checkParagraphs,
		checkOmission,
		checkGlossary,
	}

	styleChecks = []check{
		checkBannedWords,
		checkAbstractOpeners,
		checkAbstractTerms,
		checkHeadingPhrasing,
	}
)

// Validate checks the target file. sourcePath and opts are optional.
func Validate(targetPath string, sourcePath string, opts *ValidateOptions) ([]Violation, error) {
	targetData, err := os.ReadFile(targetPath)
	if err != nil {
		return nil, fmt.Errorf("read target: %w", err)
	}
	targetDoc, err := frontmatter.Split(string(targetData))
	if err != nil {
		return []Violation{{Field: "frontmatter", Section: "header", Message: fmt.Sprintf("invalid frontmatter: %v", err), SuggestedFix: "fix YAML frontmatter syntax"}}, nil
	}

	d := &document{
		target:     newPage(string(targetData), targetDoc),
		targetLang: targetDoc.Metadata.TargetLang,
		copied:     func(text string) string { return text },
	}
	if opts != nil {
		d.opts = *opts
	}
	if d.opts.TargetLang != "" {
		d.targetLang = d.opts.TargetLang
	}
	if d.opts.GlossaryPath != "" {
		// An unreadable glossary disables the glossary checks.
		d.glossary, _ = loadGlossary(d.opts.GlossaryPath)
	}

	checks := [][]check{targetChecks, styleChecks}
	if sourcePath != "" {
		sourceData, err := os.ReadFile(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("read source: %w", err)
		}
		sourceDoc, err := frontmatter.Split(string(sourceData))
		if err != nil {
			return nil, fmt.Errorf("parse source frontmatter: %w", err)
		}
		d.source = newPage(string(sourceData), sourceDoc)
		// Copied text must be Traditional Chinese in a Chinese target.
		if IsChinese(d.targetLang) {
			d.copied = taiwan.Convert
		}
		checks = [][]check{targetChecks, sourceChecks, styleChecks}
	}

	var violations []Violation
	for _, list := range checks {
		for _, c := range list {
			violations = append(violations, c(d)...)
		}
	}
	return violations, nil
}

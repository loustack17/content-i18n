package validator

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/loustack17/content-i18n/internal/structure"
)

// The checks here compare what the target must copy from the source.

func checkTranslationKey(d *document) []Violation {
	key := d.copied(d.source.doc.Metadata.TranslationKey)
	if key == "" || d.target.doc.Metadata.TranslationKey == key {
		return nil
	}
	return headerViolation("translationKey", "translationKey mismatch", fmt.Sprintf("set translationKey to %q", key))
}

func checkSourceLang(d *document) []Violation {
	source, target := d.source.doc.Metadata.SourceLang, d.target.doc.Metadata.SourceLang
	if source == "" || source == target {
		return nil
	}
	return headerViolation("language", fmt.Sprintf("source_lang mismatch: source has %q, target has %q", source, target), "set matching source_lang")
}

func checkCodeBlocks(d *document) []Violation {
	source := structure.ExtractCodeBlocks(d.source.raw)
	target := structure.ExtractCodeBlocks(d.target.raw)
	violation := func(message, fix string) []Violation {
		return []Violation{{Field: "codeBlocks", Section: "body", Message: message, SuggestedFix: fix}}
	}
	if len(target) != len(source) {
		return violation(fmt.Sprintf("target has %d code blocks, source has %d", len(target), len(source)), "preserve all code blocks from source")
	}
	for i := range source {
		if want := strings.TrimSpace(d.copied(source[i])); want != strings.TrimSpace(target[i]) {
			return violation(fmt.Sprintf("code block %d content differs from source", i+1), "use exactly this code block:\n"+want)
		}
	}
	return nil
}

func checkInlineCode(d *document) []Violation {
	source := technicalInline(d.source.raw)
	target := technicalInline(d.target.raw)
	violation := func(message, fix string) []Violation {
		return []Violation{{Field: "inlineCode", Section: "body", Message: message, SuggestedFix: fix}}
	}
	if len(target) < len(source) {
		return violation(fmt.Sprintf("target has %d technical inline code, source has %d", len(target), len(source)), "preserve all technical inline code from source")
	}
	// Extra spans in the target make positions meaningless.
	if len(target) > len(source) {
		return nil
	}
	for i := range source {
		got := "`" + strings.TrimSpace(target[i]) + "`"
		if want := d.copied("`" + strings.TrimSpace(source[i]) + "`"); want != got {
			return violation(fmt.Sprintf("inline code %q changed to %q", source[i], target[i]), "use "+want)
		}
	}
	return nil
}

// technicalInline returns the inline code spans that must not be translated.
func technicalInline(markdown string) []string {
	var out []string
	for _, span := range structure.ExtractInlineCode(markdown) {
		if isTechnicalInline(span) {
			out = append(out, span)
		}
	}
	return out
}

var technicalInlineRe = regexp.MustCompile(`^[\w./\-]+$|[\[\](){}]`)

func isTechnicalInline(span string) bool {
	span = strings.TrimSpace(span)
	if strings.IndexFunc(span, structure.IsCJK) >= 0 {
		return false
	}
	return technicalInlineRe.MatchString(span) ||
		strings.IndexFunc(span, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}

func checkURLs(d *document) []Violation {
	seen := make(map[string]bool)
	for _, u := range structure.URLs(d.target.raw) {
		seen[u] = true
	}
	var violations []Violation
	for _, u := range structure.URLs(d.source.raw) {
		if !seen[u] {
			seen[u] = true
			violations = append(violations, Violation{Field: "urls", Section: "body", Message: fmt.Sprintf("URL missing: %s", u), SuggestedFix: "restore URL from source"})
		}
	}
	return violations
}

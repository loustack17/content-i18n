package validator

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/loustack17/content-i18n/internal/frontmatter"
	"github.com/loustack17/content-i18n/internal/structure"
	"github.com/loustack17/content-i18n/internal/taiwan"
)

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

func hasLangPrefix(lang, prefix string) bool {
	lang = strings.ToLower(lang)
	return lang == prefix || strings.HasPrefix(lang, prefix+"-")
}

// IsChinese reports whether lang is a Chinese language tag.
func IsChinese(lang string) bool { return hasLangPrefix(lang, "zh") }

// isEnglish treats an unknown language as English, the default target.
func isEnglish(lang string) bool { return lang == "" || hasLangPrefix(lang, "en") }

// UsesCJK reports whether text in lang is expected to contain CJK characters.
func UsesCJK(lang string) bool {
	return IsChinese(lang) || hasLangPrefix(lang, "ja") || hasLangPrefix(lang, "ko")
}

func checkLanguage(doc frontmatter.Document, targetLang string) []Violation {
	var violations []Violation

	if IsChinese(targetLang) {
		violations = append(violations, checkTaiwan(doc.Frontmatter, "header")...)
		violations = append(violations, checkTaiwan(doc.Body, "body")...)
	}

	if UsesCJK(targetLang) {
		if cjk, words := structure.CountWords(structure.Prose(doc.Body)); words > cjk {
			violations = append(violations, Violation{Field: "language", Section: "body", Message: fmt.Sprintf("body looks untranslated: %d CJK characters, %d other words", cjk, words), SuggestedFix: "translate the remaining source prose"})
		}
		return violations
	}

	if titleCJK, _ := structure.CountWords(doc.Metadata.Title); titleCJK > 0 {
		violations = append(violations, Violation{Field: "title", Section: "header", Message: fmt.Sprintf("title contains %d CJK character(s)", titleCJK), SuggestedFix: "translate title to target language"})
	}

	if ratio := cjkLetterRatio(structure.Prose(doc.Body)); ratio > 0.05 {
		violations = append(violations, Violation{Field: "language", Section: "body", Message: fmt.Sprintf("CJK ratio %.1f%% exceeds 5%% threshold", ratio*100), SuggestedFix: "translate the remaining CJK prose"})
	}
	return violations
}

func cjkLetterRatio(text string) float64 {
	cjk, total := 0, 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			total++
			if structure.IsCJK(r) {
				cjk++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(cjk) / float64(total)
}

const maxReportedForms = 30

// checkTaiwan rejects Simplified Chinese and terms that are not used in Taiwan.
func checkTaiwan(text string, section string) []Violation {
	report := taiwan.Check(text)
	list := func(forms []string) string {
		return strings.Join(forms[:min(len(forms), maxReportedForms)], ", ")
	}

	var violations []Violation
	if n := len(report.Simplified); n > 0 {
		violations = append(violations, Violation{Field: "language", Section: section, Message: fmt.Sprintf("%d Simplified Chinese character(s) found: %s", n, list(report.Simplified)), SuggestedFix: "convert to Traditional Chinese and use Taiwan terms, not a character-by-character conversion"})
	}
	if n := len(report.Terms); n > 0 {
		violations = append(violations, Violation{Field: "language", Section: section, Message: fmt.Sprintf("%d form(s) not used in Taiwan: %s", n, list(report.Terms)), SuggestedFix: "use the Taiwan term"})
	}
	if n := len(report.Context); n > 0 {
		violations = append(violations, Violation{Field: "language", Section: section, Message: fmt.Sprintf("%d term(s) may be mainland usage: %s", n, list(report.Context)), SuggestedFix: "replace only where the Taiwan term fits the meaning", Advisory: true})
	}
	return violations
}

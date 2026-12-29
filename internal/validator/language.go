package validator

import (
	_ "embed"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/loustack17/content-i18n/internal/frontmatter"
	"github.com/loustack17/content-i18n/internal/structure"
)

// simplifiedPairs holds one "simplified, traditional" character pair per line.
// It is derived from OpenCC's STCharacters and TWVariants tables (Apache-2.0,
// https://github.com/BYVoid/OpenCC), without characters that are also in common
// use in Traditional Chinese, such as 后, 里, 台, and 只.
//
//go:embed simplified.txt
var simplifiedPairs string

var simplifiedChars = parseSimplifiedPairs(simplifiedPairs)

// simplifiedPhrases catches simplified words made only of characters that are
// also valid in Traditional Chinese.
var simplifiedPhrases = []struct{ simplified, traditional string }{
	{"以后", "以後"}, {"之后", "之後"}, {"然后", "然後"}, {"最后", "最後"},
	{"后端", "後端"}, {"后面", "後面"}, {"后来", "後來"}, {"前后", "前後"},
	{"哪里", "哪裡"}, {"云端", "雲端"},
}

// ToTraditional converts Simplified Chinese forms in short text such as a tag.
// It works per character, so a character with several traditional forms always
// gets the most common one.
func ToTraditional(text string) string {
	for _, p := range simplifiedPhrases {
		text = strings.ReplaceAll(text, p.simplified, p.traditional)
	}
	return strings.Map(func(r rune) rune {
		if traditional, ok := simplifiedChars[r]; ok {
			return traditional
		}
		return r
	}, text)
}

func parseSimplifiedPairs(data string) map[rune]rune {
	pairs := make(map[rune]rune)
	for _, line := range strings.Fields(data) {
		simplified, size := utf8.DecodeRuneInString(line)
		traditional, _ := utf8.DecodeRuneInString(line[size:])
		pairs[simplified] = traditional
	}
	return pairs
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
		prose := doc.Body
		for _, key := range append([]string{"tags"}, frontmatter.TranslatedKeys...) {
			if value, ok := doc.RawMeta[key]; ok {
				prose += "\n" + fmt.Sprint(value)
			}
		}
		if found := checkSimplified(prose, "body"); len(found) > 0 {
			violations = append(violations, found...)
		} else if found := checkSimplified(doc.Frontmatter, "header"); len(found) > 0 {
			// Only keys copied from the source, such as slug and aliases, are left.
			found[0].Advisory = true
			violations = append(violations, found...)
		}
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

const maxSimplifiedExamples = 10

func checkSimplified(content string, section string) []Violation {
	prose := structure.Prose(content)

	var examples []string
	seen := make(map[rune]bool)
	for _, r := range prose {
		if traditional, ok := simplifiedChars[r]; ok && !seen[r] {
			seen[r] = true
			examples = append(examples, fmt.Sprintf("%c→%c", r, traditional))
		}
	}
	for _, p := range simplifiedPhrases {
		if strings.Contains(prose, p.simplified) {
			examples = append(examples, p.simplified+"→"+p.traditional)
		}
	}
	if len(examples) == 0 {
		return nil
	}

	shown := strings.Join(examples[:min(len(examples), maxSimplifiedExamples)], ", ")
	return []Violation{{
		Field:        "language",
		Section:      section,
		Message:      fmt.Sprintf("%d Simplified Chinese form(s) found: %s", len(examples), shown),
		SuggestedFix: "rewrite in Traditional Chinese (Taiwan)",
	}}
}

// Package prompts embeds the default prompts returned by prepare.
package prompts

import (
	_ "embed"
	"strings"
)

//go:embed translate-section.md
var translateSection string

//go:embed review-translation.md
var reviewTranslation string

//go:embed target-en.md
var targetEnglish string

//go:embed target-zh.md
var targetChinese string

//go:embed polish.md
var polish string

//go:embed polish-en.md
var polishEnglish string

//go:embed polish-zh.md
var polishChinese string

// Translate returns the default translation prompt for a language pair.
func Translate(sourceLang, targetLang string) string {
	return render(translateSection, byTarget(targetLang, targetEnglish, targetChinese), sourceLang, targetLang)
}

// Review returns the default semantic review prompt for a language pair.
func Review(sourceLang, targetLang string) string {
	return render(reviewTranslation, "", sourceLang, targetLang)
}

// Polish returns the default polish prompt for a language pair.
func Polish(sourceLang, targetLang string) string {
	return render(polish, byTarget(targetLang, polishEnglish, polishChinese), sourceLang, targetLang)
}

func byTarget(targetLang, english, chinese string) string {
	lang := strings.ToLower(targetLang)
	switch {
	case lang == "en" || strings.HasPrefix(lang, "en-"):
		return english
	case lang == "zh" || strings.HasPrefix(lang, "zh-"):
		return chinese
	default:
		return ""
	}
}

func render(base, extra, sourceLang, targetLang string) string {
	text := strings.TrimSpace(base)
	if extra != "" {
		text += "\n\n" + strings.TrimSpace(extra)
	}
	return strings.NewReplacer("{{source_language}}", sourceLang, "{{target_language}}", targetLang).Replace(text) + "\n"
}

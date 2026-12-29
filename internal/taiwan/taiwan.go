// Package taiwan finds and converts Simplified Chinese and mainland Chinese
// usage in text that must be Traditional Chinese as written in Taiwan.
package taiwan

import (
	_ "embed"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/loustack17/content-i18n/internal/structure"
)

// simplified.txt and phrases.txt are derived from OpenCC's STCharacters,
// STPhrases, and TWVariants tables (Apache-2.0, https://github.com/BYVoid/OpenCC).
var (
	// Characters that are only Simplified, one "simplified, traditional" pair
	// per line.
	//go:embed simplified.txt
	simplifiedData string
	// Characters such as 后 and 里 that are valid in both scripts, and phrases
	// that a conversion character by character gets wrong.
	//go:embed phrases.txt
	phrasesData string
	//go:embed terms.txt
	termsData string
)

var (
	simplified = make(dictionary)
	// toTraditional converts text known to be Simplified.
	toTraditional = make(dictionary)
	strict        = make(dictionary)
	context       = make(dictionary)
	allTerms      = make(dictionary)
)

func init() {
	for _, pair := range strings.Fields(simplifiedData) {
		_, size := utf8.DecodeRuneInString(pair)
		simplified.add(pair[:size], pair[size:])
		toTraditional.add(pair[:size], pair[size:])
	}
	for _, line := range strings.Split(strings.TrimSpace(phrasesData), "\n") {
		from, to, _ := strings.Cut(line, " ")
		toTraditional.add(from, to)
	}
	section := strict
	for _, line := range strings.Split(termsData, "\n") {
		fields := strings.Fields(line)
		switch {
		case len(fields) == 0 || fields[0] == "#":
		case fields[0] == "[context]":
			section = context
		case fields[0] == "[strict]":
		default:
			section.add(fields[0], fields[len(fields)-1])
			allTerms.add(fields[0], fields[len(fields)-1])
		}
	}
}

// dictionary maps the first character of each entry to its entries.
type dictionary map[rune][]entry

type entry struct{ from, to string }

func (d dictionary) add(from, to string) {
	first, _ := utf8.DecodeRuneInString(from)
	d[first] = append(d[first], entry{from, to})
}

// replace converts text, preferring the longest entry at each position, and
// calls found for every change.
func (d dictionary) replace(text string, found func(entry)) string {
	var b strings.Builder
	for i := 0; i < len(text); {
		first, size := utf8.DecodeRuneInString(text[i:])
		var best entry
		for _, e := range d[first] {
			if len(e.from) > len(best.from) && strings.HasPrefix(text[i:], e.from) {
				best = e
			}
		}
		if best.from == "" {
			b.WriteString(text[i : i+size])
			i += size
			continue
		}
		if best.from != best.to && found != nil {
			found(best)
		}
		b.WriteString(best.to)
		i += len(best.from)
	}
	return b.String()
}

func (d dictionary) in(text string) bool {
	hit := false
	d.replace(text, func(entry) { hit = true })
	return hit
}

// Report lists what is wrong in a text, as unique "wrong→right" pairs.
type Report struct {
	// Simplified characters.
	Simplified []string
	// Terms are never correct in Taiwan.
	Terms []string
	// Context terms may be correct, depending on the meaning.
	Context []string
}

// Check inspects Markdown, including its frontmatter and code. URLs and link
// targets are skipped, and code is checked only for Simplified characters.
func Check(markdown string) Report {
	var report Report
	seen := make(map[entry]bool)
	collect := func(list *[]string) func(entry) {
		return func(e entry) {
			if !seen[e] {
				seen[e] = true
				*list = append(*list, e.from+"→"+e.to)
			}
		}
	}
	walk(markdown, func(text string, code bool) string {
		simplified.replace(text, collect(&report.Simplified))
		if !code {
			strict.replace(text, collect(&report.Terms))
			context.replace(text, collect(&report.Context))
		}
		return text
	})
	return report
}

// Convert rewrites Markdown for Taiwan. Passages that contain Simplified
// characters are converted in full; in others only strict terms are replaced.
// URLs and link targets are kept, and so is code without Simplified characters.
func Convert(markdown string) string {
	return walk(markdown, func(text string, code bool) string {
		if simplified.in(text) {
			return allTerms.replace(toTraditional.replace(text, nil), nil)
		}
		if code {
			return text
		}
		return strict.replace(text, nil)
	})
}

var (
	inlineCodeRe = regexp.MustCompile("`[^`]*`")
	targetRe     = regexp.MustCompile(`\]\([^)\s]*|\]\[[^\]]*\]|\b(?:src|href)=(?:"[^"]*"|'[^']*')|^\s*\[[^\]]+\]:\s*\S+`)
)

// walk rebuilds Markdown from the results of fn, which gets one passage of a
// line at a time.
func walk(markdown string, fn func(text string, code bool) string) string {
	lines := strings.Split(markdown, "\n")
	fence := ""
	for i, line := range lines {
		code := fence != ""
		if code && structure.ClosesFence(line, fence) {
			fence = ""
		} else if !code {
			fence = structure.FenceMarker(line)
			code = fence != ""
		}
		lines[i] = split(line, inlineCodeRe, func(text string, inline bool) string {
			return split(text, targetRe, func(text string, target bool) string {
				if target {
					return text
				}
				return skipURLs(text, func(text string) string { return fn(text, code || inline) })
			})
		})
	}
	return strings.Join(lines, "\n")
}

func split(text string, re *regexp.Regexp, fn func(text string, matched bool) string) string {
	var b strings.Builder
	start := 0
	for _, loc := range re.FindAllStringIndex(text, -1) {
		b.WriteString(fn(text[start:loc[0]], false))
		b.WriteString(fn(text[loc[0]:loc[1]], true))
		start = loc[1]
	}
	b.WriteString(fn(text[start:], false))
	return b.String()
}

func skipURLs(text string, fn func(string) string) string {
	var b strings.Builder
	for _, url := range structure.URLs(text) {
		before, after, _ := strings.Cut(text, url)
		b.WriteString(fn(before))
		b.WriteString(url)
		text = after
	}
	b.WriteString(fn(text))
	return b.String()
}

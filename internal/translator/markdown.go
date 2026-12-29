// Package translator sends Markdown through a machine translation provider
// without exposing code, URLs, or Markdown syntax to it.
package translator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/loustack17/content-i18n/internal/structure"
)

// Provider translates text fragments. Fragments are XML-escaped and may contain
// <span translate="no" id="N"> (keep content), <a id="N">, <i id="N">, and
// <b id="N"> tags.
type Provider interface {
	TranslateBatch(texts []string, sourceLang, targetLang string) ([]string, error)
}

// Texts translates standalone strings such as a title.
func Texts(p Provider, texts []string, sourceLang, targetLang string) ([]string, error) {
	return translate(p, texts, nil, sourceLang, targetLang)
}

func translate(p Provider, texts []string, refs map[string]bool, sourceLang, targetLang string) ([]string, error) {
	fragments := make([]*fragment, len(texts))
	var pending []*fragment
	var batch []string
	for i, text := range texts {
		fragments[i] = encode(text, refs)
		if fragments[i].hasLetters {
			pending = append(pending, fragments[i])
			batch = append(batch, fragments[i].markup)
		}
	}

	if len(batch) > 0 {
		translated, err := p.TranslateBatch(batch, sourceLang, targetLang)
		if err != nil {
			return nil, err
		}
		if len(translated) != len(batch) {
			return nil, fmt.Errorf("provider returned %d translations for %d texts", len(translated), len(batch))
		}
		for i, f := range pending {
			if f.translated, err = f.decode(translated[i]); err != nil {
				return nil, err
			}
		}
	}

	out := make([]string, len(texts))
	for i, f := range fragments {
		out[i] = f.source
		if f.hasLetters {
			out[i] = f.translated
		}
	}
	return out, nil
}

// Markdown translates a Markdown body. Block structure, code, and URLs are
// copied from the source.
func Markdown(p Provider, body, sourceLang, targetLang string) (string, error) {
	eol := "\n"
	if strings.Contains(body, "\r\n") {
		eol = "\r\n"
		body = strings.ReplaceAll(body, "\r\n", "\n")
	}

	s := &splitter{lines: strings.Split(body, "\n")}
	s.run()

	translated, err := translate(p, s.texts, s.refs(), sourceLang, targetLang)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	for i, text := range translated {
		b.WriteString(s.literals[i])
		b.WriteString(text)
	}
	b.WriteString(s.literal.String())
	return strings.ReplaceAll(b.String(), "\n", eol), nil
}

var (
	// Block markers in front of a line's text: quotes, headings, list items,
	// task boxes, definitions, and footnotes.
	prefixRe    = regexp.MustCompile(`^\s*(?:(?:>|#{1,6}\s|[-*+:]\s|\d+[.)]\s|\[[ xX]\]\s|\[\^[^\]]+\]:\s)\s*)*`)
	quoteRe     = regexp.MustCompile(`^\s*(?:>\s?)+`)
	listRe      = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s`)
	ruleRe      = regexp.MustCompile(`^\s*(?:=+|-{2,}|(?:[-*_]\s*){3,})\s*$`)
	linkDefRe   = regexp.MustCompile(`^\s*\[([^\]^][^\]]*)\]:\s*\S`)
	htmlLineRe  = regexp.MustCompile(`^\s*(?:</?[a-zA-Z][^<>]*>\s*)+$`)
	shortcodeRe = regexp.MustCompile(`^\s*\{\{.*\}\}\s*$`)
	tableRuleRe = regexp.MustCompile(`^[\s|:\-]*-[\s|:\-]*$`)
)

// verbatimBlocks are multi-line regions copied up to and including the line
// that contains the closing text.
var verbatimBlocks = []struct {
	open  *regexp.Regexp
	close string
}{
	{regexp.MustCompile(`^\s*<!--`), "-->"},
	{regexp.MustCompile(`(?i)^\s*<pre\b`), "</pre>"},
	{regexp.MustCompile(`(?i)^\s*<script\b`), "</script>"},
	{regexp.MustCompile(`(?i)^\s*<style\b`), "</style>"},
	{regexp.MustCompile(`^\s*\{\{[<%]\s*highlight\b`), "/highlight"},
	{regexp.MustCompile(`^\s*\$\$`), "$$"},
}

// splitter separates translatable texts from the literals around them:
// literals[i] comes before texts[i], and literal holds what follows the last.
type splitter struct {
	lines    []string
	literals []string
	texts    []string
	literal  strings.Builder
}

func (s *splitter) refs() map[string]bool {
	refs := make(map[string]bool)
	for _, line := range s.lines {
		if m := linkDefRe.FindStringSubmatch(unquote(line)); m != nil {
			refs[refID(m[1])] = true
		}
	}
	return refs
}

func (s *splitter) copy(text string) { s.literal.WriteString(text) }

func (s *splitter) text(text string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		s.copy(text)
		return
	}
	start := strings.Index(text, trimmed)
	s.copy(text[:start])
	s.literals = append(s.literals, s.literal.String())
	s.texts = append(s.texts, trimmed)
	s.literal.Reset()
	s.copy(text[start+len(trimmed):])
}

func (s *splitter) run() {
	// listIndent is where the text of the current list item starts.
	listIndent, inTable, afterBlank := 0, false, true
	for i := 0; i < len(s.lines); {
		if i > 0 {
			s.copy("\n")
		}
		line := s.lines[i]
		blank := strings.TrimSpace(line) == ""
		indent := indentWidth(line)
		indentedCode := !blank && afterBlank && indent >= listIndent+4

		if end := s.verbatimEnd(i); end > i {
			s.copy(strings.Join(s.lines[i:end], "\n"))
			i, inTable, afterBlank = end, false, false
			continue
		}

		isRow := !blank && !indentedCode && (s.isTableRow(i) || inTable && strings.Contains(line, "|"))
		switch {
		case blank, indentedCode, s.isLiteral(i):
			s.copy(line)
			i++
		case isRow:
			s.tableRow(line)
			i++
		default:
			i = s.paragraph(i)
		}

		if marker := listRe.FindString(line); marker != "" && !indentedCode {
			listIndent = indentWidth(marker) + len(strings.TrimSpace(marker)) + 1
		} else if !blank && indent == 0 {
			listIndent = 0
		}
		inTable = isRow || inTable && !blank && tableRuleRe.MatchString(line)
		// Indented code may contain blank lines and spans several lines.
		afterBlank = blank || indentedCode
	}
}

func indentWidth(line string) int {
	width := 0
	for _, r := range line {
		switch r {
		case ' ':
			width++
		case '\t':
			width += 4
		default:
			return width
		}
	}
	return width
}

// verbatimEnd returns the line after a verbatim block starting at i, or i.
func (s *splitter) verbatimEnd(i int) int {
	first := unquote(s.lines[i])
	if fence := structure.FenceMarker(s.lines[i]); fence != "" {
		for end := i + 1; end < len(s.lines); end++ {
			if structure.ClosesFence(s.lines[end], fence) {
				return end + 1
			}
		}
		return len(s.lines)
	}
	for _, block := range verbatimBlocks {
		loc := block.open.FindStringIndex(first)
		if loc == nil {
			continue
		}
		if at := strings.Index(strings.ToLower(first[loc[1]:]), block.close); at >= 0 {
			if strings.TrimSpace(first[loc[1]+at+len(block.close):]) != "" {
				return i
			}
			return i + 1
		}
		for end := i + 1; end < len(s.lines); end++ {
			if strings.Contains(strings.ToLower(s.lines[end]), block.close) {
				return end + 1
			}
		}
	}
	return i
}

func unquote(line string) string { return line[len(quoteRe.FindString(line)):] }

func (s *splitter) isLiteral(i int) bool {
	line := unquote(s.lines[i])
	return ruleRe.MatchString(line) || linkDefRe.MatchString(line) || htmlLineRe.MatchString(line) ||
		shortcodeRe.MatchString(line) || strings.Contains(line, "|") && tableRuleRe.MatchString(line)
}

func (s *splitter) isTableRow(i int) bool {
	if strings.HasPrefix(strings.TrimSpace(unquote(s.lines[i])), "|") {
		return true
	}
	return strings.Contains(s.lines[i], "|") && i+1 < len(s.lines) &&
		strings.Contains(s.lines[i+1], "|") && tableRuleRe.MatchString(unquote(s.lines[i+1]))
}

func (s *splitter) tableRow(line string) {
	rest := unquote(line)
	s.copy(line[:len(line)-len(rest)])
	start := 0
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case '\\':
			i++
		case '`':
			if n := codeSpanLen(rest[i:]); n > 0 {
				i += n - 1
			}
		case '|':
			s.text(rest[start:i])
			s.copy("|")
			start = i + 1
		}
	}
	s.text(rest[start:])
}

// paragraph emits the text starting at line i, joining wrapped lines so that a
// sentence is translated as a whole, and returns the next line to process.
func (s *splitter) paragraph(i int) int {
	line := s.lines[i]
	prefix := prefixRe.FindString(line)
	s.copy(prefix)
	text, hardBreak := cutHardBreak(line[len(prefix):])

	single := strings.ContainsAny(prefix, "#>")
	for i++; !single && hardBreak == "" && i < len(s.lines) && s.continues(i); i++ {
		next, br := cutHardBreak(strings.TrimLeft(s.lines[i], " \t"))
		text = joinLines(strings.TrimRight(text, " \t"), next)
		hardBreak = br
	}

	s.text(text)
	s.copy(hardBreak)
	return i
}

func (s *splitter) continues(i int) bool {
	line := s.lines[i]
	return strings.TrimSpace(line) != "" && strings.TrimSpace(prefixRe.FindString(line)) == "" &&
		!s.isLiteral(i) && !s.isTableRow(i) && s.verbatimEnd(i) == i
}

func cutHardBreak(text string) (string, string) {
	if strings.HasSuffix(text, "\\") && !strings.HasSuffix(text, "\\\\") {
		return text[:len(text)-1], "\\"
	}
	if trimmed := strings.TrimRight(text, " "); len(text)-len(trimmed) >= 2 {
		return trimmed, text[len(trimmed):]
	}
	return text, ""
}

func joinLines(a, b string) string {
	last, first := []rune(a), []rune(b)
	if len(last) > 0 && len(first) > 0 && isWide(last[len(last)-1]) && isWide(first[0]) {
		return a + b
	}
	return a + " " + b
}

// isWide also covers CJK punctuation and full-width forms.
func isWide(r rune) bool {
	return structure.IsCJK(r) || r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFFEF
}

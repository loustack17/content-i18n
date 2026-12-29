package translator

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode"

	"github.com/loustack17/content-i18n/internal/structure"
)

// fragment is one text in provider markup, with what is needed to turn the
// translated markup back into Markdown.
type fragment struct {
	source     string
	markup     string
	translated string
	hasLetters bool
	tokens     []token
	// refs holds the identifiers of the document's link reference definitions.
	refs map[string]bool
}

// token is the Markdown behind a tag. A span has no close.
type token struct {
	tag         string
	open, close string
}

var (
	inlineHTMLRe = regexp.MustCompile(`^(?:<!--.*?-->|</?[a-zA-Z][^<>]*>)`)
	attributesRe = regexp.MustCompile(`^\{[#.][^{}]*\}`)
	escaper      = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)

func encode(text string, refs map[string]bool) *fragment {
	f := &fragment{source: text, refs: refs}
	f.markup = f.encodeInline(text)
	return f
}

func (f *fragment) encodeInline(text string) string {
	var b strings.Builder
	for i := 0; i < len(text); {
		rest := text[i:]

		if n := protectedLen(rest); n > 0 {
			fmt.Fprintf(&b, `<span translate="no" id="%d">%s</span>`, len(f.tokens), escaper.Replace(rest[:n]))
			f.tokens = append(f.tokens, token{tag: "span", open: rest[:n]})
			i += n
			continue
		}

		if label, end := f.linkAt(rest); end > 0 {
			f.paired(&b, "a", "[", label, linkTarget(rest[:end], label))
			i += end
			continue
		}
		if rest[0] == '!' {
			if label, end := f.linkAt(rest[1:]); end > 0 {
				f.paired(&b, "i", "![", label, linkTarget(rest[1:end+1], label))
				i += end + 1
				continue
			}
		}

		if strings.HasPrefix(rest, "**") {
			if n := strings.Index(rest[2:], "**"); n > 0 && rest[2] != ' ' {
				f.paired(&b, "b", "**", rest[2:2+n], "**")
				i += n + 4
				continue
			}
		}

		n := 1
		if rest[0] == '\\' && len(rest) > 1 {
			n = 2
		}
		for n < len(rest) && !strings.ContainsRune("\\`![<{*h", rune(rest[n])) {
			n++
		}
		if strings.IndexFunc(rest[:n], unicode.IsLetter) >= 0 {
			f.hasLetters = true
		}
		b.WriteString(escaper.Replace(rest[:n]))
		i += n
	}
	return b.String()
}

func (f *fragment) paired(b *strings.Builder, tag, open, inner, close string) {
	id := len(f.tokens)
	f.tokens = append(f.tokens, token{tag: tag, open: open, close: close})
	fmt.Fprintf(b, `<%s id="%d">%s</%s>`, tag, id, f.encodeInline(inner), tag)
}

// protectedLen returns the length of the untranslatable Markdown at the start
// of text, or 0.
func protectedLen(text string) int {
	switch {
	case text[0] == '`':
		return codeSpanLen(text)
	case strings.HasPrefix(text, "!["):
		if label, end := linkAt(text[1:]); end > 0 && strings.IndexFunc(label, unicode.IsLetter) < 0 {
			return end + 1
		}
	case strings.HasPrefix(text, "[^"):
		return strings.IndexByte(text, ']') + 1
	case text[0] == '<':
		return len(inlineHTMLRe.FindString(text))
	case strings.HasPrefix(text, "{{"):
		if end := strings.Index(text, "}}"); end > 0 {
			return end + 2
		}
	case text[0] == '{':
		return len(attributesRe.FindString(text))
	case text[0] == 'h':
		return structure.URLLen(text)
	}
	return 0
}

// codeSpanLen returns the length of the code span at the start of text, or 0.
func codeSpanLen(text string) int {
	ticks := len(text) - len(strings.TrimLeft(text, "`"))
	for i := ticks; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		run := len(text[i:]) - len(strings.TrimLeft(text[i:], "`"))
		i += run
		if run == ticks {
			return i
		}
	}
	return 0
}

// linkAt parses [label](target) or [label][ref] at the start of text and
// returns the label and the total length, or 0.
func linkAt(text string) (string, int) {
	labelEnd := bracketLen(text, '[', ']')
	if labelEnd == 0 {
		return "", 0
	}
	targetEnd := bracketLen(text[labelEnd:], '(', ')')
	if targetEnd == 0 {
		targetEnd = bracketLen(text[labelEnd:], '[', ']')
	}
	if targetEnd == 0 {
		return "", 0
	}
	return text[1 : labelEnd-1], labelEnd + targetEnd
}

// linkAt also accepts [label] alone when the document defines that reference.
func (f *fragment) linkAt(text string) (string, int) {
	if label, end := linkAt(text); end > 0 {
		return label, end
	}
	if n := bracketLen(text, '[', ']'); n > 2 && f.refs[refID(text[1:n-1])] {
		return text[1 : n-1], n
	}
	return "", 0
}

// linkTarget returns what follows the label. [label][] and [label] refer to a
// definition by their label, so the original label is spelled out.
func linkTarget(link, label string) string {
	target := link[len(label)+1:]
	if target == "]" || target == "][]" {
		return "][" + label + "]"
	}
	return target
}

func refID(label string) string {
	return strings.ToLower(strings.Join(strings.Fields(label), " "))
}

func bracketLen(text string, open, close byte) int {
	if text == "" || text[0] != open {
		return 0
	}
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '`':
			if n := codeSpanLen(text[i:]); n > 0 {
				i += n - 1
			}
		case open:
			depth++
		case close:
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return 0
}

var (
	tagRe       = regexp.MustCompile(`<(/?)([a-zA-Z]+)([^<>]*)>`)
	tagIDRe     = regexp.MustCompile(`\bid\s*=\s*["']?(\d+)`)
	lineBreakRe = regexp.MustCompile(`\s*\n\s*`)
)

// decode turns translated markup back into Markdown. Protected spans come from
// the source, never from the provider. A lost bold tag is tolerated; a lost or
// repeated span or link is an error.
func (f *fragment) decode(markup string) (string, error) {
	fail := func(reason string) (string, error) {
		return "", fmt.Errorf("%s in translation of %q", reason, truncate(f.source, 60))
	}

	var b strings.Builder
	var stack []token
	used := make([]int, len(f.tokens))
	for rest := markup; rest != ""; {
		loc := tagRe.FindStringSubmatchIndex(rest)
		if loc == nil {
			b.WriteString(html.UnescapeString(rest))
			break
		}
		b.WriteString(html.UnescapeString(rest[:loc[0]]))
		closing, name, attrs := loc[2] != loc[3], strings.ToLower(rest[loc[4]:loc[5]]), rest[loc[6]:loc[7]]
		rest = rest[loc[1]:]

		if closing {
			if len(stack) == 0 || stack[len(stack)-1].tag != name {
				return fail("unbalanced </" + name + ">")
			}
			b.WriteString(stack[len(stack)-1].close)
			stack = stack[:len(stack)-1]
			continue
		}

		id := -1
		if m := tagIDRe.FindStringSubmatch(attrs); m != nil {
			fmt.Sscan(m[1], &id)
		}
		if id < 0 || id >= len(f.tokens) || f.tokens[id].tag != name {
			return fail("unexpected <" + name + ">")
		}
		used[id]++
		b.WriteString(f.tokens[id].open)
		switch {
		case name != "span":
			stack = append(stack, f.tokens[id])
		case !strings.HasSuffix(attrs, "/"):
			end := strings.Index(rest, "</span>")
			if end < 0 {
				return fail("unclosed <span>")
			}
			rest = rest[end+len("</span>"):]
		}
	}

	if len(stack) > 0 {
		return fail("unclosed <" + stack[0].tag + ">")
	}
	for id, n := range used {
		if n != 1 && f.tokens[id].tag != "b" {
			return fail(fmt.Sprintf("%q appears %d times instead of once", truncate(f.tokens[id].open+f.tokens[id].close, 60), n))
		}
	}

	out := strings.TrimSpace(lineBreakRe.ReplaceAllString(b.String(), " "))
	if out == "" {
		return fail("empty text")
	}
	return out, nil
}

func truncate(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}

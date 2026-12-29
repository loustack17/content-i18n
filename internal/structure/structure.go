package structure

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
)

type StructureFingerprint struct {
	HeadingCount       int `json:"heading_count"`
	H2Count            int `json:"h2_count"`
	H3Count            int `json:"h3_count"`
	H4Count            int `json:"h4_count"`
	OrderedListCount   int `json:"ordered_list_count"`
	UnorderedListCount int `json:"unordered_list_count"`
	TableCount         int `json:"table_count"`
	ParagraphCount     int `json:"paragraph_count"`
	BlockquoteCount    int `json:"blockquote_count"`
	CodeBlockCount     int `json:"code_block_count"`
}

type FingerprintResult struct {
	Fingerprint StructureFingerprint
	Hash        string
}

var (
	H2Re      = regexp.MustCompile(`(?m)^## `)
	H3Re      = regexp.MustCompile(`(?m)^### `)
	H4Re      = regexp.MustCompile(`(?m)^#### `)
	OLRe      = regexp.MustCompile(`(?m)^\d+\.\s`)
	ULRe      = regexp.MustCompile(`(?m)^[-*+]\s`)
	TableRe   = regexp.MustCompile(`(?m)^\|`)
	BQRe      = regexp.MustCompile(`(?m)^> `)
	FenceRe   = regexp.MustCompile("(?m)^```")
	headingRe = regexp.MustCompile(`(?m)^(#{1,6})\s+(.*)`)
)

func ExtractBody(markdown string) string {
	if !strings.HasPrefix(markdown, "---\n") {
		return markdown
	}
	rest := markdown[4:]
	if endIdx := strings.Index(rest, "\n---\n"); endIdx >= 0 {
		return rest[endIdx+5:]
	}
	return markdown
}

var (
	inlineCodeRe = regexp.MustCompile("`[^`\n]*`")
	urlRe        = regexp.MustCompile("https?://[^\\s)\\]\"<>`，。、；：！？（）「」『』《》【】]+")
)

// URLs returns the URLs in text, without the punctuation that follows them.
func URLs(text string) []string {
	urls := urlRe.FindAllString(text, -1)
	for i, u := range urls {
		urls[i] = strings.TrimRight(u, ".,;:!?*")
	}
	return urls
}

// URLLen returns the length of the URL at the start of text, or 0.
func URLLen(text string) int {
	if loc := urlRe.FindStringIndex(text); loc != nil && loc[0] == 0 {
		return len(strings.TrimRight(text[:loc[1]], ".,;:!?*"))
	}
	return 0
}

var (
	// The quote and list markers a fence can follow.
	containerRe = regexp.MustCompile(`^\s*(?:(?:>|[-*+]\s|\d+[.)]\s)\s*)*`)
	quoteRe     = regexp.MustCompile(`^\s*(?:>\s*)*`)
)

// FenceMarker returns the marker of a line that opens a code fence, or "".
func FenceMarker(line string) string {
	line = line[len(containerRe.FindString(line)):]
	for _, char := range []string{"`", "~"} {
		n := len(line) - len(strings.TrimLeft(line, char))
		if n >= 3 && !strings.Contains(line[n:], "`") {
			return line[:n]
		}
	}
	return ""
}

// ClosesFence reports whether a line closes the fence opened by marker.
func ClosesFence(line, marker string) bool {
	line = strings.TrimSpace(line[len(quoteRe.FindString(line)):])
	return strings.HasPrefix(line, marker) && strings.Trim(line, marker[:1]) == ""
}

// Prose removes everything that is copied verbatim: code blocks, inline code,
// and URLs.
func Prose(markdown string) string {
	text := inlineCodeRe.ReplaceAllString(StripFences(markdown), " ")
	return urlRe.ReplaceAllString(text, " ")
}

// IsCJK reports whether r is a Han, kana, or Hangul character.
func IsCJK(r rune) bool {
	return r >= 0x4E00 && r <= 0x9FFF ||
		r >= 0x3400 && r <= 0x4DBF ||
		r >= 0x20000 && r <= 0x2A6DF ||
		r >= 0xF900 && r <= 0xFAFF ||
		r >= 0x2F800 && r <= 0x2FA1F ||
		r >= 0x3040 && r <= 0x30FF ||
		r >= 0xAC00 && r <= 0xD7AF
}

// CountWords returns the number of CJK characters and of space-separated words
// in other scripts.
func CountWords(text string) (cjk int, words int) {
	inWord := false
	for _, r := range text {
		switch {
		case IsCJK(r):
			cjk++
			inWord = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if !inWord {
				words++
			}
			inWord = true
		case unicode.IsSpace(r):
			inWord = false
		}
	}
	return cjk, words
}

// cjkWordWeight is roughly how many English words one CJK character carries.
const cjkWordWeight = 0.6

// WordEstimate returns a length in English-word equivalents, so that texts in
// different scripts can be compared.
func WordEstimate(text string) int {
	cjk, words := CountWords(text)
	return words + int(math.Round(float64(cjk)*cjkWordWeight))
}

func CountParagraphs(body string) int {
	lines := strings.Split(body, "\n")
	count := 0
	inBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if inBlock {
				count++
				inBlock = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "|") || strings.HasPrefix(trimmed, ">") {
			if inBlock {
				count++
				inBlock = false
			}
			continue
		}
		inBlock = true
	}
	if inBlock {
		count++
	}
	return count
}

func ComputeFingerprint(markdown string) FingerprintResult {
	codeBlocks := len(FenceRe.FindAllString(markdown, -1)) / 2
	markdown = StripFences(markdown)
	body := ExtractBody(markdown)
	count := func(re *regexp.Regexp, text string) int { return len(re.FindAllString(text, -1)) }

	h2, h3, h4 := count(H2Re, markdown), count(H3Re, markdown), count(H4Re, markdown)
	fp := StructureFingerprint{
		HeadingCount:       h2 + h3 + h4,
		H2Count:            h2,
		H3Count:            h3,
		H4Count:            h4,
		OrderedListCount:   count(OLRe, body),
		UnorderedListCount: count(ULRe, body),
		TableCount:         count(TableRe, body),
		ParagraphCount:     CountParagraphs(body),
		BlockquoteCount:    count(BQRe, body),
		CodeBlockCount:     codeBlocks,
	}

	data, err := json.Marshal(fp)
	if err != nil {
		panic(fmt.Sprintf("marshal fingerprint: %v", err))
	}
	h := sha256.Sum256(data)
	return FingerprintResult{Fingerprint: fp, Hash: fmt.Sprintf("%x", h[:8])}
}

func ExtractHeadings(markdown string) []string {
	matches := headingRe.FindAllStringSubmatch(StripFences(markdown), -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, strings.TrimSpace(m[1]+" "+m[2]))
	}
	return out
}

func NormalizeHeadingText(heading string) string {
	parts := strings.SplitN(heading, " ", 2)
	if len(parts) < 2 {
		return heading
	}
	return strings.ToLower(strings.TrimSpace(parts[1]))
}

// CountTableColumns returns the column count of each table that has one in its
// first row.
func CountTableColumns(body string) []int {
	var cols []int
	inTable := false
	for _, line := range strings.Split(body, "\n") {
		row := strings.TrimSpace(line)
		isRow := strings.HasPrefix(row, "|")
		// A first row that is a delimiter, other than "|---|", is not counted.
		if isRow && !inTable && (row == "|---|" || !strings.Contains(row, "---")) {
			if n := strings.Count(row, "|") - 1; n > 0 {
				cols = append(cols, n)
			}
		}
		inTable = isRow
	}
	return cols
}

func UniqueStrings(items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

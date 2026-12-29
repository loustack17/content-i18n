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
	HeadingRe = regexp.MustCompile(`(?m)^(#{1,6})\s+(.*)`)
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

// StripFences removes fenced code blocks.
func StripFences(markdown string) string {
	var out []string
	fence := ""
	for _, line := range strings.Split(markdown, "\n") {
		if fence != "" {
			if ClosesFence(line, fence) {
				fence = ""
			}
			continue
		}
		if fence = FenceMarker(line); fence == "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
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

	fp := StructureFingerprint{
		HeadingCount:       len(H2Re.FindAllString(markdown, -1)) + len(H3Re.FindAllString(markdown, -1)) + len(H4Re.FindAllString(markdown, -1)),
		H2Count:            len(H2Re.FindAllString(markdown, -1)),
		H3Count:            len(H3Re.FindAllString(markdown, -1)),
		H4Count:            len(H4Re.FindAllString(markdown, -1)),
		OrderedListCount:   len(OLRe.FindAllString(body, -1)),
		UnorderedListCount: len(ULRe.FindAllString(body, -1)),
		TableCount:         len(TableRe.FindAllString(body, -1)),
		ParagraphCount:     CountParagraphs(body),
		BlockquoteCount:    len(BQRe.FindAllString(body, -1)),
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
	matches := HeadingRe.FindAllStringSubmatch(StripFences(markdown), -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) >= 3 {
			out = append(out, strings.TrimSpace(m[1]+" "+m[2]))
		}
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

func CountTableColumns(body string) []int {
	var cols []int
	var currentTableLines []string
	inTable := false

	lines := strings.Split(body, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "|") {
			if !inTable {
				currentTableLines = []string{}
				inTable = true
			}
			currentTableLines = append(currentTableLines, trimmed)
		} else {
			if inTable && len(currentTableLines) > 0 {
				firstRow := currentTableLines[0]
				if firstRow == "|---|" || !strings.Contains(firstRow, "---") {
					cellCount := strings.Count(firstRow, "|") - 1
					if cellCount > 0 {
						cols = append(cols, cellCount)
					}
				}
			}
			inTable = false
			currentTableLines = nil
		}
	}
	if inTable && len(currentTableLines) > 0 {
		firstRow := currentTableLines[0]
		if firstRow == "|---|" || !strings.Contains(firstRow, "---") {
			cellCount := strings.Count(firstRow, "|") - 1
			if cellCount > 0 {
				cols = append(cols, cellCount)
			}
		}
	}
	return cols
}

func CheckOmission(srcBody, tgtBody string) []Violation {
	srcWords := WordEstimate(Prose(srcBody))
	tgtWords := WordEstimate(Prose(tgtBody))
	if srcWords == 0 {
		return nil
	}
	ratio := float64(tgtWords) / float64(srcWords)
	if ratio < 0.5 {
		return []Violation{{
			Field:        "omission",
			Section:      "body",
			Message:      fmt.Sprintf("target has %d%% of estimated source length (%d vs %d words)", int(ratio*100), tgtWords, srcWords),
			SuggestedFix: "check for missing sections, examples, or explanatory text",
		}}
	}
	return nil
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

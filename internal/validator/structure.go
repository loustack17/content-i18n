package validator

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/loustack17/content-i18n/internal/structure"
)

const (
	headingFix = "preserve heading hierarchy from source"
	listFix    = "preserve list structure from source"
)

func structureViolation(section, message, fix string) []Violation {
	return []Violation{{Field: "structure", Section: section, Message: message, SuggestedFix: fix}}
}

// sameCount requires the target to have as many of something as the source.
func sameCount(section, noun, fix string, count func(page) int) check {
	return func(d *document) []Violation {
		source, target := count(d.source), count(d.target)
		if source == target {
			return nil
		}
		return structureViolation(section, fmt.Sprintf("target has %d %s, source has %d", target, noun, source), fix)
	}
}

// textMatches ignores fenced code; bodyMatches does not.
func textMatches(re *regexp.Regexp) func(page) int {
	return func(p page) int { return len(re.FindAllString(p.text, -1)) }
}

func bodyMatches(re *regexp.Regexp) func(page) int {
	return func(p page) int { return len(re.FindAllString(p.body, -1)) }
}

func countFences(p page) int { return len(structure.FenceRe.FindAllString(p.raw, -1)) / 2 }

func checkParagraphs(d *document) []Violation {
	violations := sameCount("paragraphs", "paragraphs", "preserve paragraph count from source; do not merge or split paragraphs",
		func(p page) int { return structure.CountParagraphs(p.body) })(d)
	for i := range violations {
		violations[i].Advisory = true
	}
	return violations
}

func checkTableColumns(d *document) []Violation {
	source := structure.CountTableColumns(d.source.body)
	target := structure.CountTableColumns(d.target.body)
	if len(source) != len(target) {
		return nil
	}
	for i := range source {
		if source[i] != target[i] {
			return structureViolation("tables", fmt.Sprintf("table %d has %d columns in target, %d in source", i+1, target[i], source[i]), "preserve table column count from source")
		}
	}
	return nil
}

func checkHeadingSequence(d *document) []Violation {
	return checkHeadingOrder(structure.ExtractHeadings(d.source.raw), structure.ExtractHeadings(d.target.raw))
}

// checkHeadingOrder compares the words that survive translation, such as product
// names. A heading is misplaced when it shares more of them with another target
// heading than with its own. Reordering always misplaces at least two.
func checkHeadingOrder(source, target []string) []Violation {
	if len(source) != len(target) {
		return nil
	}
	targetWords := make([]map[string]bool, len(target))
	for i, heading := range target {
		targetWords[i] = make(map[string]bool)
		for _, w := range meaningfulHeadingWords(heading) {
			targetWords[i][w] = true
		}
	}

	var misplaced []int
	for i, heading := range source {
		words := meaningfulHeadingWords(heading)
		own := sharedWords(words, targetWords[i])
		if slices.ContainsFunc(targetWords, func(other map[string]bool) bool { return sharedWords(words, other) > own }) {
			misplaced = append(misplaced, i)
		}
	}
	if len(misplaced) < 2 {
		return nil
	}
	i := misplaced[0]
	return structureViolation("headings", fmt.Sprintf("heading order mismatch at position %d: source has %q, target has %q", i+1, source[i], target[i]), "preserve section order from source")
}

func sharedWords(words []string, set map[string]bool) int {
	shared := 0
	for _, w := range words {
		if set[w] {
			shared++
		}
	}
	return shared
}

var headingCodeRe = regexp.MustCompile("`[^`]*`")

// meaningfulHeadingWords drops inline code and punctuation.
func meaningfulHeadingWords(heading string) []string {
	text := headingCodeRe.ReplaceAllString(structure.NormalizeHeadingText(heading), " ")
	return slices.DeleteFunc(strings.Fields(text), func(word string) bool {
		return strings.IndexFunc(word, func(r rune) bool { return !unicode.IsPunct(r) && !unicode.IsSymbol(r) }) < 0
	})
}

func checkOmission(d *document) []Violation {
	source := structure.WordEstimate(structure.Prose(d.source.body))
	target := structure.WordEstimate(structure.Prose(d.target.body))
	if source == 0 {
		return nil
	}
	ratio := float64(target) / float64(source)
	if ratio >= 0.5 {
		return nil
	}
	return []Violation{{
		Field:        "omission",
		Section:      "body",
		Message:      fmt.Sprintf("target has %d%% of estimated source length (%d vs %d words)", int(ratio*100), target, source),
		SuggestedFix: "check for missing sections, examples, or explanatory text",
	}}
}

package validator

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

type glossaryTerm struct {
	Source string `yaml:"source"`
	Target string `yaml:"target"`
}

// loadGlossary reads YAML, or "source|target" lines for any other extension.
func loadGlossary(path string) ([]glossaryTerm, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml") {
		var file struct {
			Terms []glossaryTerm `yaml:"terms"`
		}
		if err := yaml.Unmarshal(data, &file); err != nil {
			return nil, fmt.Errorf("parse glossary YAML: %w", err)
		}
		return file.Terms, nil
	}

	var terms []glossaryTerm
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if source, target, ok := strings.Cut(line, "|"); ok {
			terms = append(terms, glossaryTerm{Source: strings.TrimSpace(source), Target: strings.TrimSpace(target)})
		}
	}
	return terms, nil
}

func checkGlossary(d *document) []Violation {
	target := strings.ToLower(d.target.raw)
	var violations []Violation
	for _, term := range d.glossary {
		if strings.Contains(d.source.raw, term.Source) && !strings.Contains(target, strings.ToLower(term.Target)) {
			violations = append(violations, Violation{Field: "glossary", Section: "body", Message: fmt.Sprintf("glossary term %q -> %q not found in target", term.Source, term.Target), SuggestedFix: "check that the term is translated consistently", Advisory: true})
		}
	}
	return violations
}

func checkBannedWords(d *document) []Violation {
	target := strings.ToLower(d.target.raw)
	var violations []Violation
	for _, banned := range d.opts.BannedWords {
		if strings.Contains(target, strings.ToLower(banned)) {
			violations = append(violations, Violation{Field: "style", Section: "body", Message: fmt.Sprintf("banned wording %q found in target", banned), SuggestedFix: "replace with approved terminology"})
		}
	}
	return violations
}

func toneViolation(section, message, fix string) Violation {
	return Violation{Field: "tone", Section: section, Message: message, SuggestedFix: fix, Advisory: true}
}

var abstractOpenerRe = regexp.MustCompile(`(?m)^(?:The|This|These|Those|A|An)\s+\w+\s+(?:is|are|was|were|has|have)\b`)

func checkAbstractOpeners(d *document) []Violation {
	threshold := d.opts.ToneChecks.AbstractOpenerThreshold
	if threshold <= 0 {
		return nil
	}
	count := len(abstractOpenerRe.FindAllString(d.target.doc.Body, -1))
	if count <= threshold {
		return nil
	}
	return []Violation{toneViolation("body", fmt.Sprintf("%d repeated abstract openers (e.g. 'The ... is ...') exceed threshold %d", count, threshold), "vary sentence openers; use active voice or concrete subjects")}
}

// checkAbstractTerms reports the first overused term that the glossary does not ask for.
func checkAbstractTerms(d *document) []Violation {
	approved := make(map[string]bool)
	for _, t := range d.glossary {
		approved[strings.ToLower(t.Target)] = true
	}

	body := strings.ToLower(d.target.doc.Body)
	for _, term := range d.opts.ToneChecks.AbstractTerms {
		lower := strings.ToLower(term)
		if count := strings.Count(body, lower); count > 2 && !approved[lower] {
			return []Violation{toneViolation("body", fmt.Sprintf("abstract term %q appears %d times; prefer concrete glossary terms", term, count), "replace with concrete terminology or approved glossary equivalent")}
		}
	}
	return nil
}

var headingRe = regexp.MustCompile(`(?m)^#{1,6}\s+(.*)`)

func checkHeadingPhrasing(d *document) []Violation {
	prefixes := d.opts.ToneChecks.HeadingDocLikePrefixes
	if len(prefixes) == 0 {
		return nil
	}
	var violations []Violation
	for _, match := range headingRe.FindAllStringSubmatch(d.target.doc.Body, -1) {
		heading := strings.TrimSpace(match[1])
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(heading), prefix) {
				violations = append(violations, toneViolation("heading", fmt.Sprintf("heading %q uses doc-like prefix %q", heading, prefix), "use blog-style action/outcome headings instead of documentation labels"))
			}
		}
	}
	return violations
}

func checkTitleCase(d *document) []Violation {
	if !isEnglish(d.targetLang) || isTitleCapitalized(d.target.doc.Metadata.Title) {
		return nil
	}
	return []Violation{{Field: "title", Section: "header", Message: "title does not use natural English capitalization", SuggestedFix: "use title case for English titles", Advisory: true}}
}

// isTitleCapitalized allows short words after the first to be lower case.
func isTitleCapitalized(title string) bool {
	for i, word := range strings.Fields(title) {
		if (i == 0 || len(word) > 3) && !unicode.IsUpper([]rune(word)[0]) {
			return false
		}
	}
	return true
}

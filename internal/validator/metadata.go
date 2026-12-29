package validator

import "strings"

func headerViolation(field, message, fix string) []Violation {
	return []Violation{{Field: field, Section: "header", Message: message, SuggestedFix: fix}}
}

func checkFrontmatterPresent(d *document) []Violation {
	if strings.HasPrefix(strings.TrimSpace(d.target.raw), "---") {
		return nil
	}
	return headerViolation("frontmatter", "target missing frontmatter", "add YAML frontmatter block")
}

func checkTitle(d *document) []Violation {
	if d.target.doc.Metadata.Title != "" {
		return nil
	}
	return headerViolation("title", "target title missing", "add title to frontmatter")
}

func checkDraft(d *document) []Violation {
	if meta := d.target.doc.Metadata; meta.Draft || meta.Reviewed {
		return nil
	}
	return headerViolation("draft", "draft should be true until reviewed", "set draft: true")
}

func checkLanguageMetadata(d *document) []Violation {
	var violations []Violation
	if d.target.doc.Metadata.SourceLang == "" {
		violations = append(violations, headerViolation("language", "source language metadata missing", "add source_lang to frontmatter")...)
	}
	if d.target.doc.Metadata.TargetLang == "" {
		violations = append(violations, headerViolation("language", "target language metadata missing", "add target_lang to frontmatter")...)
	}
	return violations
}

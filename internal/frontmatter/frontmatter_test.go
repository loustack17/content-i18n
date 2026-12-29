package frontmatter

import (
	"testing"
)

func TestSplitNoFrontmatter(t *testing.T) {
	doc, err := Split("# Hello\n\nContent here")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc.Frontmatter != "" {
		t.Fatalf("expected empty frontmatter, got %q", doc.Frontmatter)
	}
	if doc.Body != "# Hello\n\nContent here" {
		t.Fatalf("unexpected body: %q", doc.Body)
	}
}

func TestSplitWithFrontmatter(t *testing.T) {
	input := "---\ntitle: Test\ndraft: true\n---\n# Hello"
	doc, err := Split(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc.Metadata.Title != "Test" {
		t.Fatalf("expected title=Test, got %q", doc.Metadata.Title)
	}
	if doc.Metadata.Draft != true {
		t.Fatalf("expected draft=true, got %v", doc.Metadata.Draft)
	}
	if doc.Body != "# Hello" {
		t.Fatalf("unexpected body: %q", doc.Body)
	}
}

func TestSplitMalformedFrontmatter(t *testing.T) {
	input := "---\ntitle: [invalid yaml\n---\n# Hello"
	_, err := Split(input)
	if err == nil {
		t.Fatal("expected error for malformed frontmatter")
	}
}

package structure

import (
	"testing"
)

func TestExtractCodeBlocks(t *testing.T) {
	body := "text\n```go\nfmt.Println(\"hi\")\n```\nmore text\n```python\nprint('hi')\n```\nend"
	blocks := ExtractCodeBlocks(body)
	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(blocks))
	}
}

func TestExtractCodeBlocks_None(t *testing.T) {
	blocks := ExtractCodeBlocks("no code here")
	if len(blocks) != 0 {
		t.Fatalf("expected 0 blocks, got %d", len(blocks))
	}
}

func TestExtractInlineCode(t *testing.T) {
	spans := ExtractInlineCode("use `foo` and `bar` here")
	if len(spans) != 2 {
		t.Fatalf("expected 2 spans, got %d", len(spans))
	}
	if spans[0] != "foo" || spans[1] != "bar" {
		t.Errorf("spans = %v, want [foo bar]", spans)
	}
}

func TestExtractInlineCode_None(t *testing.T) {
	spans := ExtractInlineCode("no inline code")
	if len(spans) != 0 {
		t.Fatalf("expected 0 spans, got %d", len(spans))
	}
}

package structure

import "strings"

// splitFences separates the lines outside fenced code from the closed code
// blocks. An unclosed block is in neither.
func splitFences(markdown string) (outside, blocks []string) {
	lines := strings.Split(markdown, "\n")
	fence, start := "", 0
	for i, line := range lines {
		switch {
		case fence == "":
			if fence = FenceMarker(line); fence == "" {
				outside = append(outside, line)
			} else {
				start = i
			}
		case ClosesFence(line, fence):
			blocks = append(blocks, strings.Join(lines[start:i+1], "\n"))
			fence = ""
		}
	}
	return outside, blocks
}

// StripFences removes fenced code blocks.
func StripFences(markdown string) string {
	outside, _ := splitFences(markdown)
	return strings.Join(outside, "\n")
}

// ExtractCodeBlocks returns the closed fenced code blocks, fences included.
func ExtractCodeBlocks(markdown string) []string {
	_, blocks := splitFences(markdown)
	return blocks
}

// ExtractInlineCode returns the contents of the inline code spans.
func ExtractInlineCode(body string) []string {
	var spans []string
	var inCode bool
	var span strings.Builder

	for i := 0; i < len(body); i++ {
		if body[i] == '`' && (i == 0 || body[i-1] != '\\') {
			if inCode {
				spans = append(spans, span.String())
				span.Reset()
			}
			inCode = !inCode
			continue
		}
		if inCode {
			span.WriteByte(body[i])
		}
	}

	return spans
}

package frontmatter

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Field is a top-level frontmatter key and its new value.
type Field struct {
	Key   string
	Value any
}

// TranslatedKeys are the frontmatter fields that hold prose.
var TranslatedKeys = []string{"title", "description", "summary", "keywords"}

// Update sets top-level keys in YAML frontmatter, keeping key order, comments,
// and the formatting of the other values.
func Update(fm string, fields []Field) (string, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(fm), &doc); err != nil {
		return "", fmt.Errorf("parse frontmatter: %w", err)
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	if len(doc.Content) > 0 {
		root = doc.Content[0]
	}
	if root.Kind != yaml.MappingNode {
		return "", fmt.Errorf("frontmatter is not a mapping")
	}

	for _, field := range fields {
		var value yaml.Node
		if err := value.Encode(field.Value); err != nil {
			return "", fmt.Errorf("encode %s: %w", field.Key, err)
		}
		if old := mappingValue(root, field.Key); old != nil {
			if value.Kind == old.Kind && value.Style == 0 {
				value.Style = old.Style &^ yaml.TaggedStyle
			}
			value.LineComment, value.FootComment = old.LineComment, old.FootComment
			*old = value
			continue
		}
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: field.Key}, &value)
	}

	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return "", fmt.Errorf("encode frontmatter: %w", err)
	}
	if err := enc.Close(); err != nil {
		return "", fmt.Errorf("encode frontmatter: %w", err)
	}
	return strings.TrimSpace(b.String()), nil
}

func mappingValue(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

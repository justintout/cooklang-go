package cooklang

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Metadata holds key-value recipe metadata.
type Metadata map[string]string

// Source represents structured recipe source metadata.
type Source struct {
	Name   string `json:"name,omitempty" yaml:"name,omitempty"`
	Author string `json:"author,omitempty" yaml:"author,omitempty"`
	URL    string `json:"url,omitempty" yaml:"url,omitempty"`
}

// Add inserts a key-value pair parsed from a "key: value" line.
func (m *Metadata) Add(input string) {
	k, v, _ := strings.Cut(strings.TrimSpace(input), ":")
	k = strings.TrimSpace(k)
	if k == "" {
		return
	}
	if *m == nil {
		*m = make(Metadata)
	}
	(*m)[k] = strings.TrimSpace(v)
}

// Get returns the string value for key.
func (m Metadata) Get(key string) string {
	return m[key]
}

// List returns the slice of values stored under key, splitting comma-separated
// entries produced by YAML sequences or inline comma lists.
func (m Metadata) List(key string) []string {
	raw, ok := m[key]
	if !ok || strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// Tags returns the recipe's tags as a slice of strings.
func (m Metadata) Tags() []string {
	return m.List("tags")
}

// Map returns all nested entries under prefix (such as "source") with the
// prefix and dot removed.
func (m Metadata) Map(prefix string) map[string]string {
	out := make(map[string]string)
	p := prefix + "."
	for k, v := range m {
		if sub, ok := strings.CutPrefix(k, p); ok {
			out[sub] = v
		}
	}
	return out
}

// Source returns the structured source metadata from "source.name",
// "source.author", "source.url", or a scalar "source" entry.
func (m Metadata) Source() Source {
	src := Source{
		Name:   m["source.name"],
		Author: m["source.author"],
		URL:    m["source.url"],
	}
	if src.Name == "" && src.URL == "" {
		if s, ok := m["source"]; ok {
			if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
				src.URL = s
			} else {
				src.Name = s
			}
		}
	}
	return src
}

// parseYAML decodes a YAML front matter block into m. Nested mappings are
// flattened with dotted keys and sequences are joined with ", ".
func (m *Metadata) parseYAML(raw string) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return fmt.Errorf("parse front matter: %w", err)
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return nil
	}
	root := derefAlias(doc.Content[0])
	switch root.Kind {
	case yaml.MappingNode:
		m.addMapping("", root, 0)
		return nil
	case yaml.ScalarNode:
		if root.Tag == "!!null" {
			return nil
		}
		// Cooklang canonical v7 tests include "key:value" with no space after
		// the colon, which strict YAML 1.2 reads as a single scalar.
		if strings.Contains(root.Value, ":") {
			m.Add(root.Value)
			return nil
		}
		return errors.New("parse front matter: expected YAML mapping")
	default:
		return errors.New("parse front matter: expected YAML mapping")
	}
}

func (m *Metadata) addMapping(prefix string, node *yaml.Node, depth int) {
	if depth > 16 {
		return
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode := derefAlias(node.Content[i])
		valNode := derefAlias(node.Content[i+1])
		k := strings.TrimSpace(keyNode.Value)
		if k == "" {
			continue
		}
		if prefix != "" {
			k = prefix + "." + k
		}
		if valNode.Kind == yaml.MappingNode {
			m.addMapping(k, valNode, depth+1)
			continue
		}
		if *m == nil {
			*m = make(Metadata)
		}
		(*m)[k] = formatYAMLValue(valNode, depth+1)
	}
}

func formatYAMLValue(node *yaml.Node, depth int) string {
	node = derefAlias(node)
	if node == nil || depth > 16 {
		return ""
	}
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag == "!!null" {
			return ""
		}
		return strings.TrimRight(node.Value, "\n")
	case yaml.SequenceNode:
		parts := make([]string, 0, len(node.Content))
		for _, child := range node.Content {
			parts = append(parts, formatYAMLValue(child, depth+1))
		}
		return strings.Join(parts, ", ")
	case yaml.MappingNode:
		parts := make([]string, 0, len(node.Content)/2)
		for i := 0; i+1 < len(node.Content); i += 2 {
			k := strings.TrimSpace(derefAlias(node.Content[i]).Value)
			v := formatYAMLValue(node.Content[i+1], depth+1)
			parts = append(parts, k+": "+v)
		}
		return strings.Join(parts, ", ")
	default:
		return ""
	}
}

func derefAlias(n *yaml.Node) *yaml.Node {
	for i := 0; i < 16 && n != nil && n.Kind == yaml.AliasNode && n.Alias != nil; i++ {
		n = n.Alias
	}
	return n
}

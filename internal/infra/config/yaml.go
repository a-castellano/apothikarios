package config

import (
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// YAMLError reports a configuration file that is not valid YAML (decision
// 0004). When it is returned, nothing else of the file was checked. Its
// message includes the line of the problem.
//
// This type was written by an AI agent (Claude).
type YAMLError struct {
	// Path is the path of the configuration file.
	Path string
	// Err is the error of the YAML parser, or the problem found while
	// turning the parsed document into values, both with the line.
	Err error
}

// Error returns the message of the error, with the path of the file and the
// problem.
//
// This function was written by an AI agent (Claude).
func (e *YAMLError) Error() string {
	return fmt.Sprintf("the configuration file %s is not valid YAML: %v", e.Path, e.Err)
}

// Unwrap returns the error of the YAML parser.
//
// This function was written by an AI agent (Claude).
func (e *YAMLError) Unwrap() error {
	return e.Err
}

// mergeTag is the tag of the merge key (<<) of YAML, which copies the keys
// of other maps into a map.
const mergeTag = "!!merge"

// decodeDocument parses a YAML document and turns it into the values that the
// schema validates: maps with string keys, lists and scalars. An empty
// document gives nil.
//
// Map keys keep the text the user wrote, whatever YAML would read them as,
// so that a resource named 2024 or 0x10 is validated and named as a string
// with that same text (decision 0004). Timestamps and binary scalars also
// keep their text, since the schema only knows strings, numbers, booleans and
// null. A key written twice in the same map is an error, as YAML requires
// (and as REQ-010 asks for any duplication).
//
// This function was written by an AI agent (Claude).
func decodeDocument(text []byte) (any, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(text, &document); err != nil {
		return nil, err
	}
	if document.Kind == 0 || len(document.Content) == 0 {
		return nil, nil
	}
	return nodeValue(document.Content[0])
}

// nodeValue turns a parsed YAML node into a value.
//
// This function was written by an AI agent (Claude).
func nodeValue(node *yaml.Node) (any, error) {
	switch node.Kind {
	case yaml.AliasNode:
		return nodeValue(node.Alias)
	case yaml.MappingNode:
		return mappingValue(node)
	case yaml.SequenceNode:
		values := make([]any, 0, len(node.Content))
		for _, item := range node.Content {
			value, err := nodeValue(item)
			if err != nil {
				return nil, err
			}
			values = append(values, value)
		}
		return values, nil
	case yaml.ScalarNode:
		return scalarValue(node)
	default:
		return nil, fmt.Errorf("line %d: unexpected YAML node", node.Line)
	}
}

// scalarValue turns a scalar node into a string, a number, a boolean or nil.
//
// This function was written by an AI agent (Claude).
func scalarValue(node *yaml.Node) (any, error) {
	switch node.ShortTag() {
	case "!!str", "!!timestamp", "!!binary":
		return node.Value, nil
	case "!!null":
		return nil, nil
	}
	var value any
	if err := node.Decode(&value); err != nil {
		return nil, fmt.Errorf("line %d: %w", node.Line, err)
	}
	return value, nil
}

// mappingValue turns a mapping node into a map with string keys. Merge keys
// (<<) copy the keys of the maps they name, and a key written in the map
// itself wins over a merged one.
//
// This function was written by an AI agent (Claude).
func mappingValue(node *yaml.Node) (map[string]any, error) {
	values := make(map[string]any, len(node.Content)/2)
	lines := make(map[string]int, len(node.Content)/2)
	var merged []map[string]any
	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode, err := mappingKey(node.Content[i])
		if err != nil {
			return nil, err
		}
		if keyNode.ShortTag() == mergeTag {
			maps, err := mergedMaps(node.Content[i+1])
			if err != nil {
				return nil, err
			}
			merged = append(merged, maps...)
			continue
		}
		key := keyNode.Value
		if line, found := lines[key]; found {
			return nil, fmt.Errorf("line %d: the key %q is already defined at line %d", keyNode.Line, key, line)
		}
		value, err := nodeValue(node.Content[i+1])
		if err != nil {
			return nil, err
		}
		values[key] = value
		lines[key] = keyNode.Line
	}
	addMerged(values, merged)
	return values, nil
}

// mappingKey returns the node of a key of a map, following an alias, and
// fails when the key is a map or a list, which the configuration never
// uses.
//
// This function was written by an AI agent (Claude).
func mappingKey(keyNode *yaml.Node) (*yaml.Node, error) {
	if keyNode.Kind == yaml.AliasNode {
		keyNode = keyNode.Alias
	}
	if keyNode.Kind != yaml.ScalarNode {
		return nil, fmt.Errorf("line %d: a key must be a single value, not a map or a list", keyNode.Line)
	}
	return keyNode, nil
}

// addMerged adds to a map the keys of the merged maps that it does not have
// yet. Earlier merged maps win over later ones.
//
// This function was written by an AI agent (Claude).
func addMerged(values map[string]any, merged []map[string]any) {
	for _, other := range merged {
		for key, value := range other {
			if _, found := values[key]; !found {
				values[key] = value
			}
		}
	}
}

// errMergeValue is the problem of a merge key whose value is not a map or a
// list of maps.
var errMergeValue = errors.New("the value of a merge key (<<) must be a map or a list of maps")

// mergedMaps returns the maps that a merge key copies: its value, when it is
// a map, or each item of its value, when it is a list of maps. Earlier maps
// of a list win over later ones, as YAML says.
//
// This function was written by an AI agent (Claude).
func mergedMaps(node *yaml.Node) ([]map[string]any, error) {
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	items := []*yaml.Node{node}
	if node.Kind == yaml.SequenceNode {
		items = node.Content
	}
	maps := make([]map[string]any, 0, len(items))
	for _, item := range items {
		value, err := nodeValue(item)
		if err != nil {
			return nil, err
		}
		values, isMap := value.(map[string]any)
		if !isMap {
			return nil, fmt.Errorf("line %d: %w", item.Line, errMergeValue)
		}
		maps = append(maps, values)
	}
	return maps, nil
}

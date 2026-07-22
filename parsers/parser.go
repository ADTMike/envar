package parsers

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Parser reads config data in a specific format and returns nested key-value pairs.
// Implementations should handle one format (e.g., JSON, YAML, dotenv) and register
// themselves via the Register function.
type Parser interface {
	// Name returns the parser's identifier (e.g., "json", "yaml").
	Name() string
	// Extensions returns the file extensions this parser handles (e.g., [".json"]).
	Extensions() []string
	// Parse reads raw file bytes and returns a nested key-value map.
	// Nested maps represent hierarchical structures (objects, sections).
	Parse(data []byte) (map[string]interface{}, error)
}

// registry maps file extensions to their corresponding parsers.
var registry = map[string]Parser{}

// Register adds a parser to the global registry for all its declared extensions.
// It is typically called in init() functions by each parser implementation.
func Register(p Parser) {
	for _, ext := range p.Extensions() {
		registry[ext] = p
	}
}

// ForFile returns the parser registered for the given file path's extension.
// It returns an error if no parser is registered for the extension.
func ForFile(filePath string) (Parser, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	if p, ok := registry[ext]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("unsupported file format: %s", ext)
}

// Flatten converts a nested map into a flat map with uppercase underscore-separated keys.
// For example, {"database": {"host": "localhost"}} becomes {"DATABASE_HOST": "localhost"}.
func Flatten(nested map[string]interface{}, prefix string) map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range nested {
		var fullKey string
		if prefix != "" {
			fullKey = prefix + "_" + strings.ToUpper(key)
		} else {
			fullKey = strings.ToUpper(key)
		}

		switch v := value.(type) {
		case map[string]interface{}:
			for k, val := range Flatten(v, fullKey) {
				result[k] = val
			}
		default:
			result[fullKey] = v
		}
	}
	return result
}

func init() {
	Register(&DotenvParser{})
	Register(&JSONParser{})
	Register(&YAMLParser{})
	Register(&TOMLParser{})
	Register(&INIParser{})
	Register(&XMLParser{})
}

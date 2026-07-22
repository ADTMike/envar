package parsers

import (
	"encoding/json"
	"fmt"
)

// JSONParser parses JSON configuration files. It unmarshals into a nested
// map[string]interface{} structure, supporting nested objects and arrays.
type JSONParser struct{}

func (p *JSONParser) Name() string     { return "json" }
func (p *JSONParser) Extensions() []string { return []string{".json"} }

func (p *JSONParser) Parse(data []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return result, nil
}

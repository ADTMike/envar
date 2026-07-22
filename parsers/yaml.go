package parsers

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// YAMLParser parses YAML configuration files. It supports nested objects,
// arrays, and the full YAML syntax. Handles both .yaml and .yml extensions.
type YAMLParser struct{}

func (p *YAMLParser) Name() string     { return "yaml" }
func (p *YAMLParser) Extensions() []string { return []string{".yaml", ".yml"} }

func (p *YAMLParser) Parse(data []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := yaml.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}
	return result, nil
}

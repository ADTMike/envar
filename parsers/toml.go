package parsers

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

// TOMLParser parses TOML configuration files. It supports sections which
// map to nested struct hierarchies in the binding process.
type TOMLParser struct{}

func (p *TOMLParser) Name() string     { return "toml" }
func (p *TOMLParser) Extensions() []string { return []string{".toml"} }

func (p *TOMLParser) Parse(data []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := toml.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse TOML: %w", err)
	}
	return result, nil
}

package parsers

import (
	"fmt"
	"strings"

	"gopkg.in/ini.v1"
)

// INIParser parses INI configuration files. Sections become nested maps,
// and keys in the DEFAULT section are promoted to the top level.
// Handles both .ini and .conf extensions.
type INIParser struct{}

func (p *INIParser) Name() string     { return "ini" }
func (p *INIParser) Extensions() []string { return []string{".ini", ".conf"} }

func (p *INIParser) Parse(data []byte) (map[string]interface{}, error) {
	f, err := ini.Load(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse INI: %w", err)
	}

	result := make(map[string]interface{})

	for _, section := range f.Sections() {
		sectionName := section.Name()
		if sectionName == "DEFAULT" {
			for _, key := range section.Keys() {
				result[strings.ToUpper(key.Name())] = key.String()
			}
			continue
		}
		sectionMap := make(map[string]interface{})
		for _, key := range section.Keys() {
			sectionMap[strings.ToUpper(key.Name())] = key.String()
		}
		result[strings.ToUpper(sectionName)] = sectionMap
	}

	return result, nil
}

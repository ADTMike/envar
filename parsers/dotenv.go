package parsers

import (
	"bufio"
	"fmt"
	"strings"
)

// DotenvParser parses .env files with KEY=VALUE format.
// Supports comments (#), quoted values (single and double), and blank lines.
type DotenvParser struct{}

func (p *DotenvParser) Name() string        { return "dotenv" }
func (p *DotenvParser) Extensions() []string { return []string{".env"} }

func (p *DotenvParser) Parse(data []byte) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if key == "" {
			continue
		}

		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}

		result[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading dotenv data: %w", err)
	}

	return result, nil
}

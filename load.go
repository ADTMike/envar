package envar

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
)

const maxExpandDepth = 10

var varPattern = regexp.MustCompile(`\${([^}]+)}`)

type loadResult struct {
	keys []string
	err  error
}

func loadFile(filePath string, loadedVars map[string]bool, mu *sync.Mutex, wg *sync.WaitGroup, result chan<- loadResult) {
	defer wg.Done()

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		result <- loadResult{err: fmt.Errorf("env file not found: %s", filePath)}
		return
	}

	file, err := os.Open(filePath)
	if err != nil {
		result <- loadResult{err: fmt.Errorf("error opening env file %s: %w", filePath, err)}
		return
	}
	defer file.Close()

	var keys []string
	scanner := bufio.NewScanner(file)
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

		expandedValue, err := expandVariables(value)
		if err != nil {
			result <- loadResult{err: fmt.Errorf("error expanding variables in %s: %w", key, err)}
			return
		}

		mu.Lock()
		if !loadedVars[key] {
			loadedVars[key] = true
			keys = append(keys, key)
			mu.Unlock()
			if err := os.Setenv(key, expandedValue); err != nil {
				result <- loadResult{err: fmt.Errorf("error setting env var %s: %w", key, err)}
				return
			}
		} else {
			mu.Unlock()
		}
	}

	if err := scanner.Err(); err != nil {
		result <- loadResult{err: fmt.Errorf("error reading env file %s: %w", filePath, err)}
		return
	}

	result <- loadResult{keys: keys}
}

func expandVariables(value string) (string, error) {
	expanded := value

	for depth := 0; depth < maxExpandDepth; depth++ {
		expandedNew := varPattern.ReplaceAllStringFunc(expanded, func(match string) string {
			varName := match[2 : len(match)-1]
			varValue := os.Getenv(varName)
			if varValue == "" {
				return match
			}
			return varValue
		})

		if expandedNew == expanded {
			break
		}
		expanded = expandedNew
	}

	return expanded, nil
}

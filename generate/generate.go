package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ADTMike/envar/parsers"
)

// GenerateOption configures the code generation process. Use the With* functions
// to create options.
type GenerateOption func(*genConfig)

// WithInput sets the input config file path. Exactly one of WithInput or
// WithInputPaths must be provided.
func WithInput(path string) GenerateOption {
	return func(c *genConfig) { c.input = path }
}

// WithInputPaths sets multiple input config files to merge. Exactly one of
// WithInput or WithInputPaths must be provided.
func WithInputPaths(paths ...string) GenerateOption {
	return func(c *genConfig) { c.inputs = paths }
}

// WithOutputDir sets the output directory for the generated file. Defaults to ".".
func WithOutputDir(dir string) GenerateOption {
	return func(c *genConfig) { c.outputDir = dir }
}

// WithOutputFile sets the output file name. Defaults to "<struct_snake>.go".
func WithOutputFile(name string) GenerateOption {
	return func(c *genConfig) { c.outputFile = name }
}

// WithStructName sets the name of the generated Go struct. Defaults to "Config".
func WithStructName(name string) GenerateOption {
	return func(c *genConfig) { c.structName = name }
}

// WithPackage sets the Go package name for the generated file. If not provided,
// the package name is inferred from the output directory name.
func WithPackage(name string) GenerateOption {
	return func(c *genConfig) { c.pkgName = name }
}

// WithEnvTag controls whether env struct tags are generated. Default is true.
func WithEnvTag(enabled bool) GenerateOption {
	return func(c *genConfig) { c.envTag = enabled }
}

// WithYAMLTag controls whether yaml struct tags are generated. Default is true.
func WithYAMLTag(enabled bool) GenerateOption {
	return func(c *genConfig) { c.yamlTag = enabled }
}

// WithJSONTag controls whether json struct tags are generated. Default is true.
func WithJSONTag(enabled bool) GenerateOption {
	return func(c *genConfig) { c.jsonTag = enabled }
}

// WithTOMLTag controls whether toml struct tags are generated. Default is true.
func WithTOMLTag(enabled bool) GenerateOption {
	return func(c *genConfig) { c.tomlTag = enabled }
}

// WithDefaultTag controls whether default value tags are generated. Default is true.
func WithDefaultTag(enabled bool) GenerateOption {
	return func(c *genConfig) { c.defaultTag = enabled }
}

type genConfig struct {
	input      string
	inputs     []string
	outputDir  string
	outputFile string
	structName string
	pkgName    string
	envTag     bool
	yamlTag    bool
	jsonTag    bool
	tomlTag    bool
	defaultTag bool
}

func defaultConfig() *genConfig {
	return &genConfig{
		outputDir:  ".",
		structName: "Config",
		envTag:     true,
		yamlTag:    true,
		jsonTag:    true,
		tomlTag:    true,
		defaultTag: true,
	}
}

// Generate parses one or more config files and produces Go source code with
// a typed struct. The struct fields include env, yaml, json, and toml tags
// inferred from the config structure, plus default value tags.
//
//	output, err := generate.Generate(
//	    generate.WithInput("config.yaml"),
//	    generate.WithStructName("AppConfig"),
//	    generate.WithPackage("config"),
//	)
//	os.WriteFile("config.go", output, 0644)
func Generate(opts ...GenerateOption) ([]byte, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.pkgName == "" {
		cfg.pkgName = filepath.Base(cfg.outputDir)
	}

	inputs := cfg.inputs
	if len(inputs) == 0 && cfg.input != "" {
		inputs = []string{cfg.input}
	}

	if len(inputs) == 0 {
		return nil, fmt.Errorf("no input files specified")
	}

	merged := make(map[string]interface{})
	for _, input := range inputs {
		data, err := os.ReadFile(input)
		if err != nil {
			return nil, fmt.Errorf("error reading %s: %w", input, err)
		}

		parser, err := parsers.ForFile(input)
		if err != nil {
			return nil, err
		}

		nested, err := parser.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("error parsing %s: %w", input, err)
		}

		mergeMaps(merged, nested)
	}

	fields := buildFields(merged, "")
	return render(cfg, fields), nil
}

func mergeMaps(dst, src map[string]interface{}) {
	for k, v := range src {
		if srcMap, ok := v.(map[string]interface{}); ok {
			if dstMap, ok := dst[k].(map[string]interface{}); ok {
				mergeMaps(dstMap, srcMap)
			} else {
				dst[k] = v
			}
		} else {
			dst[k] = v
		}
	}
}

type field struct {
	Name     string
	Type     string
	EnvKey   string
	YAMLKey  string
	JSONKey  string
	TOMLKey  string
	Default  string
	Children []field
}

func buildFields(nested map[string]interface{}, prefix string) []field {
	var fields []field
	for key, value := range nested {
		goName := toGoName(key)
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "_" + key
		}

		switch v := value.(type) {
		case map[string]interface{}:
			children := buildFields(v, fullKey)
			fields = append(fields, field{
				Name:     goName,
				Type:     "struct",
				EnvKey:   strings.ToUpper(fullKey),
				YAMLKey:  key,
				JSONKey:  key,
				TOMLKey:  key,
				Children: children,
			})
		default:
			goType, strValue := inferType(v)
			fields = append(fields, field{
				Name:    goName,
				Type:    goType,
				EnvKey:  strings.ToUpper(fullKey),
				YAMLKey: key,
				JSONKey: key,
				TOMLKey: key,
				Default: strValue,
			})
		}
	}
	return fields
}

func inferType(value interface{}) (string, string) {
	switch v := value.(type) {
	case string:
		return "string", fmt.Sprintf("%q", v)
	case bool:
		if v {
			return "bool", "true"
		}
		return "bool", "false"
	case int:
		return "int", fmt.Sprintf("%d", v)
	case int64:
		return "int", fmt.Sprintf("%d", v)
	case float64:
		if v == float64(int64(v)) {
			return "int", fmt.Sprintf("%d", int64(v))
		}
		return "float64", fmt.Sprintf("%f", v)
	default:
		return "string", fmt.Sprintf("%v", v)
	}
}

func toGoName(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == '.'
	})
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		}
	}
	return strings.Join(parts, "")
}

package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateJSON(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.json")),
		WithStructName("Config"),
		WithPackage("config"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if !strings.Contains(result, "type Config struct") {
		t.Fatal("expected struct definition")
	}
	if !strings.Contains(result, `env:"DATABASE_HOST"`) {
		t.Fatal("expected DATABASE_HOST env tag")
	}
	if !strings.Contains(result, `yaml:"host"`) {
		t.Fatal("expected host yaml tag")
	}
	if !strings.Contains(result, `json:"host"`) {
		t.Fatal("expected host json tag")
	}
}

func TestGenerateYAML(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.yaml")),
		WithStructName("AppConfig"),
		WithPackage("app"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if !strings.Contains(result, "type AppConfig struct") {
		t.Fatal("expected AppConfig struct")
	}
	if !strings.Contains(result, "package app") {
		t.Fatal("expected package app")
	}
}

func TestGenerateTOML(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.toml")),
		WithStructName("Config"),
		WithPackage("config"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if !strings.Contains(result, "type Config struct") {
		t.Fatal("expected struct definition")
	}
}

func TestGenerateINI(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.ini")),
		WithStructName("Config"),
		WithPackage("config"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if !strings.Contains(result, "type Config struct") {
		t.Fatal("expected struct definition")
	}
}

func TestGenerateXML(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.xml")),
		WithStructName("Config"),
		WithPackage("config"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if !strings.Contains(result, "type Config struct") {
		t.Fatal("expected struct definition")
	}
}

func TestGenerateDotenv(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "basic.env")),
		WithStructName("Config"),
		WithPackage("config"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if !strings.Contains(result, "type Config struct") {
		t.Fatal("expected struct definition")
	}
	if !strings.Contains(result, `env:"POSTGRES_HOST"`) {
		t.Fatal("expected POSTGRES_HOST env tag")
	}
	if !strings.Contains(result, `default:"localhost"`) {
		t.Fatal("expected localhost default value")
	}
}

func TestGenerateNoInput(t *testing.T) {
	_, err := Generate()
	if err == nil {
		t.Fatal("expected error for no input")
	}
}

func TestGenerateNonexistentFile(t *testing.T) {
	_, err := Generate(WithInput("nonexistent.json"))
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestGenerateUnsupportedFormat(t *testing.T) {
	_, err := Generate(WithInput("config.xyz"))
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

func TestGenerateNestedStruct(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.json")),
		WithStructName("Config"),
		WithPackage("config"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if !strings.Contains(result, "Database struct") {
		t.Fatal("expected nested Database struct")
	}
	if !strings.Contains(result, "Server struct") {
		t.Fatal("expected nested Server struct")
	}
}

func TestGenerateWithOutputFile(t *testing.T) {
	dir := t.TempDir()

	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.json")),
		WithOutputDir(dir),
		WithOutputFile("config.go"),
		WithStructName("Config"),
		WithPackage("config"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = os.WriteFile(filepath.Join(dir, "config.go"), output, 0644)
	if err != nil {
		t.Fatalf("failed to write output: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.go"))
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}

	result := string(data)
	if !strings.Contains(result, "type Config struct") {
		t.Fatal("expected struct definition in output file")
	}
}

func TestGenerateDisabledTags(t *testing.T) {
	output, err := Generate(
		WithInput(filepath.Join("..", "testdata", "config.json")),
		WithStructName("Config"),
		WithPackage("config"),
		WithYAMLTag(false),
		WithJSONTag(false),
		WithTOMLTag(false),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := string(output)
	if strings.Contains(result, "yaml:") {
		t.Fatal("expected no yaml tags")
	}
	if strings.Contains(result, "json:") {
		t.Fatal("expected no json tags")
	}
	if strings.Contains(result, "toml:") {
		t.Fatal("expected no toml tags")
	}
}

func TestToGoName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"database_host", "DatabaseHost"},
		{"DATABASE_HOST", "DatabaseHost"},
		{"host", "Host"},
		{"my-config", "MyConfig"},
		{"server.port", "ServerPort"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := toGoName(tt.input)
			if got != tt.want {
				t.Fatalf("toGoName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestInferType(t *testing.T) {
	tests := []struct {
		input    interface{}
		wantType string
	}{
		{"hello", "string"},
		{true, "bool"},
		{float64(42), "int"},
		{float64(3.14), "float64"},
	}

	for _, tt := range tests {
		t.Run(tt.wantType, func(t *testing.T) {
			gotType, _ := inferType(tt.input)
			if gotType != tt.wantType {
				t.Fatalf("inferType(%v) type = %q, want %q", tt.input, gotType, tt.wantType)
			}
		})
	}
}

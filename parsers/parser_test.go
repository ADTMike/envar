package parsers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJSONParser(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "testdata", "config.json"))
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	p := &JSONParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	db, ok := result["database"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected database to be a map, got %T", result["database"])
	}
	if db["host"] != "localhost" {
		t.Fatalf("database.host = %v, want localhost", db["host"])
	}
	if db["port"] != float64(5432) {
		t.Fatalf("database.port = %v, want 5432", db["port"])
	}

	debug, ok := result["debug"].(bool)
	if !ok || !debug {
		t.Fatalf("debug = %v, want true", result["debug"])
	}
}

func TestYAMLParser(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "testdata", "config.yaml"))
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	p := &YAMLParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	db, ok := result["database"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected database to be a map, got %T", result["database"])
	}
	if db["host"] != "localhost" {
		t.Fatalf("database.host = %v, want localhost", db["host"])
	}

	debug, ok := result["debug"].(bool)
	if !ok || !debug {
		t.Fatalf("debug = %v, want true", result["debug"])
	}
}

func TestTOMLParser(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "testdata", "config.toml"))
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	p := &TOMLParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	db, ok := result["database"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected database to be a map, got %T", result["database"])
	}
	if db["host"] != "localhost" {
		t.Fatalf("database.host = %v, want localhost", db["host"])
	}

	debug, ok := result["debug"].(bool)
	if !ok || !debug {
		t.Fatalf("debug = %v, want true", result["debug"])
	}
}

func TestINIParser(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "testdata", "config.ini"))
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	p := &INIParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	db, ok := result["DATABASE"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected DATABASE to be a map, got %T", result["DATABASE"])
	}
	if db["HOST"] != "localhost" {
		t.Fatalf("DATABASE.HOST = %v, want localhost", db["HOST"])
	}
}

func TestXMLParser(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "testdata", "config.xml"))
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	p := &XMLParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result["DATABASE_HOST"] != "localhost" {
		t.Fatalf("DATABASE_HOST = %v, want localhost", result["DATABASE_HOST"])
	}
	if result["DATABASE_PORT"] != "5432" {
		t.Fatalf("DATABASE_PORT = %v, want 5432", result["DATABASE_PORT"])
	}
}

func TestFlatten(t *testing.T) {
	nested := map[string]interface{}{
		"database": map[string]interface{}{
			"host": "localhost",
			"port": 5432,
		},
		"debug": true,
	}

	flat := Flatten(nested, "")

	if flat["DATABASE_HOST"] != "localhost" {
		t.Fatalf("DATABASE_HOST = %v, want localhost", flat["DATABASE_HOST"])
	}
	if flat["DATABASE_PORT"] != 5432 {
		t.Fatalf("DATABASE_PORT = %v, want 5432", flat["DATABASE_PORT"])
	}
	if flat["DEBUG"] != true {
		t.Fatalf("DEBUG = %v, want true", flat["DEBUG"])
	}
}

func TestFlattenWithPrefix(t *testing.T) {
	nested := map[string]interface{}{
		"host": "localhost",
		"port": 5432,
	}

	flat := Flatten(nested, "DB")

	if flat["DB_HOST"] != "localhost" {
		t.Fatalf("DB_HOST = %v, want localhost", flat["DB_HOST"])
	}
	if flat["DB_PORT"] != 5432 {
		t.Fatalf("DB_PORT = %v, want 5432", flat["DB_PORT"])
	}
}

func TestFlattenDeep(t *testing.T) {
	nested := map[string]interface{}{
		"a": map[string]interface{}{
			"b": map[string]interface{}{
				"c": "deep",
			},
		},
	}

	flat := Flatten(nested, "")

	if flat["A_B_C"] != "deep" {
		t.Fatalf("A_B_C = %v, want deep", flat["A_B_C"])
	}
}

func TestForFileJSON(t *testing.T) {
	p, err := ForFile("config.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "json" {
		t.Fatalf("parser name = %q, want json", p.Name())
	}
}

func TestForFileYAML(t *testing.T) {
	p, err := ForFile("config.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "yaml" {
		t.Fatalf("parser name = %q, want yaml", p.Name())
	}
}

func TestForFileYML(t *testing.T) {
	p, err := ForFile("config.yml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "yaml" {
		t.Fatalf("parser name = %q, want yaml", p.Name())
	}
}

func TestForFileTOML(t *testing.T) {
	p, err := ForFile("config.toml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "toml" {
		t.Fatalf("parser name = %q, want toml", p.Name())
	}
}

func TestForFileINI(t *testing.T) {
	p, err := ForFile("config.ini")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "ini" {
		t.Fatalf("parser name = %q, want ini", p.Name())
	}
}

func TestForFileXML(t *testing.T) {
	p, err := ForFile("config.xml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "xml" {
		t.Fatalf("parser name = %q, want xml", p.Name())
	}
}

func TestForFileUnsupported(t *testing.T) {
	_, err := ForFile("config.xyz")
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

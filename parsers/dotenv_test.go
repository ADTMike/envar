package parsers

import (
	"testing"
)

func TestDotenvParserBasic(t *testing.T) {
	data := []byte("KEY=value\nOTHER=hello")
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["KEY"] != "value" {
		t.Fatalf("KEY = %v, want value", result["KEY"])
	}
	if result["OTHER"] != "hello" {
		t.Fatalf("OTHER = %v, want hello", result["OTHER"])
	}
}

func TestDotenvParserComments(t *testing.T) {
	data := []byte("# this is a comment\nKEY=value\n# another comment")
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["KEY"] != "value" {
		t.Fatalf("KEY = %v, want value", result["KEY"])
	}
}

func TestDotenvParserBlankLines(t *testing.T) {
	data := []byte("\n\nKEY=value\n\n\nOTHER=hello\n\n")
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(result))
	}
}

func TestDotenvParserQuotedDouble(t *testing.T) {
	data := []byte(`KEY="value with spaces"`)
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["KEY"] != "value with spaces" {
		t.Fatalf("KEY = %v, want 'value with spaces'", result["KEY"])
	}
}

func TestDotenvParserQuotedSingle(t *testing.T) {
	data := []byte(`KEY='value with spaces'`)
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["KEY"] != "value with spaces" {
		t.Fatalf("KEY = %v, want 'value with spaces'", result["KEY"])
	}
}

func TestDotenvParserEmptyValue(t *testing.T) {
	data := []byte("KEY=")
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["KEY"] != "" {
		t.Fatalf("KEY = %v, want empty string", result["KEY"])
	}
}

func TestDotenvParserValueWithEquals(t *testing.T) {
	data := []byte("KEY=value=with=equals")
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["KEY"] != "value=with=equals" {
		t.Fatalf("KEY = %v, want 'value=with=equals'", result["KEY"])
	}
}

func TestDotenvParserEmptyKey(t *testing.T) {
	data := []byte("=value")
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := result[""]; ok {
		t.Fatal("expected empty key to be skipped")
	}
}

func TestDotenvParserMalformedLine(t *testing.T) {
	data := []byte("KEY\nVALID=yes")
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["VALID"] != "yes" {
		t.Fatalf("VALID = %v, want yes", result["VALID"])
	}
}

func TestDotenvParserForFile(t *testing.T) {
	p, err := ForFile(".env")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "dotenv" {
		t.Fatalf("parser name = %q, want dotenv", p.Name())
	}
}

func TestDotenvParserRealFile(t *testing.T) {
	data := []byte(`# Database config
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_URL=postgres://localhost/mydb

# App config
DEBUG=true
APP_NAME="My App"
`)
	p := &DotenvParser{}
	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result["DATABASE_HOST"] != "localhost" {
		t.Fatalf("DATABASE_HOST = %v", result["DATABASE_HOST"])
	}
	if result["DATABASE_PORT"] != "5432" {
		t.Fatalf("DATABASE_PORT = %v", result["DATABASE_PORT"])
	}
	if result["DEBUG"] != "true" {
		t.Fatalf("DEBUG = %v", result["DEBUG"])
	}
	if result["APP_NAME"] != "My App" {
		t.Fatalf("APP_NAME = %v", result["APP_NAME"])
	}
}

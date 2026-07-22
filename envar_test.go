package envar

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type TestConfig struct {
	PostgresHost     string        `env:"POSTGRES_HOST"`
	PostgresPort     string        `env:"POSTGRES_PORT"`
	PostgresUser     string        `env:"POSTGRES_USER"`
	PostgresPassword string        `env:"POSTGRES_PASSWORD"`
	PostgresDB       string        `env:"POSTGRES_DB"`
	PostgresURL      string        `env:"POSTGRES_URL"`
	Host             string        `env:"HOST"`
	Port             string        `env:"PORT"`
	Debug            string        `env:"DEBUG"`
	Timeout          string        `env:"TIMEOUT"`
	APIKey           string        `env:"API_KEY"`
	Skipped          string        `env:"-"`
	NoTag            string
}

type TypedConfig struct {
	Port     int           `env:"PORT"`
	Debug    bool          `env:"DEBUG"`
	Timeout  time.Duration `env:"TIMEOUT"`
	APIKeys  []string      `env:"API_KEYS"`
	Hostname string        `env:"HOSTNAME"`
}

func setupTestEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_PASSWORD",
		"POSTGRES_DB", "POSTGRES_URL", "HOST", "PORT", "DEBUG", "TIMEOUT", "API_KEY",
	}
	for _, k := range keys {
		os.Unsetenv(k)
	}
}

func TestBindBasic(t *testing.T) {
	setupTestEnv(t)
	os.Setenv("HOST", "localhost")
	os.Setenv("PORT", "8080")
	os.Setenv("DEBUG", "true")
	os.Setenv("TIMEOUT", "30s")
	os.Setenv("API_KEY", "secret123")

	e := New()
	var cfg TestConfig
	if err := e.Bind(&cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "localhost" {
		t.Fatalf("Host = %q, want %q", cfg.Host, "localhost")
	}
	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.Debug != "true" {
		t.Fatalf("Debug = %q, want %q", cfg.Debug, "true")
	}
	if cfg.Timeout != "30s" {
		t.Fatalf("Timeout = %q, want %q", cfg.Timeout, "30s")
	}
	if cfg.APIKey != "secret123" {
		t.Fatalf("APIKey = %q, want %q", cfg.APIKey, "secret123")
	}
}

func TestBindSkipsNoTag(t *testing.T) {
	setupTestEnv(t)
	os.Setenv("HOST", "localhost")

	e := New()
	var cfg TestConfig
	if err := e.Bind(&cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Skipped != "" {
		t.Fatalf("Skipped should be empty, got %q", cfg.Skipped)
	}
	if cfg.NoTag != "" {
		t.Fatalf("NoTag should be empty, got %q", cfg.NoTag)
	}
}

func TestBindNonStruct(t *testing.T) {
	e := New()
	var s string
	if err := e.Bind(&s); err == nil {
		t.Fatal("expected error for non-struct input")
	}
}

func TestBindTypedConfig(t *testing.T) {
	setupTestEnv(t)
	os.Setenv("PORT", "3000")
	os.Setenv("DEBUG", "true")
	os.Setenv("TIMEOUT", "5m")
	os.Setenv("API_KEYS", "key1,key2,key3")
	os.Setenv("HOSTNAME", "example.com")

	e := New()
	var cfg TypedConfig
	if err := e.Bind(&cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != 3000 {
		t.Fatalf("Port = %d, want 3000", cfg.Port)
	}
	if cfg.Debug != true {
		t.Fatalf("Debug = %v, want true", cfg.Debug)
	}
	if cfg.Timeout != 5*time.Minute {
		t.Fatalf("Timeout = %v, want 5m", cfg.Timeout)
	}
	if len(cfg.APIKeys) != 3 || cfg.APIKeys[0] != "key1" || cfg.APIKeys[1] != "key2" || cfg.APIKeys[2] != "key3" {
		t.Fatalf("APIKeys = %v, want [key1 key2 key3]", cfg.APIKeys)
	}
	if cfg.Hostname != "example.com" {
		t.Fatalf("Hostname = %q, want %q", cfg.Hostname, "example.com")
	}
}

func TestBindWithFile(t *testing.T) {
	setupTestEnv(t)
	os.Setenv("POSTGRES_USER", "myuser")
	os.Setenv("POSTGRES_PASSWORD", "mypassword")

	e := New()
	var cfg TestConfig
	if err := e.Bind(&cfg, filepath.Join("testdata", "basic.env")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.PostgresHost != "localhost" {
		t.Fatalf("PostgresHost = %q, want %q", cfg.PostgresHost, "localhost")
	}
	if cfg.PostgresPort != "5432" {
		t.Fatalf("PostgresPort = %q, want %q", cfg.PostgresPort, "5432")
	}
}

func TestLoadBasic(t *testing.T) {
	setupTestEnv(t)

	e := New()
	if err := e.Load(filepath.Join("testdata", "basic.env")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if v := os.Getenv("POSTGRES_HOST"); v != "localhost" {
		t.Fatalf("POSTGRES_HOST = %q, want %q", v, "localhost")
	}
	if v := os.Getenv("POSTGRES_PORT"); v != "5432" {
		t.Fatalf("POSTGRES_PORT = %q, want %q", v, "5432")
	}
}

func TestLoadNotFound(t *testing.T) {
	e := New()
	if err := e.Load("testdata/nonexistent.env"); err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestLoadAndBindBasic(t *testing.T) {
	setupTestEnv(t)

	e := New()
	var cfg TestConfig
	if err := e.LoadAndBind(&cfg, filepath.Join("testdata", "basic.env")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.PostgresHost != "localhost" {
		t.Fatalf("PostgresHost = %q, want %q", cfg.PostgresHost, "localhost")
	}

	if v := os.Getenv("POSTGRES_HOST"); v != "localhost" {
		t.Fatalf("LoadAndBind should set env vars, POSTGRES_HOST = %q", v)
	}
}

func TestWithSetEnv(t *testing.T) {
	setupTestEnv(t)
	os.Setenv("HOST", "localhost")

	e := New(WithSetEnv(true))
	var cfg TestConfig
	if err := e.Bind(&cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRequired(t *testing.T) {
	setupTestEnv(t)

	e := New(Required("MISSING_VAR"))
	var cfg TestConfig
	if err := e.Bind(&cfg); err == nil {
		t.Fatal("expected error for missing required var")
	}
}

func TestRequiredPresent(t *testing.T) {
	setupTestEnv(t)
	os.Setenv("HOST", "localhost")

	e := New(Required("HOST"))
	var cfg TestConfig
	if err := e.Bind(&cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWithPrefix(t *testing.T) {
	setupTestEnv(t)
	os.Setenv("APP_HOST", "localhost")
	os.Setenv("APP_PORT", "3000")
	os.Setenv("OTHER_VAR", "should_be_ignored")

	type PrefixConfig struct {
		Host string `env:"APP_HOST"`
		Port string `env:"APP_PORT"`
		Other string `env:"OTHER_VAR"`
	}

	e := New(WithPrefix("APP_"))
	var cfg PrefixConfig
	if err := e.Bind(&cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "localhost" {
		t.Fatalf("Host = %q, want %q", cfg.Host, "localhost")
	}
	if cfg.Port != "3000" {
		t.Fatalf("Port = %q, want %q", cfg.Port, "3000")
	}
	if cfg.Other != "" {
		t.Fatalf("Other should be empty with prefix filter, got %q", cfg.Other)
	}
}

func TestMultipleErrors(t *testing.T) {
	e := New()
	if err := e.Load("testdata/nonexistent1.env", "testdata/nonexistent2.env"); err == nil {
		t.Fatal("expected error")
	} else if errs, ok := err.(*Errors); ok {
		if len(errs.Errors) < 2 {
			t.Fatalf("expected at least 2 errors, got %d", len(errs.Errors))
		}
	}
}

func TestErrorsError(t *testing.T) {
	err1 := errors.New("error one")
	err2 := errors.New("error two")
	errs := &Errors{Errors: []error{err1, err2}}
	msg := errs.Error()
	if msg == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestErrorsSingle(t *testing.T) {
	err1 := errors.New("single error")
	errs := &Errors{Errors: []error{err1}}
	msg := errs.Error()
	if msg != "single error" {
		t.Fatalf("got %q, want %q", msg, "single error")
	}
}

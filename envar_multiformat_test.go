package envar

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

type NestedConfig struct {
	Database struct {
		Host string `env:"DATABASE_HOST"`
		Port int    `env:"DATABASE_PORT"`
		Name string `env:"DATABASE_NAME"`
	} `env:"DATABASE"`
	Server struct {
		Host    string        `env:"SERVER_HOST"`
		Port    int           `env:"SERVER_PORT"`
		Timeout time.Duration `env:"SERVER_TIMEOUT"`
	} `env:"SERVER"`
	Debug bool `env:"DEBUG"`
}

func cleanEnv(keys ...string) {
	for _, k := range keys {
		os.Unsetenv(k)
	}
}

var configEnvKeys = []string{
	"DATABASE_HOST", "DATABASE_PORT", "DATABASE_NAME",
	"SERVER_HOST", "SERVER_PORT", "SERVER_TIMEOUT",
	"DEBUG",
}

func TestBindJSON(t *testing.T) {
	cleanEnv(configEnvKeys...)

	e := New()
	var cfg NestedConfig
	if err := e.Bind(&cfg, filepath.Join("testdata", "config.json")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Database.Host != "localhost" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "localhost")
	}
	if cfg.Database.Port != 5432 {
		t.Fatalf("Database.Port = %d, want 5432", cfg.Database.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Fatalf("Server.Host = %q, want %q", cfg.Server.Host, "0.0.0.0")
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("Server.Port = %d, want 8080", cfg.Server.Port)
	}
	if !cfg.Debug {
		t.Fatalf("Debug = %v, want true", cfg.Debug)
	}
}

func TestBindYAML(t *testing.T) {
	cleanEnv(configEnvKeys...)

	e := New()
	var cfg NestedConfig
	if err := e.Bind(&cfg, filepath.Join("testdata", "config.yaml")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Database.Host != "localhost" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "localhost")
	}
	if cfg.Database.Port != 5432 {
		t.Fatalf("Database.Port = %d, want 5432", cfg.Database.Port)
	}
}

func TestBindTOML(t *testing.T) {
	cleanEnv(configEnvKeys...)

	e := New()
	var cfg NestedConfig
	if err := e.Bind(&cfg, filepath.Join("testdata", "config.toml")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Database.Host != "localhost" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "localhost")
	}
	if cfg.Database.Port != 5432 {
		t.Fatalf("Database.Port = %d, want 5432", cfg.Database.Port)
	}
}

func TestBindINI(t *testing.T) {
	cleanEnv(configEnvKeys...)

	e := New()
	var cfg NestedConfig
	if err := e.Bind(&cfg, filepath.Join("testdata", "config.ini")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Database.Host != "localhost" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "localhost")
	}
	if cfg.Database.Port != 5432 {
		t.Fatalf("Database.Port = %d, want 5432", cfg.Database.Port)
	}
}

func TestBindXML(t *testing.T) {
	cleanEnv(configEnvKeys...)

	e := New()
	var cfg NestedConfig
	if err := e.Bind(&cfg, filepath.Join("testdata", "config.xml")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Database.Host != "localhost" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "localhost")
	}
}

func TestLoadConfigFileJSON(t *testing.T) {
	cleanEnv(configEnvKeys...)

	e := New()
	if err := e.Load(filepath.Join("testdata", "config.json")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if v := os.Getenv("DATABASE_HOST"); v != "localhost" {
		t.Fatalf("DATABASE_HOST = %q, want %q", v, "localhost")
	}
}

func TestUnsupportedFormat(t *testing.T) {
	e := New()
	var cfg NestedConfig
	if err := e.Bind(&cfg, "config.xyz"); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

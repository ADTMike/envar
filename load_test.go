package envar

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLoadFileBasic(t *testing.T) {
	path := filepath.Join("testdata", "basic.env")
	loadedVars := make(map[string]bool)
	var mu sync.Mutex
	resultCh := make(chan loadResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	loadFile(path, loadedVars, &mu, &wg, resultCh)

	r := <-resultCh
	if r.err != nil {
		t.Fatalf("unexpected error: %v", r.err)
	}
	if len(r.keys) == 0 {
		t.Fatal("expected keys to be loaded")
	}

	if v := os.Getenv("POSTGRES_HOST"); v != "localhost" {
		t.Fatalf("POSTGRES_HOST = %q, want %q", v, "localhost")
	}
	if v := os.Getenv("POSTGRES_PORT"); v != "5432" {
		t.Fatalf("POSTGRES_PORT = %q, want %q", v, "5432")
	}
}

func TestLoadFileInterpolation(t *testing.T) {
	os.Setenv("POSTGRES_USER", "myuser")
	os.Setenv("POSTGRES_PASSWORD", "mypassword")
	os.Setenv("POSTGRES_HOST", "localhost")
	os.Setenv("POSTGRES_PORT", "5432")
	os.Setenv("POSTGRES_DB", "db")

	path := filepath.Join("testdata", "basic.env")
	loadedVars := make(map[string]bool)
	var mu sync.Mutex
	resultCh := make(chan loadResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	loadFile(path, loadedVars, &mu, &wg, resultCh)

	r := <-resultCh
	if r.err != nil {
		t.Fatalf("unexpected error: %v", r.err)
	}

	expected := "postgres://myuser:mypassword@localhost:5432/db?sslmode=disable"
	if v := os.Getenv("POSTGRES_URL"); v != expected {
		t.Fatalf("POSTGRES_URL = %q, want %q", v, expected)
	}
}

func TestLoadFileVariableExpansionOrder(t *testing.T) {
	os.Unsetenv("VAR_A")
	os.Unsetenv("VAR_B")
	os.Unsetenv("VAR_C")

	path := filepath.Join("testdata", "interpolation.env")
	loadedVars := make(map[string]bool)
	var mu sync.Mutex
	resultCh := make(chan loadResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	loadFile(path, loadedVars, &mu, &wg, resultCh)

	r := <-resultCh
	if r.err != nil {
		t.Fatalf("unexpected error: %v", r.err)
	}

	// VAR_B is set later in the file, so when VAR_A is processed, VAR_B isn't set yet
	// VAR_A will remain as ${VAR_B} (unresolved placeholder)
	if v := os.Getenv("VAR_B"); v != "hello_world" {
		t.Fatalf("VAR_B = %q, want %q", v, "hello_world")
	}
}

func TestLoadFileNotFound(t *testing.T) {
	loadedVars := make(map[string]bool)
	var mu sync.Mutex
	resultCh := make(chan loadResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	loadFile("testdata/nonexistent.env", loadedVars, &mu, &wg, resultCh)

	r := <-resultCh
	if r.err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestLoadFileMalformed(t *testing.T) {
	path := filepath.Join("testdata", "malformed.env")
	loadedVars := make(map[string]bool)
	var mu sync.Mutex
	resultCh := make(chan loadResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	loadFile(path, loadedVars, &mu, &wg, resultCh)

	r := <-resultCh
	if r.err != nil {
		t.Fatalf("unexpected error: %v", r.err)
	}

	if v := os.Getenv("GOOD_KEY"); v != "good_value" {
		t.Fatalf("GOOD_KEY = %q, want %q", v, "good_value")
	}
	if v := os.Getenv("ANOTHER_GOOD"); v != "another_value" {
		t.Fatalf("ANOTHER_GOOD = %q, want %q", v, "another_value")
	}
}

func TestLoadFileComments(t *testing.T) {
	path := filepath.Join("testdata", "comments.env")
	loadedVars := make(map[string]bool)
	var mu sync.Mutex
	resultCh := make(chan loadResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	loadFile(path, loadedVars, &mu, &wg, resultCh)

	r := <-resultCh
	if r.err != nil {
		t.Fatalf("unexpected error: %v", r.err)
	}

	if v := os.Getenv("HOST"); v != "0.0.0.0" {
		t.Fatalf("HOST = %q, want %q", v, "0.0.0.0")
	}
	if v := os.Getenv("PORT"); v != "8080" {
		t.Fatalf("PORT = %q, want %q", v, "8080")
	}
}

func TestLoadFileFirstWriteWins(t *testing.T) {
	os.Setenv("OVERRIDE", "already_set")

	path := filepath.Join("testdata", "override_base.env")
	loadedVars := make(map[string]bool)
	loadedVars["OVERRIDE"] = true
	var mu sync.Mutex
	resultCh := make(chan loadResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	loadFile(path, loadedVars, &mu, &wg, resultCh)

	r := <-resultCh
	if r.err != nil {
		t.Fatalf("unexpected error: %v", r.err)
	}

	if v := os.Getenv("OVERRIDE"); v != "already_set" {
		t.Fatalf("OVERRIDE = %q, want %q (first-write-wins)", v, "already_set")
	}
}

func TestExpandVariablesSimple(t *testing.T) {
	os.Setenv("TEST_EXPAND_SIMPLE", "expanded_value")

	result, err := expandVariables("${TEST_EXPAND_SIMPLE}")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "expanded_value" {
		t.Fatalf("got %q, want %q", result, "expanded_value")
	}

	os.Unsetenv("TEST_EXPAND_SIMPLE")
}

func TestExpandVariablesMissing(t *testing.T) {
	os.Unsetenv("TEST_EXPAND_MISSING")

	result, err := expandVariables("${TEST_EXPAND_MISSING}")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "${TEST_EXPAND_MISSING}" {
		t.Fatalf("got %q, want %q (missing vars left as placeholders)", result, "${TEST_EXPAND_MISSING}")
	}
}

func TestExpandVariablesNoVars(t *testing.T) {
	result, err := expandVariables("plain_string")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "plain_string" {
		t.Fatalf("got %q, want %q", result, "plain_string")
	}
}

func TestExpandVariablesMultiple(t *testing.T) {
	os.Setenv("TEST_A", "aaa")
	os.Setenv("TEST_B", "bbb")

	result, err := expandVariables("${TEST_A}_${TEST_B}")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "aaa_bbb" {
		t.Fatalf("got %q, want %q", result, "aaa_bbb")
	}

	os.Unsetenv("TEST_A")
	os.Unsetenv("TEST_B")
}

func TestConcurrentLoadFile(t *testing.T) {
	path := filepath.Join("testdata", "basic.env")
	loadedVars := make(map[string]bool)
	var mu sync.Mutex
	var wg sync.WaitGroup
	resultCh := make(chan loadResult, 5)

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go loadFile(path, loadedVars, &mu, &wg, resultCh)
	}
	wg.Wait()
	close(resultCh)

	for r := range resultCh {
		if r.err != nil {
			t.Fatalf("unexpected error: %v", r.err)
		}
	}
}

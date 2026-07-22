package envar

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ADTMike/envar/parsers"
)

type config struct {
	setEnv   bool
	required []string
	prefix   string
}

// Option configures an Envar instance. Use WithSetEnv, Required, or WithPrefix
// to create options.
type Option func(*config)

// WithSetEnv controls whether Bind calls os.Setenv for each loaded variable.
// When true, Bind populates both the struct and the process environment.
// Default is false (Bind is pure, no side effects on the process environment).
func WithSetEnv(enabled bool) Option {
	return func(c *config) { c.setEnv = enabled }
}

// Required specifies env vars that must be present after loading. If any of
// these variables are not set (neither in env vars nor in loaded config files),
// Bind and LoadAndBind return an error.
func Required(fields ...string) Option {
	return func(c *config) { c.required = fields }
}

// WithPrefix filters binding to only env vars that start with the given prefix.
// Useful when multiple applications share the same process namespace.
func WithPrefix(prefix string) Option {
	return func(c *config) { c.prefix = prefix }
}

// Envar is the main interface for loading configuration from files and binding
// env vars to struct fields. Create an instance with New.
type Envar interface {
	// Load reads config files and sets env vars in the process via os.Setenv.
	// Use this when you want env vars available to the entire process.
	Load(paths ...string) error

	// Bind reads config files and populates struct fields via env tags.
	// By default, Bind does NOT call os.Setenv (pure, no side effects).
	// Use WithSetEnv(true) to also set process environment variables.
	Bind(target interface{}, paths ...string) error

	// LoadAndBind reads config files, sets env vars in the process, AND
	// populates struct fields. Equivalent to Load + Bind combined.
	LoadAndBind(target interface{}, paths ...string) error
}

// envar is the concrete implementation of Envar. It holds configuration
// options and a map of flattened key-value pairs loaded from non-dotenv files.
type envar struct {
	opts         config
	configValues map[string]string
}

// New creates a new Envar instance with the given options.
//
//	config := envar.New()                                // defaults
//	config := envar.New(envar.WithSetEnv(true))          // Bind also calls os.Setenv
//	config := envar.New(envar.Required("PORT", "HOST")) // fail if vars missing
//	config := envar.New(envar.WithPrefix("APP_"))       // only bind APP_* vars
func New(opts ...Option) Envar {
	e := &envar{
		configValues: make(map[string]string),
	}
	for _, opt := range opts {
		opt(&e.opts)
	}
	return e
}

// Load reads config files and sets env vars in the process via os.Setenv.
// Accepts file paths for any supported format (.env, .json, .yaml, .toml, .ini, .xml).
// When no paths are provided, it auto-discovers .env* files in the current directory.
func (e *envar) Load(paths ...string) error {
	return e.loadFiles(paths, true)
}

// Bind reads config files and populates struct fields via env tags.
// By default, Bind does NOT call os.Setenv (pure, no side effects).
// Use WithSetEnv(true) to also set process environment variables.
func (e *envar) Bind(target interface{}, paths ...string) error {
	if err := e.loadFiles(paths, e.opts.setEnv); err != nil {
		return err
	}
	return e.bindStruct(target)
}

// LoadAndBind reads config files, sets env vars in the process, AND populates
// struct fields. Equivalent to calling Load followed by Bind.
func (e *envar) LoadAndBind(target interface{}, paths ...string) error {
	if err := e.loadFiles(paths, true); err != nil {
		return err
	}
	return e.bindStruct(target)
}

func (e *envar) loadFiles(paths []string, setEnv bool) error {
	if len(paths) == 0 {
		return e.loadDefault(setEnv)
	}

	loadedVars := initLoadedVars()

	var mu sync.Mutex
	var wg sync.WaitGroup
	resultCh := make(chan loadResult, len(paths))

	for _, path := range paths {
		wg.Add(1)
		if isDotenv(path) {
			go loadFile(path, loadedVars, &mu, &wg, resultCh)
		} else {
			go loadConfigFile(path, loadedVars, setEnv, e.configValues, &mu, &wg, resultCh)
		}
	}

	wg.Wait()
	close(resultCh)

	var errs []error
	for r := range resultCh {
		if r.err != nil {
			errs = append(errs, r.err)
		}
	}

	if len(errs) > 0 {
		return &Errors{errs}
	}
	return nil
}

func (e *envar) loadDefault(setEnv bool) error {
	defaultDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("error getting working directory: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(defaultDir, ".env*"))
	if err != nil {
		return fmt.Errorf("error globbing .env files: %w", err)
	}

	sort.Strings(files)

	loadedVars := initLoadedVars()
	var mu sync.Mutex
	var wg sync.WaitGroup
	resultCh := make(chan loadResult, len(files))

	for _, file := range files {
		wg.Add(1)
		go loadFile(file, loadedVars, &mu, &wg, resultCh)
	}

	wg.Wait()
	close(resultCh)

	var errs []error
	for r := range resultCh {
		if r.err != nil {
			errs = append(errs, r.err)
		}
	}

	if len(errs) > 0 {
		return &Errors{errs}
	}
	return nil
}

func (e *envar) bindStruct(target interface{}) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("expected a pointer to a struct, got %T", target)
	}
	if err := e.bindFields(v.Elem(), ""); err != nil {
		return err
	}

	for _, field := range e.opts.required {
		if _, ok := os.LookupEnv(field); !ok {
			if _, ok := e.configValues[field]; !ok {
				return fmt.Errorf("required env var %s is not set", field)
			}
		}
	}

	return nil
}

func (e *envar) bindFields(v reflect.Value, prefix string) error {
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		if !field.CanSet() {
			continue
		}

		tag := fieldType.Tag.Get("env")

		if tag == "-" {
			continue
		}

		if field.Kind() == reflect.Struct && field.Type() != reflect.TypeOf(time.Duration(0)) {
			fieldPrefix := tag
			if fieldPrefix == "" {
				fieldPrefix = prefix
			}
			if err := e.bindFields(field, fieldPrefix); err != nil {
				return err
			}
			continue
		}

		if tag == "" {
			continue
		}

		fullTag := tag
		if prefix != "" && !strings.Contains(tag, "_") {
			fullTag = prefix + "_" + tag
		}

		if e.opts.prefix != "" && !strings.HasPrefix(fullTag, e.opts.prefix) {
			continue
		}

		envValue, ok := os.LookupEnv(fullTag)
		if !ok || envValue == "" {
			if configVal, ok := e.configValues[fullTag]; ok && configVal != "" {
				envValue = configVal
			} else {
				envValue, ok = os.LookupEnv(tag)
				if !ok || envValue == "" {
					if configVal, ok = e.configValues[tag]; ok && configVal != "" {
						envValue = configVal
					} else {
						continue
					}
				}
			}
		}

		if err := convert(envValue, field); err != nil {
			return fmt.Errorf("error binding env var %s: %w", fullTag, err)
		}
	}

	return nil
}

func isDotenv(path string) bool {
	base := filepath.Base(path)
	ext := filepath.Ext(path)
	return ext == ".env" || base == ".env" || strings.HasPrefix(base, ".env.")
}

func loadConfigFile(filePath string, loadedVars map[string]bool, setEnv bool, configValues map[string]string, mu *sync.Mutex, wg *sync.WaitGroup, resultCh chan<- loadResult) {
	defer wg.Done()

	data, err := os.ReadFile(filePath)
	if err != nil {
		resultCh <- loadResult{err: fmt.Errorf("error reading config file %s: %w", filePath, err)}
		return
	}

	parser, err := parsers.ForFile(filePath)
	if err != nil {
		resultCh <- loadResult{err: err}
		return
	}

	nested, err := parser.Parse(data)
	if err != nil {
		resultCh <- loadResult{err: fmt.Errorf("error parsing config file %s: %w", filePath, err)}
		return
	}

	flat := parsers.Flatten(nested, "")
	var keys []string

	for key, value := range flat {
		strValue := fmt.Sprintf("%v", value)

		mu.Lock()
		if !loadedVars[key] {
			loadedVars[key] = true
			keys = append(keys, key)
			configValues[key] = strValue
			mu.Unlock()
			if setEnv {
				if err := os.Setenv(key, strValue); err != nil {
					resultCh <- loadResult{err: fmt.Errorf("error setting env var %s: %w", key, err)}
					return
				}
			}
		} else {
			mu.Unlock()
		}
	}

	resultCh <- loadResult{keys: keys}
}

// Errors aggregates multiple errors from concurrent file loading operations.
// It implements the error interface and formats all contained errors.
type Errors struct {
	Errors []error
}

func initLoadedVars() map[string]bool {
	loadedVars := make(map[string]bool)
	for _, env := range os.Environ() {
		if i := strings.IndexByte(env, '='); i >= 0 {
			loadedVars[env[:i]] = true
		}
	}
	return loadedVars
}

func (e *Errors) Error() string {
	if len(e.Errors) == 1 {
		return e.Errors[0].Error()
	}
	msgs := make([]string, len(e.Errors))
	for i, err := range e.Errors {
		msgs[i] = err.Error()
	}
	return fmt.Sprintf("%d errors occurred:\n  %s", len(e.Errors), strings.Join(msgs, "\n  "))
}

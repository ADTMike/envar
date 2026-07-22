# envar

A Go library for loading configuration from multiple file formats and binding environment variables to struct fields. Includes a code generator (`envgen`) for producing typed Go structs from config files.

## Features

- **Multi-format support**: `.env`, JSON, YAML, TOML, INI, XML
- **Struct binding**: map env vars to Go structs via `env:"..."` tags
- **Nested struct mapping**: hierarchical configs → nested Go structs
- **Code generation**: generate typed Go structs from config files (`envgen` CLI + library)
- **Type conversion**: `string`, `int*`, `uint*`, `bool`, `float*`, `complex*`, `time.Duration`, `[]string`
- **Variable interpolation**: `${VAR_NAME}` with recursive resolution
- **`.env` glob**: auto-discover `.env*` files with last-write-wins priority
- **Thread-safe**: concurrent file loading with `sync.Mutex`
- **Error aggregation**: collects all errors from parallel file loads
- **Convention over configuration**: sensible defaults, minimal options

## Installation

```bash
go get github.com/ADTMike/envar
```

For the code generator CLI:

```bash
go install github.com/ADTMike/envar/cmd/envgen@latest
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/ADTMike/envar"
)

type Config struct {
    Database struct {
        Host string `env:"DATABASE_HOST"`
        Port int    `env:"DATABASE_PORT"`
    }
    Server struct {
        Timeout time.Duration `env:"SERVER_TIMEOUT"`
    }
    Debug bool `env:"DEBUG"`
}

func main() {
    var config Config

    if err := envar.New().Bind(&config, "config.yaml"); err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Config: %+v\n", config)
}
```

## API Reference

### Envar Interface

```go
type Envar interface {
    // Load reads config files and sets env vars in the process via os.Setenv.
    Load(paths ...string) error

    // Bind reads config files and populates struct fields via env tags.
    // Does NOT call os.Setenv by default (pure, no side effects).
    Bind(target interface{}, paths ...string) error

    // LoadAndBind sets env vars AND populates struct fields.
    LoadAndBind(target interface{}, paths ...string) error
}
```

### Constructor

```go
cfg := envar.New()                                // defaults
cfg := envar.New(envar.WithSetEnv(true))          // Bind also calls os.Setenv
cfg := envar.New(envar.Required("PORT", "HOST")) // fail if vars missing
cfg := envar.New(envar.WithPrefix("APP_"))       // only bind APP_* vars
```

### Options

| Option | Description | Default |
|--------|-------------|---------|
| `WithSetEnv(true)` | Bind also calls `os.Setenv` | `false` |
| `Required(fields...)` | Error if env vars are missing | none |
| `WithPrefix(prefix)` | Only bind vars with this prefix | none |

### Error Handling

When multiple files fail to load, envar returns an `*Errors` value containing all errors:

```go
var errs *envar.Errors
if errors.As(err, &errs) {
    for _, e := range errs.Errors {
        fmt.Println(e)
    }
}
```

## Supported Formats

| Format | Extensions | Notes |
|--------|-----------|-------|
| **dotenv** | `.env`, `.env.*` | Primary format, `KEY=VALUE` |
| **JSON** | `.json` | Nested objects supported |
| **YAML** | `.yaml`, `.yml` | Nested objects supported |
| **TOML** | `.toml` | Sections map to nested structs |
| **INI** | `.ini`, `.conf` | Sections map to nested structs |
| **XML** | `.xml` | Elements map to nested structs |

### Auto-Detection

Format is detected by file extension automatically:

```go
cfg.Bind(&config, "config.json")   // JSON
cfg.Bind(&config, "config.yaml")   // YAML
cfg.Bind(&config, "config.toml")   // TOML
cfg.Bind(&config, ".env.local")    // dotenv
```

### Nested Struct Mapping

All formats support hierarchical → nested struct mapping:

```yaml
database:
  host: localhost
  port: 5432
```

```go
type Config struct {
    Database struct {
        Host string `env:"DATABASE_HOST"`
        Port int    `env:"DATABASE_PORT"`
    }
}
```

Deeply nested structures map recursively:

```yaml
database:
  primary:
    host: db-primary.local
    port: 5432
  replica:
    host: db-replica.local
    port: 5433
```

```go
type Config struct {
    Database struct {
        Primary struct {
            Host string `env:"DATABASE_PRIMARY_HOST"`
            Port int    `env:"DATABASE_PRIMARY_PORT"`
        }
        Replica struct {
            Host string `env:"DATABASE_REPLICA_HOST"`
            Port int    `env:"DATABASE_REPLICA_PORT"`
        }
    }
}
```

## `.env` Glob

When no path is specified, envar globs `.env*` in the current directory:

```
.env              ← loaded first (lowest priority)
.env.local        ← overrides .env
.env.production   ← overrides both (highest priority)
```

## Supported Types

| Type | Example |
|------|---------|
| `string` | `hello` |
| `int`, `int8`, `int16`, `int32`, `int64` | `42` |
| `uint`, `uint8`, `uint16`, `uint32`, `uint64` | `42` |
| `bool` | `true`, `false`, `1`, `0` |
| `float32`, `float64` | `3.14` |
| `complex64`, `complex128` | `(1+2i)` |
| `time.Duration` | `30s`, `5m`, `1h` |
| `[]string` | `a,b,c` |

## Variable Interpolation

```env
DB_HOST=localhost
DB_PORT=5432
DB_URL=postgres://${DB_HOST}:${DB_PORT}/mydb
```

Interpolation resolves recursively up to 10 levels deep.

## Code Generation

Generate Go config structs from config files (like sqlc for SQL).

### CLI Tool (envgen)

```bash
# Generate from config file
envgen generate --input config.yaml

# Custom struct and package
envgen generate --input config.json --struct AppConfig --package config

# Custom output directory
envgen generate --input config.toml --output ./gen
```

### Library

```go
import "github.com/ADTMike/envar/generate"

output, err := generate.Generate(
    generate.WithInput("config.yaml"),
    generate.WithStructName("AppConfig"),
    generate.WithPackage("config"),
)
os.WriteFile("config.go", output, 0644)
```

### CLI Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--input` | required | Input config file path |
| `--output` | `.` | Output directory |
| `--file` | `<struct_snake>.go` | Output file name |
| `--struct` | `Config` | Struct name |
| `--package` | from output dir | Package name |
| `--env-tag` | `true` | Generate env tags |
| `--yaml-tag` | `true` | Generate yaml tags |
| `--json-tag` | `true` | Generate json tags |
| `--toml-tag` | `true` | Generate toml tags |
| `--default-tag` | `true` | Generate default tags |

### Example

Input (`config.yaml`):
```yaml
database:
  host: localhost
  port: 5432
  ssl: true
server:
  timeout: 30s
```

Generated (`config.go`):
```go
// Code generated by envgen. DO NOT EDIT.

package config

import "time"

type Config struct {
    Database struct {
        Host string `env:"DATABASE_HOST" yaml:"host" json:"host" toml:"host" default:"localhost"`
        Port int    `env:"DATABASE_PORT" yaml:"port" json:"port" toml:"port" default:"5432"`
        SSL  bool   `env:"DATABASE_SSL" yaml:"ssl" json:"ssl" toml:"ssl" default:"true"`
    } `yaml:"database" json:"database" toml:"database"`
    Server struct {
        Timeout time.Duration `env:"SERVER_TIMEOUT" yaml:"timeout" json:"timeout" toml:"timeout" default:"30s"`
    } `yaml:"server" json:"server" toml:"server"`
}
```

## Examples

See the [`examples/`](examples/) directory for complete, runnable examples:

| Example | Description |
|---------|-------------|
| [`basic`](examples/basic/) | Minimal `.env` binding |
| [`multiformat`](examples/multiformat/) | JSON, YAML, TOML binding |
| [`nested`](examples/nested/) | Deeply nested struct mapping |
| [`options`](examples/options/) | `WithSetEnv`, `Required`, `WithPrefix` |
| [`codegen`](examples/codegen/) | Generate Go structs from config |

## Architecture

```
envar/
├── envar.go          Core interface, options, struct binding
├── load.go           .env file parsing and variable interpolation
├── convert.go        String → Go type conversion
├── parsers/          Format parsers (dotenv, JSON, YAML, TOML, INI, XML)
│   └── parser.go     Parser interface, registry, Flatten()
├── generate/         Code generation library
│   ├── generate.go   Generate() function and options
│   └── template.go   Go code template rendering
├── cmd/envgen/       CLI tool for code generation
└── examples/         Runnable examples
```

## Contributing

1. Clone the repo
2. Run tests: `go test ./... -race`
3. Run linter: `golangci-lint run`
4. Submit a PR

## License

MIT

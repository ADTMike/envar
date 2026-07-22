// Multi-format example: binding config from JSON, YAML, and TOML files.
// Envar auto-detects format by file extension.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/ADTMike/envar"
)

// Config demonstrates nested struct mapping.
// Hierarchical formats (JSON, YAML, TOML) map to nested structs.
type Config struct {
	Database struct {
		Host string `env:"DATABASE_HOST"`
		Port int    `env:"DATABASE_PORT"`
		Name string `env:"DATABASE_NAME"`
	}
	Server struct {
		Host    string        `env:"SERVER_HOST"`
		Port    int           `env:"SERVER_PORT"`
		Timeout time.Duration `env:"SERVER_TIMEOUT"`
	}
	Debug bool `env:"DEBUG"`
}

func main() {
	// Bind from YAML (works the same for JSON and TOML).
	var yamlConfig Config
	if err := envar.New().Bind(&yamlConfig, "config.yaml"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("YAML: %+v\n", yamlConfig)

	// Bind from JSON
	var jsonConfig Config
	if err := envar.New().Bind(&jsonConfig, "config.json"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %+v\n", jsonConfig)

	// Bind from TOML
	var tomlConfig Config
	if err := envar.New().Bind(&tomlConfig, "config.toml"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("TOML: %+v\n", tomlConfig)
}

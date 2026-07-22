// Basic example: loading a .env file and binding to a struct.
package main

import (
	"fmt"
	"log"

	"github.com/ADTMike/envar"
)

// Config defines the structure for our environment variables.
// Each field is tagged with `env:"VAR_NAME"` to map to the .env key.
type Config struct {
	DatabaseURL string `env:"DATABASE_URL"`
	Port        int    `env:"PORT"`
	Debug       bool   `env:"DEBUG"`
}

func main() {
	var config Config

	// Create a new envar instance with default settings.
	// Bind reads .env files and populates the struct.
	// By default, Bind does NOT call os.Setenv (pure, no side effects).
	if err := envar.New().Bind(&config); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Database URL: %s\n", config.DatabaseURL)
	fmt.Printf("Port: %d\n", config.Port)
	fmt.Printf("Debug: %v\n", config.Debug)
}

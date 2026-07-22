// Options example: using WithSetEnv, Required, and WithPrefix.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ADTMike/envar"
)

// Config defines the structure for our environment variables.
type Config struct {
	Host   string `env:"APP_HOST"`
	Port   string `env:"APP_PORT"`
	Secret string `env:"APP_SECRET"`
}

func main() {
	// Option 1: Required — fail if a variable is missing.
	// This is useful for critical config that must be set.
	fmt.Println("--- Required option ---")
	e1 := envar.New(envar.Required("APP_SECRET"))
	var cfg1 Config
	if err := e1.Bind(&cfg1); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Secret: %s\n", cfg1.Secret)

	// Option 2: WithPrefix — only bind variables with a specific prefix.
	// Useful when multiple apps share the same process.
	fmt.Println("\n--- WithPrefix option ---")
	e2 := envar.New(envar.WithPrefix("APP_"))
	var cfg2 Config
	if err := e2.Bind(&cfg2); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Host: %s, Port: %s\n", cfg2.Host, cfg2.Port)

	// Option 3: WithSetEnv — Bind also calls os.Setenv.
	// Useful when other code reads env vars directly.
	fmt.Println("\n--- WithSetEnv option ---")
	e3 := envar.New(envar.WithSetEnv(true))
	var cfg3 Config
	if err := e3.Bind(&cfg3); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Secret from os.Getenv: %s\n", os.Getenv("APP_SECRET"))
}

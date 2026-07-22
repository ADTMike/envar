// Code generation example: generating Go structs from a config file.
// This uses the generate library directly (not the CLI tool).
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ADTMike/envar/generate"
)

func main() {
	// Generate a Go struct from config.yaml.
	output, err := generate.Generate(
		generate.WithInput("config.yaml"),
		generate.WithStructName("Config"),
		generate.WithPackage("main"),
		generate.WithOutputDir("."),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Write the generated code to a file.
	if err := os.WriteFile("config.go", output, 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Generated config.go")
}

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ADTMike/envar/generate"
)

func main() {
	input := flag.String("input", "", "Input config file path")
	outputDir := flag.String("output", ".", "Output directory")
	outputFile := flag.String("file", "", "Output file name (default: <struct_snake>.go)")
	structName := flag.String("struct", "Config", "Struct name")
	pkgName := flag.String("package", "", "Package name (default: from output dir)")
	envTag := flag.Bool("env-tag", true, "Generate env tags")
	yamlTag := flag.Bool("yaml-tag", true, "Generate yaml tags")
	jsonTag := flag.Bool("json-tag", true, "Generate json tags")
	tomlTag := flag.Bool("toml-tag", true, "Generate toml tags")
	defaultTag := flag.Bool("default-tag", true, "Generate default tags")

	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "error: --input is required")
		flag.Usage()
		os.Exit(1)
	}

	opts := []generate.GenerateOption{
		generate.WithInput(*input),
		generate.WithOutputDir(*outputDir),
		generate.WithStructName(*structName),
		generate.WithEnvTag(*envTag),
		generate.WithYAMLTag(*yamlTag),
		generate.WithJSONTag(*jsonTag),
		generate.WithTOMLTag(*tomlTag),
		generate.WithDefaultTag(*defaultTag),
	}

	if *pkgName != "" {
		opts = append(opts, generate.WithPackage(*pkgName))
	}

	output, err := generate.Generate(opts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if *outputFile == "" {
		*outputFile = toSnakeCase(*structName) + ".go"
	}

	outPath := filepath.Join(*outputDir, *outputFile)
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "error creating output directory: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outPath, output, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "error writing output file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s\n", outPath)
}

func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, r+32)
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

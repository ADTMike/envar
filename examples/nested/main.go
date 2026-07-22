// Nested struct example: deeply nested config maps to nested structs.
// This demonstrates how hierarchical YAML/JSON/TOML maps to Go structs.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/ADTMike/envar"
)

// App holds application-level settings.
type App struct {
	Name    string `env:"APP_NAME"`
	Version string `env:"APP_VERSION"`
}

// Database holds database connection settings.
type Database struct {
	Host string `env:"DATABASE_HOST"`
	Port int    `env:"DATABASE_PORT"`
	Name string `env:"DATABASE_NAME"`
}

// Cache holds cache settings.
type Cache struct {
	Host string        `env:"CACHE_HOST"`
	Port int           `env:"CACHE_PORT"`
	TTL  time.Duration `env:"CACHE_TTL"`
}

// Config demonstrates deeply nested struct mapping.
type Config struct {
	App      App
	Database struct {
		Primary Database
		Replica Database
	}
	Cache struct {
		Redis Cache
	}
}

func main() {
	var config Config

	// Bind reads the YAML file and populates the nested struct hierarchy.
	// DATABASE_HOST maps to config.Database.Primary.Host automatically.
	if err := envar.New().Bind(&config, "config.yaml"); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("App: %s v%s\n", config.App.Name, config.App.Version)
	fmt.Printf("Primary DB: %s:%d (%s)\n", config.Database.Primary.Host, config.Database.Primary.Port, config.Database.Primary.Name)
	fmt.Printf("Replica DB: %s:%d (%s)\n", config.Database.Replica.Host, config.Database.Replica.Port, config.Database.Replica.Name)
	fmt.Printf("Redis: %s:%d (TTL: %v)\n", config.Cache.Redis.Host, config.Cache.Redis.Port, config.Cache.Redis.TTL)
}

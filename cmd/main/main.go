package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"plugin-system/internal/plugin"
)

func main() {
	pluginDir := "build"
	if len(os.Args) > 1 {
		pluginDir = os.Args[1]
	}

	log.SetPrefix("[plugin-system] ")

	// Discover plugins
	absDir, _ := filepath.Abs(pluginDir)
	files, err := plugin.Discover(absDir)
	if err != nil {
		log.Fatalf("Discover: %v", err)
	}
	if len(files) == 0 {
		log.Fatalf("No .so files found in %s", absDir)
	}
	log.Printf("Found %d plugin(s) in %s", len(files), absDir)

	// Load plugins
	var plugins []*plugin.LoadedPlugin
	for _, f := range files {
		lp := plugin.Load(absDir, f)
		if lp.LoadErr != nil {
			log.Printf("WARN: skip %s: %v", f, lp.LoadErr)
			continue
		}
		log.Printf("Loaded: %s v%s", lp.Plugin.Name(), lp.Plugin.Version())
		plugins = append(plugins, lp)
	}

	if len(plugins) == 0 {
		log.Fatal("No plugins loaded successfully")
	}

	// Prepare input
	input := map[string]interface{}{
		"message": "hello plugin system",
		"numbers": []interface{}{10.0, 20.0, 30.0},
		"source":  "main-program",
	}

	// Execute all plugins
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("  Plugin Execution Results")
	fmt.Println(strings.Repeat("=", 50))

	start := time.Now()
	for _, lp := range plugins {
		fmt.Printf("\n[%s v%s]\n", lp.Plugin.Name(), lp.Plugin.Version())

		t0 := time.Now()
		output, err := lp.Plugin.Run(input)
		elapsed := time.Since(t0)

		if err != nil {
			fmt.Printf("  FAIL (%v): %v\n", elapsed, err)
			continue
		}
		fmt.Printf("  OK (%v)\n", elapsed)
		for k, v := range output {
			fmt.Printf("    %s: %v\n", k, v)
		}
	}

	fmt.Printf("\nTotal: %v\n", time.Since(start))
}

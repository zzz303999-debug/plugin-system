package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"plugin-system/internal/plugin"
)

func main() {
	pluginDir := flag.String("dir", "build", "Directory containing .so plugin files")
	configFile := flag.String("config", "config/plugins.json", "Path to plugin configuration file")
	listFlag := flag.Bool("list", false, "List all plugins and exit")
	enableFlag := flag.String("enable", "", "Enable a plugin by name")
	disableFlag := flag.String("disable", "", "Disable a plugin by name")
	watchFlag := flag.Bool("watch", false, "Watch for plugin changes and execute (hot loading demo)")
	flag.Parse()

	log.SetPrefix("[plugin-system] ")
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)

	// Resolve absolute paths
	absDir, err := filepath.Abs(*pluginDir)
	if err != nil {
		log.Fatalf("resolve plugin dir: %v", err)
	}

	// Load configuration
	cfg, err := plugin.LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// Initialize manager and load all plugins
	mgr := plugin.NewManager(absDir, cfg)
	if err := mgr.LoadAll(); err != nil {
		log.Fatalf("load plugins: %v", err)
	}

	// --- CLI commands ---

	if *listFlag {
		printPluginList(mgr)
		return
	}

	if *enableFlag != "" {
		if err := mgr.Enable(*enableFlag); err != nil {
			log.Fatalf("enable: %v", err)
		}
		fmt.Printf("Plugin %q enabled.\n", *enableFlag)
		return
	}

	if *disableFlag != "" {
		if err := mgr.Disable(*disableFlag); err != nil {
			log.Fatalf("disable: %v", err)
		}
		fmt.Printf("Plugin %q disabled.\n", *disableFlag)
		return
	}

	if *watchFlag {
		fmt.Println("Watching for plugin changes... (Ctrl+C to stop)")
		for {
			if err := mgr.LoadAll(); err != nil {
				log.Printf("Reload error: %v", err)
			}
			executeAll(mgr)
			time.Sleep(5 * time.Second)
		}
	}

	// --- Default: execute all enabled plugins ---
	executeAll(mgr)
}

func executeAll(mgr *plugin.Manager) {
	input := map[string]interface{}{
		"message": "hello plugin system",
		"numbers": []interface{}{10.0, 20.0, 30.0},
		"source":  "main-program",
	}

	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("  Plugin Execution (Concurrent with 5s timeout)")
	fmt.Println(strings.Repeat("=", 50))

	results := mgr.RunAll(context.Background(), input, 5*time.Second)

	for _, res := range results {
		fmt.Printf("\n[%s v%s]\n", res.Name, res.Version)
		if res.Error != "" {
			fmt.Printf("  FAIL (%v): %v\n", res.Elapsed, res.Error)
		} else {
			fmt.Printf("  OK (%v)\n", res.Elapsed)
			for k, v := range res.Data {
				fmt.Printf("    %s: %v\n", k, v)
			}
		}
	}
	fmt.Println(strings.Repeat("-", 50))
}

func printPluginList(mgr *plugin.Manager) {
	infos := mgr.ListInfos()
	fmt.Println("\nLoaded Plugins:")
	fmt.Println(strings.Repeat("-", 50))
	for _, info := range infos {
		marker := "✓"
		switch info.State {
		case plugin.StateDisabled:
			marker = "✗"
		case plugin.StateError:
			marker = "⚠"
		}
		fmt.Printf("  %s %-15s v%-8s [%s]\n", marker, info.Name, info.Version, info.State)
		if info.Error != "" {
			fmt.Printf("    Error: %s\n", info.Error)
		}
	}
	fmt.Println()
}

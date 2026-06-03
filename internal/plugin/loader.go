package plugin

import (
	"fmt"
	"os"
	goplugin "plugin"
	"sort"
	"strings"

	"plugin-system/pkg/pluginapi"
)

// State represents the current state of a loaded plugin.
type State string

const (
	StateEnabled  State = "enabled"
	StateDisabled State = "disabled"
	StateError    State = "error"
)

// LoadedPlugin wraps a pluginapi.Plugin with its runtime metadata.
type LoadedPlugin struct {
	Plugin   pluginapi.Plugin
	FilePath string
	State    State
	LoadErr  error // non-nil if the plugin failed to load
}

// Info returns a human-readable summary of the plugin.
type Info struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	State   State  `json:"state"`
	File    string `json:"file"`
	Error   string `json:"error,omitempty"`
}

// Info returns the plugin metadata.
func (lp *LoadedPlugin) Info() Info {
	name := "<unknown>"
	version := "<unknown>"
	if lp.Plugin != nil {
		name = lp.Plugin.Name()
		version = lp.Plugin.Version()
	}
	info := Info{
		Name:    name,
		Version: version,
		State:   lp.State,
	}
	if lp.LoadErr != nil {
		info.Error = lp.LoadErr.Error()
	}
	return info
}

// Discover finds all .so files in the given directory, sorted by name.
func Discover(dir string) ([]string, error) {
	names, err := readDirNames(dir)
	if err != nil {
		return nil, fmt.Errorf("discover plugins in %s: %w", dir, err)
	}

	var files []string
	for _, name := range names {
		if strings.HasSuffix(name, ".so") {
			files = append(files, name)
		}
	}
	return files, nil
}

// Load opens a .so file and extracts the exported "Plugin" symbol.
// Returns a LoadedPlugin with State=StateEnabled on success,
// or State=StateError with LoadErr set on failure.
func Load(dir, filename string) *LoadedPlugin {
	fullPath := dir + "/" + filename

	p, err := goplugin.Open(fullPath)
	if err != nil {
		return &LoadedPlugin{
			FilePath: fullPath,
			State:    StateError,
			LoadErr:  fmt.Errorf("open plugin: %w", err),
		}
	}

	sym, err := p.Lookup("Plugin")
	if err != nil {
		return &LoadedPlugin{
			FilePath: fullPath,
			State:    StateError,
			LoadErr:  fmt.Errorf("lookup symbol 'Plugin': %w", err),
		}
	}

	// Go plugin returns a *T for interface-typed exported symbols.
	// Try direct interface assertion first, then *interface.
	plg, ok := sym.(pluginapi.Plugin)
	if !ok {
		if pplg, ok2 := sym.(*pluginapi.Plugin); ok2 {
			plg, ok = *pplg, true
		}
	}
	if !ok {
		return &LoadedPlugin{
			FilePath: fullPath,
			State:    StateError,
			LoadErr:  fmt.Errorf("symbol 'Plugin' is %T, not pluginapi.Plugin", sym),
		}
	}

	return &LoadedPlugin{
		Plugin:   plg,
		FilePath: fullPath,
		State:    StateEnabled,
	}
}

// readDirNames returns sorted filenames in the given directory.
func readDirNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

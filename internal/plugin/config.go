package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// ConfigEntry represents one plugin's persisted state in plugins.json.
type ConfigEntry struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// Config manages plugin enable/disable state persisted in a JSON file.
// It is safe for concurrent use.
type Config struct {
	mu       sync.RWMutex
	filePath string
	entries  map[string]*ConfigEntry
}

// LoadConfig reads plugin configuration from a JSON file.
// Returns an empty config if the file does not exist.
func LoadConfig(filePath string) (*Config, error) {
	cfg := &Config{
		filePath: filePath,
		entries:  make(map[string]*ConfigEntry),
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // fresh start, no config yet
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	var list []ConfigEntry
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	for i := range list {
		cfg.entries[list[i].Name] = &list[i]
	}
	return cfg, nil
}

// Save persists the current configuration to disk as JSON.
func (c *Config) Save() error {
	c.mu.RLock()
	list := make([]ConfigEntry, 0, len(c.entries))
	for _, e := range c.entries {
		list = append(list, *e)
	}
	c.mu.RUnlock()

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.filePath, data, 0644)
}

// IsEnabled returns true if the named plugin should be enabled.
// Plugins not in the config default to enabled (opt-in model).
func (c *Config) IsEnabled(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[name]
	return !ok || e.Enabled
}

// SetEnabled updates the enabled state and persists.
func (c *Config) SetEnabled(name string, enabled bool) error {
	c.mu.Lock()
	c.entries[name] = &ConfigEntry{Name: name, Enabled: enabled}
	c.mu.Unlock()
	return c.Save()
}

// EnsureExists adds a plugin entry if one does not exist (defaults to enabled).
func (c *Config) EnsureExists(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[name]; !ok {
		c.entries[name] = &ConfigEntry{Name: name, Enabled: true}
	}
}

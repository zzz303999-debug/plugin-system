// Package pluginapi defines the public Plugin interface.
// All plugins must implement this interface.
// The main program uses this interface to interact with plugins
// without knowing their concrete types.
package pluginapi

// Plugin is the unified interface that every plugin must implement.
// Plugins are compiled as .so files and loaded dynamically at runtime.
// Each .so file must export a symbol named "Plugin" of this type.
//
// Usage in plugin code:
//
//	package main
//
//	import "plugin-system/pkg/pluginapi"
//
//	var Plugin pluginapi.Plugin = &MyPlugin{}
//
//	type MyPlugin struct{}
//	func (p *MyPlugin) Name() string { return "my-plugin" }
//	func (p *MyPlugin) Version() string { return "1.0.0" }
//	func (p *MyPlugin) Run(data map[string]interface{}) (map[string]interface{}, error) { ... }
type Plugin interface {
	// Name returns the unique name of this plugin.
	Name() string

	// Version returns the semantic version of this plugin.
	Version() string

	// Run executes the plugin's logic with the given input data.
	// It returns the processed output or an error if execution fails.
	// Implementations must handle nil or empty input gracefully.
	Run(data map[string]interface{}) (map[string]interface{}, error)
}

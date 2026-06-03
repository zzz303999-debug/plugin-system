// Example plugin: demonstrates the plugin contract.
// Build with: go build -buildmode=plugin -o build/example.so ./plugins/example/
package main

import (
	"strings"

	"plugin-system/pkg/pluginapi"
)

// Plugin is the exported symbol the loader looks for.
var Plugin pluginapi.Plugin = &ExamplePlugin{}

type ExamplePlugin struct{}

func (p *ExamplePlugin) Name() string    { return "example" }
func (p *ExamplePlugin) Version() string { return "1.0.0" }

func (p *ExamplePlugin) Run(data map[string]interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	if msg, ok := data["message"].(string); ok {
		result["original"] = msg
		result["uppercased"] = strings.ToUpper(msg)
		result["length"] = len(msg)
	}

	if nums, ok := data["numbers"].([]interface{}); ok {
		sum := 0.0
		for _, n := range nums {
			switch v := n.(type) {
			case float64:
				sum += v
			case int:
				sum += float64(v)
			}
		}
		result["sum"] = sum
		result["count"] = len(nums)
	}

	result["processed_by"] = p.Name()
	return result, nil
}

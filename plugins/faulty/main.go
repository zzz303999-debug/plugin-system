package main

import (
	"fmt"
	"plugin-system/pkg/pluginapi"
)

var Plugin pluginapi.Plugin = &FaultyPlugin{}

type FaultyPlugin struct{}

func (p *FaultyPlugin) Name() string    { return "faulty" }
func (p *FaultyPlugin) Version() string { return "0.0.1" }

func (p *FaultyPlugin) Run(data map[string]interface{}) (map[string]interface{}, error) {
	if fail, ok := data["should_fail"].(bool); ok && fail {
		return nil, fmt.Errorf("intentional error")
	}
	
	// Panic for error isolation test
	panic("something went horribly wrong in faulty plugin")
}

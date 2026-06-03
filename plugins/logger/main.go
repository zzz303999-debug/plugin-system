package main

import (
	"log"
	"time"

	"plugin-system/pkg/pluginapi"
)

var Plugin pluginapi.Plugin = &LoggerPlugin{}

type LoggerPlugin struct{}

func (p *LoggerPlugin) Name() string    { return "logger" }
func (p *LoggerPlugin) Version() string { return "1.0.1" }

func (p *LoggerPlugin) Run(data map[string]interface{}) (map[string]interface{}, error) {
	log.Printf("[logger] processing data: %v", data)
	
	// Simulate some work
	time.Sleep(500 * time.Millisecond)

	return map[string]interface{}{
		"status": "logged",
		"time":   time.Now().Format(time.RFC3339),
	}, nil
}

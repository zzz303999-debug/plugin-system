.PHONY: all build plugins run clean

# Output directory for plugins
BUILD_DIR=build
PLUGIN_DIR=plugins

all: build plugins

build:
	go build -o plugin-system ./cmd/main/main.go

plugins:
	mkdir -p $(BUILD_DIR)
	go build -buildmode=plugin -o $(BUILD_DIR)/example.so ./$(PLUGIN_DIR)/example/main.go
	go build -buildmode=plugin -o $(BUILD_DIR)/logger.so ./$(PLUGIN_DIR)/logger/main.go
	go build -buildmode=plugin -o $(BUILD_DIR)/faulty.so ./$(PLUGIN_DIR)/faulty/main.go

run: all
	./plugin-system -dir $(BUILD_DIR)

list: all
	./plugin-system -dir $(BUILD_DIR) -list

clean:
	rm -rf $(BUILD_DIR)
	rm -f plugin-system

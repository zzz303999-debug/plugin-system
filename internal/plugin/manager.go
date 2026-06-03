package plugin

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"
)

// ExecutionResult represents the outcome of a single plugin execution.
type ExecutionResult struct {
	Name    string                 `json:"name"`
	Version string                 `json:"version"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   string                 `json:"error,omitempty"`
	Elapsed time.Duration          `json:"elapsed"`
}

// Manager orchestrates plugin discovery, loading, and lifecycle.
// It applies configuration (enabled/disabled) and provides
// thread-safe access to loaded plugins.
type Manager struct {
	mu      sync.RWMutex
	cfg     *Config
	dir     string
	plugins map[string]*LoadedPlugin
}

// NewManager creates a Manager that loads .so plugins from dir
// and applies configuration from cfg.
func NewManager(dir string, cfg *Config) *Manager {
	return &Manager{
		cfg:     cfg,
		dir:     dir,
		plugins: make(map[string]*LoadedPlugin),
	}
}

// LoadAll discovers all .so files, loads each one, and applies config state.
// Failed plugins are recorded with StateError but do not block the rest.
func (m *Manager) LoadAll() error {
	files, err := Discover(m.dir)
	if err != nil {
		return fmt.Errorf("manager discover: %w", err)
	}

	log.Printf("manager: discovered %d plugin file(s)", len(files))

	for _, f := range files {
		lp := Load(m.dir, f)

		if lp.LoadErr != nil {
			log.Printf("manager: WARN %s: %v", f, lp.LoadErr)
		} else {
			log.Printf("manager: loaded %s v%s", lp.Plugin.Name(), lp.Plugin.Version())
			m.cfg.EnsureExists(lp.Plugin.Name())
		}

		// Apply enabled/disabled from config
		if lp.Plugin != nil && !m.cfg.IsEnabled(lp.Plugin.Name()) {
			lp.State = StateDisabled
		}

		m.mu.Lock()
		m.plugins[lp.Plugin.Name()] = lp
		m.mu.Unlock()
	}

	// Persist any new plugins discovered
	if err := m.cfg.Save(); err != nil {
		log.Printf("manager: WARN save config: %v", err)
	}

	return nil
}

// GetEnabled returns plugins that are in StateEnabled.
func (m *Manager) GetEnabled() []*LoadedPlugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out []*LoadedPlugin
	for _, lp := range m.plugins {
		if lp.State == StateEnabled && lp.Plugin != nil {
			out = append(out, lp)
		}
	}
	return out
}

// GetAll returns all loaded plugins (including disabled/error).
func (m *Manager) GetAll() []*LoadedPlugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]*LoadedPlugin, 0, len(m.plugins))
	for _, lp := range m.plugins {
		out = append(out, lp)
	}
	return out
}

// Enable sets a plugin to enabled and persists the change.
func (m *Manager) Enable(name string) error {
	m.mu.Lock()
	lp, ok := m.plugins[name]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("plugin %q not found", name)
	}
	if lp.Plugin == nil {
		return fmt.Errorf("plugin %q has load error, cannot enable", name)
	}
	lp.State = StateEnabled
	return m.cfg.SetEnabled(name, true)
}

// Disable sets a plugin to disabled and persists the change.
func (m *Manager) Disable(name string) error {
	m.mu.Lock()
	lp, ok := m.plugins[name]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("plugin %q not found", name)
	}
	lp.State = StateDisabled
	return m.cfg.SetEnabled(name, false)
}

// ListInfos returns metadata for all loaded plugins.
func (m *Manager) ListInfos() []Info {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]Info, 0, len(m.plugins))
	for _, lp := range m.plugins {
		out = append(out, lp.Info())
	}
	return out
}

// RunAll executes all enabled plugins concurrently with a timeout.
// It catches panics in plugins to ensure error isolation.
func (m *Manager) RunAll(ctx context.Context, data map[string]interface{}, timeout time.Duration) []ExecutionResult {
	enabled := m.GetEnabled()
	results := make([]ExecutionResult, len(enabled))
	var wg sync.WaitGroup

	for i, lp := range enabled {
		wg.Add(1)
		go func(idx int, p *LoadedPlugin) {
			defer wg.Done()
			results[idx] = m.runPlugin(ctx, p, data, timeout)
		}(i, lp)
	}

	wg.Wait()
	return results
}

func (m *Manager) runPlugin(ctx context.Context, lp *LoadedPlugin, data map[string]interface{}, timeout time.Duration) (res ExecutionResult) {
	res.Name = lp.Plugin.Name()
	res.Version = lp.Plugin.Version()

	// Setup timeout context if provided
	runCtx := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	start := time.Now()
	done := make(chan struct{})

	var output map[string]interface{}
	var err error

	go func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
			}
			close(done)
		}()
		output, err = lp.Plugin.Run(data)
	}()

	select {
	case <-done:
		res.Elapsed = time.Since(start)
		if err != nil {
			res.Error = err.Error()
		} else {
			res.Data = output
		}
	case <-runCtx.Done():
		res.Elapsed = time.Since(start)
		res.Error = fmt.Sprintf("execution timed out: %v", runCtx.Err())
	}

	return res
}

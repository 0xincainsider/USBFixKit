package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"plugin"
	"sync"

	"github.com/incainsider/forensicUSB/pkg/logger"
)

// Manager handles plugin lifecycle including discovery, loading, and execution.
type Manager struct {
	mu       sync.RWMutex
	plugins  map[string]Plugin
	enabled  bool
	dirs     []string
	log      *logger.Logger
}

// NewManager creates a new PluginManager.
func NewManager(enabled bool, dirs []string, log *logger.Logger) *Manager {
	return &Manager{
		plugins: make(map[string]Plugin),
		enabled: enabled,
		dirs:    dirs,
		log:     log,
	}
}

// LoadPlugins discovers and loads all plugins from the configured directories.
func (m *Manager) LoadPlugins() error {
	if !m.enabled {
		m.log.Debug("Plugin system is disabled")
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for _, dir := range m.dirs {
		if err := m.loadFromDir(dir); err != nil {
			m.log.Warnf("Error loading plugins from %s: %v", dir, err)
		}
	}

	m.log.Infof("Loaded %d plugins", len(m.plugins))
	return nil
}

// loadFromDir scans a directory for Go plugin files (.so).
func (m *Manager) loadFromDir(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		m.log.Debugf("Plugin directory does not exist: %s", dir)
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("error reading plugin directory %s: %w", dir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) != ".so" {
			continue
		}

		pluginPath := filepath.Join(dir, entry.Name())
		if err := m.loadPlugin(pluginPath); err != nil {
			m.log.Warnf("Error loading plugin %s: %v", pluginPath, err)
		}
	}

	return nil
}

// loadPlugin loads a single Go plugin from a .so file.
func (m *Manager) loadPlugin(path string) error {
	p, err := plugin.Open(path)
	if err != nil {
		return fmt.Errorf("error opening plugin %s: %w", path, err)
	}

	symPlugin, err := p.Lookup("Plugin")
	if err != nil {
		return fmt.Errorf("plugin %s does not export 'Plugin' symbol: %w", path, err)
	}

	plug, ok := symPlugin.(Plugin)
	if !ok {
		return fmt.Errorf("plugin %s: exported 'Plugin' does not implement plugin.Plugin interface", path)
	}

	name := plug.Name()
	if _, exists := m.plugins[name]; exists {
		return fmt.Errorf("plugin %s already loaded", name)
	}

	// Initialize the plugin
	ctx := &Context{
		ConfigDir: filepath.Join(filepath.Dir(path), "..", "config"),
		PluginDir: filepath.Dir(path),
		DataDir:   filepath.Join(filepath.Dir(path), "data"),
	}

	if err := plug.Initialize(ctx); err != nil {
		return fmt.Errorf("error initializing plugin %s: %w", name, err)
	}

	m.plugins[name] = plug
	m.log.Infof("Loaded plugin: %s v%s (%s)", name, plug.Version(), plug.Type())
	return nil
}

// GetPlugin returns a plugin by name.
func (m *Manager) GetPlugin(name string) (Plugin, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.plugins[name]
	return p, ok
}

// GetPluginsByType returns all plugins of a specific type.
func (m *Manager) GetPluginsByType(pt PluginType) []Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []Plugin
	for _, p := range m.plugins {
		if p.Type() == pt {
			result = append(result, p)
		}
	}
	return result
}

// ListPlugins returns information about all loaded plugins.
func (m *Manager) ListPlugins() []PluginInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	infos := make([]PluginInfo, 0, len(m.plugins))
	for _, p := range m.plugins {
		infos = append(infos, PluginInfo{
			Name:        p.Name(),
			Version:     p.Version(),
			Type:        string(p.Type()),
			Description: p.Description(),
		})
	}
	return infos
}

// ShutdownAll cleanly shuts down all loaded plugins.
func (m *Manager) ShutdownAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, p := range m.plugins {
		if err := p.Shutdown(); err != nil {
			m.log.Warnf("Error shutting down plugin %s: %v", name, err)
		} else {
			m.log.Debugf("Plugin %s shut down successfully", name)
		}
	}
}

// PluginInfo holds metadata about a loaded plugin.
type PluginInfo struct {
	Name        string `json:"name" yaml:"name"`
	Version     string `json:"version" yaml:"version"`
	Type        string `json:"type" yaml:"type"`
	Description string `json:"description" yaml:"description"`
}

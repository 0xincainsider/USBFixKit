# ForensicUSB Plugin System

ForensicUSB supports a plugin system for extending its functionality. Plugins are compiled as Go shared libraries (`.so` files) and loaded at runtime.

## Plugin Types

| Type | Interface | Purpose |
|------|-----------|---------|
| `analyzer` | `AnalyzerPlugin` | Add analysis capabilities to `diagnose` |
| `recovery` | `RecoveryPlugin` | Add recovery methods to `recover` |
| `output` | (standard `Plugin`) | Add custom output formats |
| `tool` | (standard `Plugin`) | Integrate external tools |
| `hook` | `HookPlugin` | Hook into command lifecycle |

## Creating a Plugin

### 1. Implement the Plugin Interface

```go
package main

import (
    "github.com/incainsider/forensicUSB/internal/plugin"
    "github.com/incainsider/forensicUSB/internal/models"
)

// Must export a "Plugin" symbol
var Plugin MyPlugin

type MyPlugin struct{}

func (p MyPlugin) Name() string        { return "my-analyzer" }
func (p MyPlugin) Version() string     { return "1.0.0" }
func (p MyPlugin) Type() plugin.PluginType { return plugin.TypeAnalyzer }
func (p MyPlugin) Description() string { return "Custom USB analyzer" }

func (p MyPlugin) Initialize(ctx *plugin.Context) error {
    // Setup resources
    return nil
}

func (p MyPlugin) Shutdown() error {
    // Cleanup resources
    return nil
}

// Optional: Implement additional interfaces
func (p MyPlugin) Analyze(device *models.Device) (*models.Diagnosis, error) {
    // Custom analysis logic
    return nil, nil
}
```

### 2. Build the Plugin

```bash
go build -buildmode=plugin -o my-plugin.so .
```

### 3. Install the Plugin

```bash
# Copy to the plugin directory
sudo cp my-plugin.so /etc/forensicUSB/plugins/
# Or locally
cp my-plugin.so ./plugins/
```

### 4. Enable the Plugin

Add to `forensicUSB.yaml`:

```yaml
plugins:
  enabled: true
  allowed:
    - my-analyzer
```

## Plugin API

### Context

The `Initialize` method receives a `*plugin.Context` with:

```go
type Context struct {
    ConfigDir string   // Plugin configuration directory
    PluginDir string   // Plugin data directory
    DataDir   string   // Plugin data storage
    Debug     bool     // Debug mode
}
```

### Standard Plugin Interface

```go
type Plugin interface {
    Name() string
    Version() string
    Type() PluginType
    Description() string
    Initialize(ctx *Context) error
    Shutdown() error
}
```

### Extended Interfaces

```go
type ScannerPlugin interface {
    Plugin
    ScanDevices() ([]models.Device, error)
}

type AnalyzerPlugin interface {
    Plugin
    Analyze(device *models.Device) (*models.Diagnosis, error)
}

type RecoveryPlugin interface {
    Plugin
    Recover(device *models.Device, outputDir string) (*models.RecoveryMetrics, error)
}

type HookPlugin interface {
    Plugin
    BeforeCommand(command string, args []string) error
    AfterCommand(command string, args []string, result error) error
}
```

## Best Practices

1. **Keep plugins focused** — Each plugin should do one thing well
2. **Handle errors gracefully** — Don't crash the host application
3. **Clean up resources** — Implement `Shutdown()` properly
4. **Use the Context** — Don't hardcode paths
5. **Version your plugins** — Use semantic versioning
6. **Log plugin activity** — Use the host logger

## Example Plugins

Check the [examples](examples/) directory for:

- `smart-analyzer` — Enhanced SMART analysis
- `ntfs-recovery` — NTFS-specific recovery
- `json-exporter` — Custom JSON output format

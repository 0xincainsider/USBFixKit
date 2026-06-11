# ForensicUSB Architecture

## Overview

ForensicUSB follows **Clean Architecture** principles with a clear separation of concerns across layers. The architecture is designed for maintainability, testability, and platform extensibility.

```
┌─────────────────────────────────────────────────────────────┐
│                     ENTRY POINT                             │
│              cmd/forensicUSB/main.go                        │
├─────────────────────────────────────────────────────────────┤
│                   INTERFACE ADAPTERS                        │
│                    internal/cli/                            │
│  ┌──────────┬──────────┬──────────┬──────────┬──────────┐  │
│  │  scan.go │diagnose  │ repair   │ recover  │  image   │  │
│  │          │  .go     │  .go     │  .go     │  .go     │  │
│  ├──────────┼──────────┼──────────┼──────────┼──────────┤  │
│  │ mount.go │unmount   │ report   │ root.go  │          │  │
│  │          │  .go     │  .go     │          │          │  │
│  └──────────┴──────────┴──────────┴──────────┴──────────┘  │
├─────────────────────────────────────────────────────────────┤
│                     USE CASES                               │
│                   internal/core/                            │
│  ┌──────────┬──────────┬──────────┬──────────┬──────────┐  │
│  │ scanner/ │diagnoser/│repairer/ │recoverer/│ imager/  │  │
│  │interface │interface │interface │interface │interface │  │
│  │ +linux   │ +linux   │ +linux   │ +linux   │ +linux   │  │
│  ├──────────┼──────────┼──────────┼──────────┼──────────┤  │
│  │ mounter/ │reporter/ │          │          │          │  │
│  │interface │reporter  │          │          │          │  │
│  │ +linux   │  .go     │          │          │          │  │
│  └──────────┴──────────┴──────────┴──────────┴──────────┘  │
├─────────────────────────────────────────────────────────────┤
│                    DOMAIN MODELS                            │
│                   internal/models/                          │
│  ┌──────────┬──────────────┬──────────┐                    │
│  │ device.go│ diagnosis.go │ report.go│                    │
│  └──────────┴──────────────┴──────────┘                    │
├─────────────────────────────────────────────────────────────┤
│                  INFRASTRUCTURE                             │
│  ┌──────────┬──────────┬──────────┬──────────┐             │
│  │ config/  │ plugin/  │pkg/logger│pkg/utils │             │
│  └──────────┴──────────┴──────────┴──────────┘             │
└─────────────────────────────────────────────────────────────┘
```

## Layer Architecture

### 1. Domain Layer (`internal/models/`)

Pure Go structs with no external dependencies. These are the core business entities.

- **Device** — represents a physical USB storage device
- **Diagnosis** — represents the result of a device health check
- **Report** — represents a complete forensic report
- **Partition, Issue, SMARTInfo** — supporting domain objects

**Design decision**: All models use JSON and YAML struct tags for serialization support. They are pure data containers with minimal behavior.

### 2. Use Case Layer (`internal/core/*/`)

Each use case is a separate package following the same pattern:

```
internal/core/scanner/
  ├── interface.go     # Go interface definition
  └── linux.go         # Linux implementation
```

**Pattern**: Each use case has:
- An **interface** defining the contract
- A **platform-specific implementation** (e.g., Linux)
- A **Factory** for platform-appropriate instance creation

**Design decision**: Interfaces are defined by the consumer (in `internal/core/`), not the provider. This follows the Dependency Inversion Principle. Future Windows/macOS implementations simply need to create `windows.go` or `darwin.go` in the same package.

### 3. Interface Adapters Layer (`internal/cli/`)

Cobra command handlers that:
1. Parse CLI arguments and flags
2. Call use case interfaces
3. Format output (text or JSON)

**Design decision**: Each command is a separate file (`scan.go`, `diagnose.go`, etc.). Global state (config, logger) is managed in `root.go`.

### 4. Infrastructure Layer

- **`internal/config/`** — YAML configuration loading with sensible defaults
- **`internal/plugin/`** — Go plugin system (`plugin` package) for extensibility
- **`pkg/logger/`** — Structured logger with levels and JSON support
- **`pkg/utils/`** — Shared utility functions

## Key Architectural Decisions

### Interface-Based External Tool Encapsulation

All interactions with system tools (`lsblk`, `fdisk`, `mount`, `smartctl`, etc.) go through Go interfaces defined in each use case package. This provides:

1. **Testability**: Mock implementations for unit tests
2. **Platform portability**: New platform = new implementation file
3. **Graceful degradation**: Missing tools are detected and reported, not crashed on

Example:
```go
// internal/core/scanner/interface.go
type Scanner interface {
    Scan() ([]Device, error)
    ScanSpecific(devicePath string) (*Device, error)
    GetPartitions(devicePath string) ([]Partition, error)
}
```

### Safe-by-Default Design

- All mount operations default to **read-only**
- All destructive operations require **explicit confirmation**
- **Metadata backup** is created before any repair operation
- `ddrescue` is preferred over `dd` when available (better error handling)

### Plugin System

Plugins implement the `Plugin` interface and are loaded from `.so` files at startup:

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

Plugin types: `analyzer`, `recovery`, `output`, `tool`, `hook`

### Output Flexibility

All commands support both human-readable text output and structured JSON output via the `--json` flag. The JSON output is designed to be machine-parseable for integration with other tools.

## Error Handling Strategy

1. **All errors are wrapped** with context using `fmt.Errorf("context: %w", err)`
2. **Non-fatal errors are logged**, not fatal (e.g., SMART check failure)
3. **Missing external tools** are detected and reported, not crashed on
4. **User input validation** happens at the CLI layer before any operations

## Platform Extension Guide

To add Windows support:

1. Create `internal/core/scanner/windows.go` implementing `Scanner` interface
2. Create `internal/core/diagnoser/windows.go` implementing `Diagnoser` interface
3. Update `Factory` methods to detect platform and return the correct implementation
4. Use Windows APIs (SetupAPI, Win32_DiskDrive) instead of Linux tools

## Security Considerations

- No network communication
- All operations are local
- All actions are logged
- Root privileges required for low-level operations
- Config file permissions should be 0644 or stricter

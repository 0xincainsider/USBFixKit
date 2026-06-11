# ForensicUSB

**Professional-grade CLI tool for forensic analysis, repair, and data recovery of USB storage devices.**

ForensicUSB helps diagnose, repair, and recover data from USB devices that have failed due to power loss, unsafe ejection, filesystem corruption, partition table damage, bad sectors, or interrupted mounts. Designed for system administrators and forensic specialists.

```
                    ╔══════════════════════════╗
                    ║     FORENSIC USB v1.0    ║
                    ║  Data Recovery Toolkit   ║
                    ╚══════════════════════════╝
```

## Features

- **`scan`** — Detect connected USB devices with detailed information
- **`diagnose`** — Comprehensive health diagnosis (partitions, filesystem, SMART, sectors)
- **`repair`** — Safe repair mode with confirmation before destructive actions
- **`recover`** — Data recovery (deleted files, damaged partitions)
- **`image`** — Create forensic disk images (RAW, compressed, verified)
- **`mount`** — Safe read-only mounting for forensic analysis
- **`unmount`** — Safe unmounting
- **`report`** — Generate detailed JSON forensic reports

### Integrations

- **ddrescue** — Advanced device imaging with error handling
- **testdisk** — Partition recovery and undeletion
- **photorec** — File carving recovery
- **smartctl** — SMART health monitoring
- **fsck** — Filesystem integrity checking

## Installation

### From Source

```bash
# Prerequisites: Go 1.21+
git clone https://github.com/incainsider/forensicUSB.git
cd forensicUSB
make build
sudo make install
```

### Using Go Install

```bash
go install github.com/incainsider/forensicUSB/cmd/forensicUSB@latest
```

### Docker

```bash
docker build -t forensicUSB .
docker run --rm -it --privileged forensicUSB scan
```

### Install Dependencies (Recommended)

```bash
# Debian/Ubuntu
sudo apt-get install testdisk smartmontools gddrescue

# Fedora/RHEL
sudo dnf install testdisk smartmontools ddrescue

# Arch Linux
sudo pacman -S testdisk smartmontools ddrescue
```

## Quick Start

```bash
# 1. List connected USB devices
sudo forensicUSB scan

# 2. Diagnose a device
sudo forensicUSB diagnose /dev/sdb

# 3. Create a forensic image backup
sudo forensicUSB image /dev/sdb --output evidence.img --verify

# 4. Recover deleted files
sudo forensicUSB recover /dev/sdb --output recovered_data/

# 5. Generate a JSON report
sudo forensicUSB report /dev/sdb --output reports/
```

## Usage Guide

### `forensicUSB scan`

Detects all connected USB storage devices and displays manufacturer, model, capacity, filesystem, mount status, UUID, and partition information.

```bash
forensicUSB scan
forensicUSB scan --json
```

### `forensicUSB diagnose <device>`

Performs a complete health diagnosis including partition table analysis, filesystem corruption detection, SMART health check, bad sector detection, and filesystem inconsistencies.

```bash
forensicUSB diagnose /dev/sdb
forensicUSB diagnose /dev/sdb --json
```

### `forensicUSB repair <device>`

Safe repair mode. Creates a metadata backup first, then attempts repair with explicit user confirmation before each destructive action.

```bash
forensicUSB repair /dev/sdb
forensicUSB repair /dev/sdb --strategy filesystem
forensicUSB repair /dev/sdb --strategy partition
```

**Strategies:**
- `auto` — Automatic selection based on diagnosis (default)
- `filesystem` — Run fsck on partitions
- `partition` — Attempt partition table repair
- `metadata` — Filesystem metadata reconstruction

### `forensicUSB recover <device>`

Data recovery from damaged devices. Supports multiple recovery tools.

```bash
forensicUSB recover /dev/sdb
forensicUSB recover /dev/sdb --output ./my_data --tool photorec
```

**Tools:**
- `auto` — Automatic tool selection (default)
- `testdisk` — Partition/undelete recovery
- `photorec` — File carving
- `ddrescue` — Raw device recovery

### `forensicUSB image <device>`

Creates a bit-for-bit forensic disk image.

```bash
forensicUSB image /dev/sdb
forensicUSB image /dev/sdb --output evidence.img
forensicUSB image /dev/sdb --compress gzip --verify
```

### `forensicUSB mount <device>`

Mounts a device in safe read-only mode.

```bash
forensicUSB mount /dev/sdb
forensicUSB mount /dev/sdb --partition 1
```

### `forensicUSB unmount <device>`

Safely unmounts all partitions of a device.

```bash
forensicUSB unmount /dev/sdb
```

### `forensicUSB report <device>`

Generates a comprehensive JSON forensic report.

```bash
forensicUSB report /dev/sdb
forensicUSB report /dev/sdb --output ./reports
```

## Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Config file path |
| `--log-level` | Log level: debug, info, warn, error |
| `--json` | JSON output format |
| `--quiet`, `-q` | Suppress non-essential output |
| `--no-color` | Disable color output |
| `--help` | Show help |
| `--version` | Show version |

## Configuration

ForensicUSB uses YAML configuration loaded from:
- `./forensicUSB.yaml`
- `./configs/forensicUSB.yaml`
- `/etc/forensicUSB/forensicUSB.yaml`

See [`configs/forensicUSB.yaml`](configs/forensicUSB.yaml) for all configuration options.

## Architecture

```
cmd/forensicUSB/          Application entry point
internal/
  cli/                    CLI command handlers (Cobra)
  core/                   Business logic (use cases)
    scanner/              USB device detection
    diagnoser/            Device diagnosis
    repairer/             Device repair
    recoverer/            Data recovery
    imager/               Forensic imaging
    mounter/              Device mounting
    reporter/             Report generation
  models/                 Domain entities
  config/                 Configuration management
  plugin/                 Plugin system
pkg/
  logger/                 Structured logging
  utils/                  Shared utilities
configs/                  Configuration files
docs/                     Documentation
plugins/                  Plugin directory
```

See [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for detailed architecture documentation.

## Safety First

- **Read-only by default**: All mount operations use read-only mode
- **Confirmation required**: Destructive operations require explicit user confirmation
- **Backup before repair**: Metadata backup is created automatically before repairs
- **Data recovery first**: Recovery operations are always prioritized over repairs

## Development

```bash
# Build
make build

# Test
make test

# Lint
make lint

# Run all
make all
```

## Plugin Development

ForensicUSB supports a plugin system for extending functionality. See [`plugins/README.md`](plugins/README.md) for the plugin development guide.

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Security

- Report security issues to security@forensicUSB.dev
- All operations prioritize data preservation
- No data is transmitted externally
- All operations are logged locally

# go-plugins

## Overview

A plugin-based CLI tool that dynamically loads and executes Go plugins (.so files).

**Tech Stack:** Go 1.21+, Cobra CLI, Go plugin package

## Key Commands

```bash
make build          # Build CLI for current platform
make build-plugins  # Build all plugins from plugins-src/
make run            # Build and run CLI
make test           # Run tests
make check          # Run fmt, vet, lint, test
make list-plugins   # List available plugin sources
make clean-plugins  # Remove compiled plugins
```

## Usage

```bash
./go-plugins <plugin_name> -a key=value [-a key2=value2 ...]
```

## Project Structure

- `cmd/go-plugins/` - Entry point (minimal logic)
- `internal/cli/` - CLI implementation using Cobra
- `internal/plugin/` - Plugin loader using Go's plugin package
- `plugins-src/` - Plugin source code (each subdirectory = one plugin)
- `plugins/` - Compiled plugins (.so files, gitignored)

## Plugin System

**Plugin signature:**
```go
package main

func Entrypoint(args map[string]string) {
    // Plugin logic here
}
```

**Adding a new plugin:**
1. Create `plugins-src/<name>/main.go`
2. Implement `Entrypoint(map[string]string)`
3. Run `make build-plugins`

## Conventions

- Entry points in `cmd/` contain only initialization
- Business logic in `internal/` packages
- Plugin source in `plugins-src/`, compiled output in `plugins/`
- Error handling: wrap with context using `%w`

## Documentation Index

(Add `.agent_docs/` files as needed)

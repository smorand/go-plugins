# go-plugins

A plugin-based CLI tool that dynamically loads and executes Go plugins.

## Requirements

- Go 1.21+
- Linux or macOS (Go plugins are not supported on Windows)

## Project Structure

```
go-plugins/
├── cmd/go-plugins/        # CLI entry point
│   └── main.go
├── internal/
│   ├── cli/               # CLI implementation (Cobra)
│   │   └── cli.go
│   └── plugin/            # Plugin loader
│       └── loader.go
├── plugins-src/           # Plugin source code
│   ├── fr/main.go         # French greeting plugin
│   └── en/main.go         # English greeting plugin
├── plugins/               # Compiled plugins (.so files)
├── go.mod
├── Makefile
└── README.md
```

## Build

```bash
# Build CLI for current platform
make build

# Build all plugins
make build-plugins

# Build both CLI and plugins
make build && make build-plugins
```

## Usage

```bash
# Run a plugin with arguments
./bin/go-plugins-darwin-arm64 <plugin_name> -a key=value [-a key2=value2 ...]

# Examples
./bin/go-plugins-darwin-arm64 fr -a value=monde
# Output: Bonjour monde

./bin/go-plugins-darwin-arm64 en -a value=world
# Output: Hello world
```

## Creating a Plugin

Plugins are Go files with a `main` package that export an `Entrypoint` function.

1. Create a new directory in `plugins-src/`:
   ```bash
   mkdir plugins-src/myplugin
   ```

2. Create `plugins-src/myplugin/main.go`:
   ```go
   package main

   import "fmt"

   // Entrypoint is the plugin entry point.
   // It receives arguments as a map of key-value pairs.
   func Entrypoint(args map[string]string) {
       name := args["name"]
       fmt.Printf("Hello from myplugin, %s!\n", name)
   }
   ```

3. Build the plugin:
   ```bash
   make build-plugins
   ```

4. Run your plugin:
   ```bash
   ./bin/go-plugins-darwin-arm64 myplugin -a name=test
   ```

## Install

```bash
# Install CLI to ~/.local/bin
make install

# Install to custom location
make install TARGET=/path/to/bin
```

## Development

```bash
# Format code
make fmt

# Run linter
make lint

# Run tests
make test

# Run all checks
make check

# List available plugins
make list-plugins

# Clean compiled plugins
make clean-plugins
```

## License

MIT

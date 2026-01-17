package plugin

import (
	"fmt"
	"path/filepath"
	"plugin"
)

// EntrypointFunc is the signature that all plugins must implement.
type EntrypointFunc func(args map[string]string)

// Loader handles loading and executing plugins.
type Loader struct {
	pluginsDir string
}

// NewLoader creates a new plugin loader with the specified plugins directory.
func NewLoader(pluginsDir string) *Loader {
	return &Loader{
		pluginsDir: pluginsDir,
	}
}

// Load loads a plugin by name and returns its Entrypoint function.
func (l *Loader) Load(name string) (EntrypointFunc, error) {
	pluginPath := filepath.Join(l.pluginsDir, name+".so")

	p, err := plugin.Open(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open plugin %s: %w", name, err)
	}

	sym, err := p.Lookup("Entrypoint")
	if err != nil {
		return nil, fmt.Errorf("plugin %s does not export Entrypoint: %w", name, err)
	}

	entrypoint, ok := sym.(func(map[string]string))
	if !ok {
		return nil, fmt.Errorf("plugin %s has invalid Entrypoint signature", name)
	}

	return entrypoint, nil
}

// Run loads and executes a plugin with the given arguments.
func (l *Loader) Run(name string, args map[string]string) error {
	entrypoint, err := l.Load(name)
	if err != nil {
		return err
	}

	entrypoint(args)
	return nil
}

package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go-plugins/internal/plugin"

	"github.com/spf13/cobra"
)

// CLI represents the command-line interface.
type CLI struct {
	rootCmd    *cobra.Command
	loader     *plugin.Loader
	pluginsDir string
	args       []string
}

// New creates a new CLI instance.
func New() *CLI {
	cli := &CLI{}

	// Determine plugins directory (next to executable or current dir)
	execPath, err := os.Executable()
	if err != nil {
		cli.pluginsDir = "plugins"
	} else {
		cli.pluginsDir = filepath.Join(filepath.Dir(execPath), "plugins")
		// Fallback to current directory if plugins dir doesn't exist next to executable
		if _, err := os.Stat(cli.pluginsDir); os.IsNotExist(err) {
			cli.pluginsDir = "plugins"
		}
	}

	cli.loader = plugin.NewLoader(cli.pluginsDir)

	cli.rootCmd = &cobra.Command{
		Use:   "go-plugins <plugin> [flags]",
		Short: "A plugin-based CLI tool",
		Long: `go-plugins loads and executes plugins from the plugins directory.

Each plugin is a .so file that exports an Entrypoint function.
Arguments are passed to the plugin as key=value pairs using the -a flag.`,
		Args: cobra.MinimumNArgs(1),
		RunE: cli.run,
	}

	cli.rootCmd.Flags().StringArrayVarP(&cli.args, "arg", "a", []string{}, "Plugin arguments in key=value format")

	return cli
}

// Execute runs the CLI.
func (c *CLI) Execute() error {
	return c.rootCmd.Execute()
}

// run executes the specified plugin with the provided arguments.
func (c *CLI) run(cmd *cobra.Command, args []string) error {
	pluginName := args[0]

	// Parse arguments into map
	argsMap := make(map[string]string)
	for _, arg := range c.args {
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid argument format: %s (expected key=value)", arg)
		}
		argsMap[parts[0]] = parts[1]
	}

	// Run the plugin
	if err := c.loader.Run(pluginName, argsMap); err != nil {
		return err
	}

	return nil
}

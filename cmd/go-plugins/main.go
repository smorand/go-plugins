package main

import (
	"fmt"
	"os"

	"go-plugins/internal/cli"
)

func main() {
	c := cli.New()
	if err := c.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

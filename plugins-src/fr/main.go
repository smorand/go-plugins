package main

import "fmt"

// Entrypoint is the plugin entry point.
// It receives arguments as a map of key-value pairs.
func Entrypoint(args map[string]string) {
	value := args["value"]
	if value == "" {
		value = "monde"
	}
	fmt.Printf("Bonjour %s\n", value)
}

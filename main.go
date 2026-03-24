package main

import (
	"fmt"
	"os"

	"github.com/jeffWelling/vkj/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		// Error already handled by cmd package (envelope written to stdout)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

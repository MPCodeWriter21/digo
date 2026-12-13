// Command digo is the terminal entry point.
package main

import (
	"os"

	"github.com/MPCodeWriter21/digo-tui/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

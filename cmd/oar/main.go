package main

import (
	"io"
	"os"

	"github.com/neko233-com/OpenAgentRule/internal/cli"
)

func main() {
	os.Exit(run(".", os.Args[1:], os.Stdout, os.Stderr))
}

// run keeps main thin so the entry point itself stays testable.
func run(cwd string, args []string, stdout, stderr io.Writer) int {
	return cli.Run(cwd, args, stdout, stderr)
}

package main

import (
	"os"

	"github.com/neko233-com/OpenAgentRule/internal/cli"
)

func main() {
	os.Exit(cli.Run(".", os.Args[1:], os.Stdout, os.Stderr))
}

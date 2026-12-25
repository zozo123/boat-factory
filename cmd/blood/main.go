package main

import (
	"os"

	"github.com/zozo123/boat-factory/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

package main

import (
	"os"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

// Command spurline plans a vineyard block, follows its season from the weather and the
// vines, and keeps the record of what was done to it.
package main

import (
	"os"

	"github.com/craftbyte-dev/spurline/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

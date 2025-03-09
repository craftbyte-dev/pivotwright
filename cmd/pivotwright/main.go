// Command pivotwright designs and checks centre pivot irrigation machines: the sprinkler
// package, the pressure along the lateral and what the water does when it lands.
package main

import (
	"os"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

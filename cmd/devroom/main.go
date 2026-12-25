// Command devroom opens a shared room on top of the web app that a team builds.
package main

import (
	"os"

	"github.com/Manas-Sehgxl/devroom/internal/cli"
)

func main() { os.Exit(cli.Main(os.Args[1:])) }

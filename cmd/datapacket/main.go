package main

import (
	"os"

	"github.com/sliplane/datapacket-go/cmd/datapacket/internal"
)

var version = "0.2.0"

func main() {
	internal.SetVersion(version)
	if err := internal.Execute(); err != nil {
		os.Exit(1)
	}
}

// aurora-junkies: a self-hosted aurora dashboard. Live space weather from NOAA SWPC,
// the OVATION aurora forecast, cloud cover per location and all-sky webcams in one
// page. See https://jwklijnsma.github.io/aurora-junkies/
package main

import (
	"os"

	"github.com/jwklijnsma/aurora-junkies/app/console"
)

// version is set at build time: -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	os.Exit(console.Run(os.Args[1:], version, os.Stdout, os.Stderr))
}

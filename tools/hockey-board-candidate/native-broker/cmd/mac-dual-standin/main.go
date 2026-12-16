//go:build darwin && macstandin

// TEST-ONLY macOS stand-in for the matched USB / private relay rehearsal.
// Build: go build -tags macstandin ./cmd/mac-dual-standin  (NOT RELEASE)
package main

import (
	"os"

	"hoja-p5-main/internal/nativeboard"
)

func main() { os.Exit(nativeboard.RunMacStandin(os.Args[1:])) }

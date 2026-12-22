package main

import (
	"flag"
	"fmt"
	"runtime/debug"
	"strings"
)

// version is set with -ldflags "-X main.version=..."; otherwise it comes from
// the module version embedded by `go install`.
var version = ""

func buildVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return strings.TrimPrefix(bi.Main.Version, "v")
	}
	return "dev"
}

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("ohmycap " + buildVersion())
		return
	}
	flag.Usage()
}

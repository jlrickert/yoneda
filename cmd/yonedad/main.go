// Command yonedad is the yoneda daemon.
package main

import (
	"os"

	"github.com/jlrickert/yoneda/pkg/daemon"
)

// version is stamped at build time with -ldflags "-X main.version=…".
var version = "dev"

func main() { os.Exit(daemon.Main(version)) }

// Command yoneda is the yoneda CLI and stdio MCP server.
package main

import (
	"os"

	"github.com/jlrickert/yoneda/pkg/client"
)

// version is stamped at build time with -ldflags "-X main.version=…".
var version = "dev"

func main() { os.Exit(client.Main(version)) }

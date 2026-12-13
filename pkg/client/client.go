// Package client assembles the yoneda CLI, which also runs the stdio MCP
// server that agents connect to.
//
// It is one of yoneda's two extension points (the other is pkg/daemon). A
// downstream build calls Main with its own extensions to add commands:
//
//	func main() { os.Exit(client.Main(version, myExtension{})) }
package client

import (
	"io"

	"github.com/jlrickert/cli-toolkit/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/jlrickert/yoneda/internal/boot"
)

// Extension adds commands to the yoneda CLI at build time.
type Extension interface {
	// Name identifies the extension. It must be unique within a build.
	Name() string
	// Commands returns extra subcommands for the yoneda command.
	Commands(rt *toolkit.Runtime) []*cobra.Command
}

// Main runs the yoneda CLI with the given extensions and returns the process exit code.
func Main(version string, exts ...Extension) int {
	return boot.Run("yoneda", func(rt *toolkit.Runtime) *cobra.Command {
		return NewRootCmd(rt, version, exts...)
	})
}

// NewRootCmd returns the root yoneda command.
func NewRootCmd(rt *toolkit.Runtime, version string, exts ...Extension) *cobra.Command {
	root := &cobra.Command{
		Use:          "yoneda",
		Short:        "CLI and stdio MCP server for yoneda",
		Version:      version,
		SilenceUsage: true,
	}
	streams := rt.Stream()
	root.SetIn(streams.In)
	root.SetOut(streams.Out)
	root.SetErr(streams.Err)

	root.AddCommand(mcpCmd(rt, version), boot.VersionCmd("yoneda", version))
	for _, ext := range exts {
		root.AddCommand(ext.Commands(rt)...)
	}
	return root
}

func mcpCmd(rt *toolkit.Runtime, version string) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run the stdio MCP server (no tools yet)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			streams := rt.Stream()
			return NewMCPServer(version).Run(cmd.Context(), &mcp.IOTransport{
				Reader: io.NopCloser(streams.In),
				Writer: nopWriteCloser{streams.Out},
			})
		},
	}
}

// NewMCPServer returns the MCP server the `mcp` command serves. It registers
// no tools yet; it advertises the tools capability so clients can list them.
func NewMCPServer(version string) *mcp.Server {
	return mcp.NewServer(
		&mcp.Implementation{Name: "yoneda", Version: version},
		&mcp.ServerOptions{Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}}},
	)
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

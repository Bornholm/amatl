//go:build !wasip1

package cli

import (
	"github.com/Bornholm/amatl/pkg/command/cli/mcp"
	"github.com/urfave/cli/v2"
)

// platformCommands are the commands a build for wasip1 leaves out.
func platformCommands() []*cli.Command {
	return []*cli.Command{mcp.Root()}
}

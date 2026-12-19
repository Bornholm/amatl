//go:build wasip1

package cli

import "github.com/urfave/cli/v2"

// platformCommands is empty in a build for wasip1: the MCP server serves
// clients that run amatl as a process, which a shell module is not.
func platformCommands() []*cli.Command {
	return nil
}

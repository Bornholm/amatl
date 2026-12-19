package cli

import (
	"github.com/Bornholm/amatl/pkg/command/cli/render"
	"github.com/urfave/cli/v2"
)

func Root() *cli.Command {
	return &cli.Command{
		Name:        "cli",
		Subcommands: append([]*cli.Command{render.Root()}, platformCommands()...),
	}
}

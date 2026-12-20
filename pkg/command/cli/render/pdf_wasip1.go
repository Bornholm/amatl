//go:build wasip1

package render

import (
	"slices"

	"github.com/pkg/errors"
	"github.com/urfave/cli/v2"
)

// PDF is the pdf command of a build for wasip1: it prints nothing, as
// WebAssembly cannot start the Chromium the PDF output drives. The HTML
// output, printed by a browser, gives the same document.
func PDF() *cli.Command {
	return &cli.Command{
		Name:            "pdf",
		Usage:           "not available in this build: render html, then print the page",
		SkipFlagParsing: true,
		Action: withWatch(func(ctx *cli.Context) error {
			// The flags are not parsed, so the help is asked for here.
			if slices.ContainsFunc(ctx.Args().Slice(), func(arg string) bool { return arg == "--help" || arg == "-h" }) {
				return cli.ShowSubcommandHelp(ctx)
			}

			return errors.New("the pdf output needs a Chromium, which this WebAssembly build of amatl cannot start: render html, then print the page")
		}),
	}
}

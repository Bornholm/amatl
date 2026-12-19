//go:build wasip1

package render

import (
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
		Action: func(_ *cli.Context) error {
			return errors.New("the pdf output needs a Chromium, which this WebAssembly build of amatl cannot start: render html, then print the page")
		},
	}
}

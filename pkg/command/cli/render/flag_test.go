package render

import (
	"testing"

	"github.com/urfave/cli/v2"
)

// --pdf-no-sandbox is a switch: given alone it turns the sandbox off, and
// it stays on without it.
func TestPDFNoSandboxFlag(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{args: []string{"pdf"}, want: false},
		{args: []string{"pdf", "--pdf-no-sandbox"}, want: true},
		{args: []string{"pdf", "--pdf-no-sandbox=false"}, want: false},
	} {
		var got bool

		app := &cli.App{
			Name:  "pdf",
			Flags: withPDFFlags(),
			Action: func(ctx *cli.Context) error {
				got = getPDFNoSandbox(ctx)
				return nil
			},
		}

		if err := app.Run(tc.args); err != nil {
			t.Fatalf("%v: %+v", tc.args, err)
		}

		if got != tc.want {
			t.Errorf("%v: no sandbox %v, want %v", tc.args, got, tc.want)
		}
	}
}

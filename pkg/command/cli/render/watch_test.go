package render

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Bornholm/amatl/pkg/resolver"
	_ "github.com/Bornholm/amatl/pkg/resolver/all"
	"github.com/urfave/cli/v2"
)

func writeWatched(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("%+v", err)
	}
}

// newWatchApp returns an application whose action copies the file given as
// argument to the output, through the resolver, and reports each run
func newWatchApp(runs chan<- string) *cli.App {
	return &cli.App{
		Name:  "watch",
		Flags: withCommonFlags(),
		Action: withWatch(func(ctx *cli.Context) error {
			_, source, err := getMarkdownSource(ctx)
			if err != nil {
				runs <- "error"
				return err
			}

			if err := writeOutput(ctx, source); err != nil {
				return err
			}

			runs <- string(source)

			return nil
		}),
	}
}

func waitRun(t *testing.T, runs <-chan string) string {
	t.Helper()

	select {
	case run := <-runs:
		return run
	case <-time.After(10 * time.Second):
		t.Fatal("expected a render")
		return ""
	}
}

func TestWatch(t *testing.T) {
	watchInterval = 10 * time.Millisecond

	dir := t.TempDir()
	source := filepath.Join(dir, "source.md")
	output := filepath.Join(dir, "output.md")

	writeWatched(t, source, "one")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runs := make(chan string, 16)
	done := make(chan error, 1)

	go func() {
		done <- newWatchApp(runs).RunContext(ctx, []string{"watch", "--watch", "-o", output, source})
	}()

	if e, g := "one", waitRun(t, runs); e != g {
		t.Fatalf("first render: expected '%s', got '%s'", e, g)
	}

	// A change of the source gives a new render
	writeWatched(t, source, "second")

	if e, g := "second", waitRun(t, runs); e != g {
		t.Fatalf("second render: expected '%s', got '%s'", e, g)
	}

	// A render that fails does not stop the watch
	if err := os.Remove(source); err != nil {
		t.Fatalf("%+v", err)
	}

	if e, g := "error", waitRun(t, runs); e != g {
		t.Fatalf("failed render: expected '%s', got '%s'", e, g)
	}

	writeWatched(t, source, "third one")

	if e, g := "third one", waitRun(t, runs); e != g {
		t.Fatalf("render after a failure: expected '%s', got '%s'", e, g)
	}

	written, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("%+v", err)
	}

	if e, g := "third one", string(written); e != g {
		t.Errorf("output: expected '%s', got '%s'", e, g)
	}

	// Writing the output is not a change: no render follows
	select {
	case run := <-runs:
		t.Fatalf("unexpected render '%s'", run)
	case <-time.After(200 * time.Millisecond):
	}

	// The end of the context ends the watch without an error
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("%+v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("expected the watch to stop")
	}
}

func TestWatchRequiresOutputFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.md")

	writeWatched(t, source, "one")

	runs := make(chan string, 1)

	err := newWatchApp(runs).Run([]string{"watch", "--watch", source})
	if err == nil {
		t.Fatal("expected an error")
	}

	if !strings.Contains(err.Error(), "--output") {
		t.Errorf("expected the output flag in error: %v", err)
	}

	if len(runs) != 0 {
		t.Error("expected no render")
	}
}

func TestWithoutWatch(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.md")
	output := filepath.Join(dir, "output.md")

	writeWatched(t, source, "one")

	runs := make(chan string, 2)

	if err := newWatchApp(runs).Run([]string{"watch", "-o", output, source}); err != nil {
		t.Fatalf("%+v", err)
	}

	if e, g := 1, len(runs); e != g {
		t.Errorf("expected %d render, got %d", e, g)
	}
}

func TestFileSet(t *testing.T) {
	dir := t.TempDir()
	present := filepath.Join(dir, "present.md")
	missing := filepath.Join(dir, "missing.md")

	writeWatched(t, present, "one")

	files := newFileSet()
	ctx := resolver.WithRecorder(context.Background(), files.Add)

	for _, path := range []string{present, present, missing} {
		reader, err := resolver.Resolve(ctx, path)
		if err == nil {
			reader.Close()
		}
	}

	if e, g := 2, files.Len(); e != g {
		t.Fatalf("expected %d files, got %d", e, g)
	}

	states := files.States()

	if !states[present].Exists || states[missing].Exists {
		t.Errorf("unexpected states: %#v", states)
	}

	// A file that was missing and appears is a change
	writeWatched(t, missing, "here")

	watchInterval = 10 * time.Millisecond

	changed, err := waitForChange(context.Background(), states)
	if err != nil {
		t.Fatalf("%+v", err)
	}

	if e, g := missing, changed; e != g {
		t.Errorf("expected '%s', got '%s'", e, g)
	}

	files.Remove(missing)

	if e, g := 1, files.Len(); e != g {
		t.Errorf("expected %d file, got %d", e, g)
	}
}

func TestWatchRefusesStandardInput(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.md")
	output := filepath.Join(dir, "output.md")

	writeWatched(t, source, "one")

	for _, args := range [][]string{
		{"stdin://"},
		{"--vars", "stdin://", source},
	} {
		runs := make(chan string, 1)

		err := newWatchApp(runs).Run(append([]string{"watch", "--watch", "-o", output}, args...))
		if err == nil {
			t.Fatalf("%v: expected an error", args)
		}

		if !strings.Contains(err.Error(), "standard input") {
			t.Errorf("%v: expected the standard input in error: %v", args, err)
		}

		if len(runs) != 0 {
			t.Errorf("%v: expected no render", args)
		}
	}
}

// TestWatchRefusesIncludedStandardInput checks that a render under the watch
// cannot read the standard input by itself, as an include would
func TestWatchRefusesIncludedStandardInput(t *testing.T) {
	watchInterval = 10 * time.Millisecond

	dir := t.TempDir()
	source := filepath.Join(dir, "source.md")
	output := filepath.Join(dir, "output.md")

	writeWatched(t, source, "one")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	failures := make(chan error, 4)

	app := &cli.App{
		Name:  "watch",
		Flags: withCommonFlags(),
		Action: withWatch(func(ctx *cli.Context) error {
			if _, _, err := getMarkdownSource(ctx); err != nil {
				return err
			}

			_, err := resolver.Resolve(ctx.Context, "stdin://")
			failures <- err

			return err
		}),
	}

	go func() {
		_ = app.RunContext(ctx, []string{"watch", "--watch", "-o", output, source})
	}()

	select {
	case err := <-failures:
		if err == nil || !strings.Contains(err.Error(), "standard input") {
			t.Errorf("expected the standard input in error: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("expected a render")
	}
}

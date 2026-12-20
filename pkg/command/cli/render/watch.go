package render

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/Bornholm/amatl/pkg/resolver/stdin"
	"github.com/pkg/errors"
	"github.com/urfave/cli/v2"
)

// watchInterval is the delay between two looks at the watched files
var watchInterval = 300 * time.Millisecond

// withWatch runs the given render once, or again each time one of the files
// it read changes when the --watch flag is set
func withWatch(action cli.ActionFunc) cli.ActionFunc {
	return func(ctx *cli.Context) error {
		if !ctx.Bool(paramWatch) {
			return action(ctx)
		}

		output := ctx.String(paramOutput)
		if output == "-" {
			return errors.Errorf("--%s requires a file to write to, given with --%s", paramWatch, paramOutput)
		}

		// The standard input is read once: a second render would find it
		// empty
		inputs := map[string]string{"the document": ctx.Args().First()}
		for _, param := range []string{paramTemplateVars, paramHTMLLayout, paramHTMLLayoutVars} {
			inputs["--"+param] = ctx.String(param)
		}

		for name, input := range inputs {
			if resolver.Path(input).Scheme() == stdin.Scheme {
				return errors.Errorf("--%s cannot read %s from the standard input", paramWatch, name)
			}
		}

		// The same goes for what the document reads itself, an include for
		// example: the resolver refuses it during the watch
		baseCtx := resolver.WithoutStdin(ctx.Context)
		restoreCtx := ctx.Context
		defer func() { ctx.Context = restoreCtx }()

		for {
			files := newFileSet()
			ctx.Context = resolver.WithRecorder(baseCtx, files.Add)

			err := action(ctx)

			// The output is not a source, even when the document reads it
			files.Remove(output)

			if files.Len() == 0 {
				if err != nil {
					return errors.WithStack(err)
				}

				return errors.Errorf("--%s found no local file to watch", paramWatch)
			}

			if err != nil {
				slog.ErrorContext(baseCtx, "could not render, waiting for a change", slog.String("error", err.Error()))
			} else {
				slog.InfoContext(baseCtx, "rendered, waiting for a change", slog.String("output", output), slog.Int("watched", files.Len()))
			}

			changed, err := waitForChange(baseCtx, files.States())
			if err != nil {
				// The context ended: the watch stops without an error
				return nil
			}

			slog.InfoContext(baseCtx, "file changed", slog.String("file", changed))
		}
	}
}

// fileState is what tells a version of a file from another one
type fileState struct {
	Exists  bool
	Size    int64
	ModTime int64
}

func stateOf(path string) fileState {
	info, err := os.Stat(path)
	if err != nil {
		return fileState{}
	}

	return fileState{Exists: true, Size: info.Size(), ModTime: info.ModTime().UnixNano()}
}

// fileSet holds the files read by a render, with their state at the time
// they were read
type fileSet struct {
	mutex  sync.Mutex
	states map[string]fileState
}

func newFileSet() *fileSet {
	return &fileSet{states: make(map[string]fileState)}
}

func absolute(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}

	return path
}

// Add records the state of the file before the render reads it, so that a
// change made while the render runs is seen afterwards
func (s *fileSet) Add(path string) {
	path = absolute(path)

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.states[path]; exists {
		return
	}

	s.states[path] = stateOf(path)
}

func (s *fileSet) Remove(path string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.states, absolute(path))
}

func (s *fileSet) Len() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return len(s.states)
}

func (s *fileSet) States() map[string]fileState {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	states := make(map[string]fileState, len(s.states))
	for path, state := range s.states {
		states[path] = state
	}

	return states
}

// waitForChange returns the first file whose state differs from the given
// one, or the error of the context when it ends first
func waitForChange(ctx context.Context, states map[string]fileState) (string, error) {
	ticker := time.NewTicker(watchInterval)
	defer ticker.Stop()

	for {
		for path, state := range states {
			if stateOf(path) != state {
				return path, nil
			}
		}

		select {
		case <-ctx.Done():
			return "", errors.WithStack(ctx.Err())
		case <-ticker.C:
		}
	}
}

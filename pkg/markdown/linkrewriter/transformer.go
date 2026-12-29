package linkrewriter

import (
	"cmp"
	"log/slog"
	"maps"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	mddestination "github.com/Bornholm/amatl/pkg/markdown/destination"
	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/pkg/errors"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

type Transformer struct {
	replacements map[string]string
	// prefixes are the keys of the replacements, the longest first: the
	// replacement of a file wins over the one of its directory
	prefixes []string
}

// Transform implements parser.ASTTransformer.
func (t *Transformer) Transform(node *ast.Document, reader text.Reader, pc parser.Context) {
	err := ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		ctx, err := pipeline.FromParserContext(pc)
		if err != nil {
			return ast.WalkStop, errors.WithStack(err)
		}

		workdir := resolver.ContextWorkDir(ctx)

		switch typ := n.(type) {
		case *ast.Link:
			if isURL(string(typ.Destination)) {
				return ast.WalkContinue, nil
			}

			// The query and the fragment are not part of the path: they are
			// kept as written
			destination, suffix := mddestination.Split(string(typ.Destination))
			if destination == "" {
				return ast.WalkContinue, nil
			}

			if path := mddestination.Decode(destination); !filepath.IsAbs(path) {
				destination = mddestination.Join(workdir, path)
			}

			// Replacement prefixes are written by hand, so they are compared
			// with the decoded location first, then with the destination
			location := mddestination.Location(destination)

			for _, prefix := range t.prefixes {
				replacement := t.replacements[prefix]

				var updated string

				switch {
				case strings.HasPrefix(location, prefix):
					rest := strings.TrimPrefix(location, prefix)
					if strings.Contains(replacement, "://") {
						updated = replacement + mddestination.EncodeURLPath(rest)
					} else {
						updated = replacement + mddestination.Encode(rest)
					}
				case strings.HasPrefix(destination, prefix):
					updated = replacement + strings.TrimPrefix(destination, prefix)
				default:
					continue
				}

				slog.DebugContext(ctx, "rewriting link", slog.String("original", destination), slog.String("updated", updated))
				destination = updated
				break
			}

			typ.Destination = []byte(destination + suffix)

		default:
			return ast.WalkContinue, nil
		}

		return ast.WalkContinue, nil
	})
	if err != nil {
		panic(errors.WithStack(err))
	}
}

func NewTransformer(replacements map[string]string) *Transformer {
	prefixes := slices.SortedFunc(maps.Keys(replacements), func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
	})

	return &Transformer{
		replacements: replacements,
		prefixes:     prefixes,
	}
}

var _ parser.ASTTransformer = &Transformer{}

func isURL(str string) bool {
	_, err := url.ParseRequestURI(str)
	return err == nil
}

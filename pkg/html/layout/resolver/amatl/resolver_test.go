package amatl

import (
	"context"
	"testing"

	"github.com/Bornholm/amatl/pkg/resolver"
)

func TestResolve(t *testing.T) {
	testCases := []struct {
		Path    string
		Success bool
	}{
		{Path: "amatl://website.html", Success: true},
		{Path: "amatl://website.css", Success: true},
		{Path: "amatl://website.html/", Success: true},
		// The name of a resource followed by a path is not that resource
		{Path: "amatl://website.html/logo.svg", Success: false},
		{Path: "amatl://unknown.html", Success: false},
		{Path: "amatl://", Success: false},
	}

	for _, tc := range testCases {
		t.Run(tc.Path, func(t *testing.T) {
			reader, err := NewResolver().Resolve(context.Background(), resolver.Path(tc.Path))
			if reader != nil {
				defer reader.Close()
			}

			if tc.Success && err != nil {
				t.Fatalf("%+v", err)
			}

			if !tc.Success && err == nil {
				t.Fatalf("expected an error")
			}
		})
	}
}

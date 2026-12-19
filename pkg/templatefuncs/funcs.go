// Package templatefuncs provides the functions available to the templates
// of amatl, in documents and in layouts.
package templatefuncs

import (
	htmltemplate "html/template"
	texttemplate "text/template"

	"github.com/Masterminds/sprig/v3"
)

// environmentFuncs are the Sprig functions that read the environment of the
// process. A document is templated with the content of its includes, which
// can come from another host: none of them gets to read a variable such as
// a password and write it into the output. Values meant for a document go
// through its vars instead.
var environmentFuncs = []string{
	"env",
	"expandenv",
}

// Text returns the functions of a document template
func Text() texttemplate.FuncMap {
	funcs := sprig.TxtFuncMap()
	for _, name := range environmentFuncs {
		delete(funcs, name)
	}

	return funcs
}

// HTML returns the functions of a layout template
func HTML() htmltemplate.FuncMap {
	funcs := sprig.HtmlFuncMap()
	for _, name := range environmentFuncs {
		delete(funcs, name)
	}

	return funcs
}

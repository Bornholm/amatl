// Package templatefuncs provides the functions available to the templates
// of amatl, in documents and in layouts.
package templatefuncs

import (
	htmltemplate "html/template"
	texttemplate "text/template"

	"github.com/Masterminds/sprig/v3"
)

// excludedFuncs are the Sprig functions that reach outside of the render:
// the ones that read the environment of the process, and the one that makes
// a DNS lookup. A document is templated with the content of its includes,
// which can come from another host: none of them gets to read a variable
// such as a password and write it into the output, or to send a value out
// in a host name. Values meant for a document go through its vars instead.
var excludedFuncs = []string{
	"env",
	"expandenv",
	"getHostByName",
}

// Text returns the functions of a document template
func Text() texttemplate.FuncMap {
	funcs := sprig.TxtFuncMap()
	for _, name := range excludedFuncs {
		delete(funcs, name)
	}

	return funcs
}

// HTML returns the functions of a layout template
func HTML() htmltemplate.FuncMap {
	funcs := sprig.HtmlFuncMap()
	for _, name := range excludedFuncs {
		delete(funcs, name)
	}

	return funcs
}

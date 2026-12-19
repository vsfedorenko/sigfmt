// Package flags defines the command-line flags of the formatting options,
// shared by the sigfmt command, the analyzer and the tests.
package flags

import (
	"flag"
	"strings"

	"github.com/vsfedorenko/sigfmt/format"
)

// Register adds a flag to fs for each field of opts. The current values
// of opts are the defaults.
func Register(fs *flag.FlagSet, opts *format.Options) {
	fs.IntVar(&opts.MaxLineLen, "max-line-len", opts.MaxLineLen,
		"longest line a signature may sit on, in columns")
	fs.IntVar(&opts.TabWidth, "tab-width", opts.TabWidth,
		"columns a tab counts for")
	fs.BoolVar(&opts.PackStructFields, "pack-struct-fields", opts.PackStructFields,
		"pack func-typed struct fields that do not fit one line")
	fs.BoolVar(&opts.PackInterfaceMethods, "pack-interface-methods", opts.PackInterfaceMethods,
		"pack interface methods that do not fit one line")
	fs.Func("param-groups",
		"parameter `types` kept together on one line: groups separated by ';', "+
			"types by ',' (e.g. 'context.Context,*sql.Tx;io.Reader,io.Writer')",
		func(s string) error {
			opts.ParamGroups = ParseParamGroups(s)
			return nil
		})
}

// ParseParamGroups parses "a,b;c,d" into {{"a", "b"}, {"c", "d"}}. Empty
// groups and names are skipped.
func ParseParamGroups(s string) [][]string {
	var groups [][]string
	for group := range strings.SplitSeq(s, ";") {
		var types []string
		for typ := range strings.SplitSeq(group, ",") {
			if typ = strings.TrimSpace(typ); typ != "" {
				types = append(types, typ)
			}
		}
		if len(types) > 0 {
			groups = append(groups, types)
		}
	}
	return groups
}

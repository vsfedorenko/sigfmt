// Package flags defines the command-line flags of sigfmt's settings,
// shared by the sigfmt command, the analyzer and the tests. A flag sets
// its setting only when it is given, so that it can be laid over a config
// file (see config.Settings.Merge).
package flags

import (
	"flag"
	"strconv"
	"strings"

	"github.com/vsfedorenko/sigfmt/format"
	"github.com/vsfedorenko/sigfmt/internal/config"
)

// Register adds a flag to fs for each formatting setting of s, and for
// ignore-tests. The defaults shown are sigfmt's defaults.
func Register(fs *flag.FlagSet, s *config.Settings) {
	def := format.DefaultOptions()
	fs.Var(intValue{&s.LineLength, def.MaxLineLen}, "line-length",
		"longest line a signature may sit on, in columns")
	fs.Var(intValue{&s.MaxLineLen, def.MaxLineLen}, "max-line-len",
		"deprecated: use -line-length")
	fs.Var(intValue{&s.TabWidth, def.TabWidth}, "tab-width",
		"columns a tab counts for")
	fs.Var(boolValue{&s.PackStructFields, def.PackStructFields}, "pack-struct-fields",
		"pack func-typed struct fields that do not fit one line")
	fs.Var(boolValue{&s.PackInterfaceMethods, def.PackInterfaceMethods}, "pack-interface-methods",
		"pack interface methods that do not fit one line")
	fs.Var(groupsValue{&s.ParamGroups}, "param-groups",
		"parameter `types` kept together on one line: groups separated by ';', "+
			"types by ',' (e.g. 'context.Context,*sql.Tx;io.Reader,io.Writer')")
	fs.Var(boolValue{&s.IgnoreTests, false}, "ignore-tests", "skip _test.go files")
}

// RegisterEditorConfig adds the -editorconfig flag, which only the
// command has: the analyzer reads no .editorconfig.
func RegisterEditorConfig(fs *flag.FlagSet, s *config.Settings) {
	fs.Var(boolValue{&s.EditorConfig, true}, "editorconfig",
		"read max_line_length and tab_width from .editorconfig files")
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

// intValue is a flag.Value that sets *p when the flag is given.
type intValue struct {
	p   **int
	def int
}

func (v intValue) String() string {
	if v.p == nil || *v.p == nil {
		return strconv.Itoa(v.def)
	}
	return strconv.Itoa(**v.p)
}

func (v intValue) Set(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	*v.p = &n
	return nil
}

// boolValue is a boolean flag.Value that sets *p when the flag is given.
type boolValue struct {
	p   **bool
	def bool
}

func (v boolValue) String() string {
	if v.p == nil || *v.p == nil {
		return strconv.FormatBool(v.def)
	}
	return strconv.FormatBool(**v.p)
}

func (v boolValue) Set(s string) error {
	b, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}
	*v.p = &b
	return nil
}

func (v boolValue) IsBoolFlag() bool { return true }

// groupsValue is the flag.Value of -param-groups.
type groupsValue struct {
	p **[][]string
}

func (v groupsValue) String() string {
	if v.p == nil || *v.p == nil {
		return ""
	}
	parts := make([]string, len(**v.p))
	for i, group := range **v.p {
		parts[i] = strings.Join(group, ",")
	}
	return strings.Join(parts, ";")
}

func (v groupsValue) Set(s string) error {
	groups := ParseParamGroups(s)
	if groups == nil {
		groups = [][]string{} // given empty: no groups, over a config file's
	}
	*v.p = &groups
	return nil
}

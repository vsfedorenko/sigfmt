package sigfmt

import (
	"flag"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/vsfedorenko/sigfmt/format"
	sigconfig "github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/flags"
)

const (
	name = "sigfmt"
	doc  = "reports function signatures that can be collapsed to one line or packed more compactly"

	// The texts of a diagnostic and of its fix.
	message    = "Signature can be formatted more compactly"
	fixMessage = "Format signature"
)

// config is what an analyzer runs with: its settings, from flags or from
// the plugin settings.
type config struct {
	settings sigconfig.Settings
}

// NewAnalyzer returns an analyzer that reports every signature sigfmt
// would rewrite, with the rewrite as a suggested fix. Its flags are the
// settings: -line-length, -tab-width, -pack-struct-fields,
// -pack-interface-methods, -param-groups and -ignore-tests, and
// -max-line-len, the old name of -line-length.
//
// Each call returns a new analyzer with flags of its own.
func NewAnalyzer() *analysis.Analyzer {
	c := &config{}
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	flags.Register(fs, &c.settings)
	return &analysis.Analyzer{Name: name, Doc: doc, Flags: *fs, Run: c.run}
}

func (c *config) run(pass *analysis.Pass) (any, error) {
	if err := c.settings.Validate(); err != nil {
		return nil, err
	}
	opts, ignoreTests := c.settings.Options(), c.settings.SkipsTests()
	for _, file := range pass.Files {
		filename := pass.Fset.File(file.FileStart).Name()
		if ignoreTests && strings.HasSuffix(filename, "_test.go") {
			continue
		}
		src, err := pass.ReadFile(filename)
		if err != nil {
			continue // not a file on disk (cgo output): nothing to format
		}
		for _, fix := range format.Fixes(pass.Fset, file, src, opts) {
			edits := make([]analysis.TextEdit, len(fix.Edits))
			for i, e := range fix.Edits {
				edits[i] = analysis.TextEdit{Pos: e.Pos, End: e.End, NewText: []byte(e.Text)}
			}
			pass.Report(analysis.Diagnostic{
				Pos:            fix.Pos,
				Message:        message,
				SuggestedFixes: []analysis.SuggestedFix{{Message: fixMessage, TextEdits: edits}},
			})
		}
	}
	return nil, nil
}

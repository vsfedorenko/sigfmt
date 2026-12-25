// Package format formats the function signatures of Go source code.
//
// A signature spread over several lines is collapsed to one line when the
// line fits [Options.MaxLineLen]. One that cannot fit is packed: as many
// parameters on each line as the limit allows. Everything else in the file
// is left byte for byte as it was, with one exception: when the source is
// gofmt-formatted, the result is too, so the lines around a rewritten
// signature are realigned the way gofmt lays them out. A file whose lines
// end in "\r\n" keeps those endings.
//
// The package follows go/format: [Source] takes the bytes of a file and
// returns the formatted bytes. [Fixes] returns the same changes as text
// edits, one [Fix] per signature, for analyzers and editors.
package format

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
)

// Defaults for the zero values of [Options].
const (
	DefaultMaxLineLen = 120
	DefaultTabWidth   = 8
)

// Options controls how signatures are formatted.
type Options struct {
	// MaxLineLen is the longest line a signature may sit on, measured in
	// columns. Zero means [DefaultMaxLineLen].
	MaxLineLen int

	// TabWidth is the number of columns a tab counts for. Zero means
	// [DefaultTabWidth].
	TabWidth int

	// PackStructFields packs every func-typed struct field that does not
	// fit one line. When false such a field is treated like a function:
	// a one-parameter-per-line layout is kept.
	PackStructFields bool

	// PackInterfaceMethods does the same for interface methods.
	PackInterfaceMethods bool

	// ParamGroups lists runs of parameter types that stay together on one
	// line when a signature is packed, such as {"context.Context", "*sql.Tx"}.
	// When set, every signature that does not fit one line is packed.
	ParamGroups [][]string

	// Nolint leaves alone the signatures that a //nolint:sigfmt comment
	// covers, or a //nolint for all linters, as golangci-lint does. An
	// analyzer that runs under golangci-lint keeps this false: the linter
	// drops the reports itself, and calls a comment that drops none unused.
	Nolint bool
}

// DefaultOptions returns the options sigfmt uses when nothing is
// configured: 120 columns, tabs 8 wide, struct fields and interface
// methods packed.
func DefaultOptions() Options {
	return Options{
		MaxLineLen:           DefaultMaxLineLen,
		TabWidth:             DefaultTabWidth,
		PackStructFields:     true,
		PackInterfaceMethods: true,
	}
}

// An Edit replaces the source text in [Pos, End) with Text.
type Edit struct {
	Pos, End token.Pos
	Text     string
}

// A Fix is the rewrite of one signature.
type Fix struct {
	// Pos is where the signature closes: the `)` of its results, or of
	// its parameters when the results have none.
	Pos token.Pos

	// Edits are sorted and do not overlap, within the Fix and across the
	// fixes of a file. The first rewrites the signature; any others
	// respace the code around it the way gofmt does once it is rewritten.
	Edits []Edit
}

// Source formats the signatures in src, the text of a Go source file, and
// returns the result. It returns src itself when there is nothing to
// change, and an error when src does not parse.
func Source(src []byte, opts Options) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	// src is the text file was parsed from: there is a formatter.
	fixes := newFormatter(fset, file, src, opts).fixes(file)
	if len(fixes) == 0 {
		return src, nil
	}
	return apply(src, fixes), nil
}

// Fixes returns the fixes for the signatures of file, in source order.
// src is the text file was parsed from, and fset the set it was parsed
// into. Generated files have no fixes.
func Fixes(fset *token.FileSet, file *ast.File, src []byte, opts Options) []Fix {
	f := newFormatter(fset, file, src, opts)
	if f == nil {
		return nil
	}
	fixes := f.fixes(file)
	out := make([]Fix, len(fixes))
	for i, fx := range fixes {
		out[i].Pos = fx.pos
		out[i].Edits = make([]Edit, len(fx.edits))
		for j, e := range fx.edits {
			out[i].Edits[j] = Edit{Pos: f.file.Pos(e.start), End: f.file.Pos(e.end), Text: e.text}
		}
	}
	return out
}

// formatter formats the signatures of one file.
type formatter struct {
	opts Options
	fset *token.FileSet
	file *token.File
	src  []byte

	formatted *bool // the answer of gofmtFormatted, once asked
}

// newFormatter returns nil when src is not the text of file.
func newFormatter(fset *token.FileSet, file *ast.File, src []byte, opts Options) *formatter {
	tf := fset.File(file.FileStart)
	if tf == nil || tf.Size() != len(src) {
		return nil
	}
	if opts.MaxLineLen <= 0 {
		opts.MaxLineLen = DefaultMaxLineLen
	}
	if opts.TabWidth <= 0 {
		opts.TabWidth = DefaultTabWidth
	}
	return &formatter{opts: opts, fset: fset, file: tf, src: src}
}

// edit replaces src[start:end] with text.
type edit struct {
	start, end int
	text       string
}

// fix is a Fix in byte offsets.
type fix struct {
	pos   token.Pos
	edits []edit
}

// fixes returns one fix per signature that changes, in source order.
// Applying them gives the final result: formatting it again changes
// nothing (see formatter.converge).
func (f *formatter) fixes(file *ast.File) []fix {
	if ast.IsGenerated(file) {
		return nil
	}
	if crlf(f.src) {
		return f.crlfFixes()
	}
	return f.converge(file, f.pass(file))
}

// pass returns the fixes of one pass over the signatures: each one is
// laid out against the source as it is.
func (f *formatter) pass(file *ast.File) []fix {
	var fixes []fix
	nolint := f.nolintLines(file)
	end := 0 // end of the previous fix: a signature is never rewritten twice
	for _, sig := range signatures(file, f) {
		line := f.line(sig.pos())
		if slices.ContainsFunc(nolint, func(r lineRange) bool { return r.from <= line && line <= r.to }) {
			continue
		}
		start := f.offset(sig.start)
		text := f.format(sig)
		if text == "" || start < end {
			continue
		}
		end = f.offset(sig.end())
		fixes = append(fixes, fix{pos: sig.pos(), edits: []edit{{start, end, text}}})
	}
	if len(fixes) == 0 {
		return nil
	}
	return f.gofmt(fixes)
}

// apply returns src with the edits of every fix applied.
func apply(src []byte, fixes []fix) []byte {
	var edits []edit
	for _, fx := range fixes {
		edits = append(edits, fx.edits...)
	}
	slices.SortFunc(edits, func(a, b edit) int { return a.start - b.start })

	out := make([]byte, 0, len(src))
	last := 0
	for _, e := range edits {
		out = append(out, src[last:e.start]...)
		out = append(out, e.text...)
		last = e.end
	}
	return append(out, src[last:]...)
}

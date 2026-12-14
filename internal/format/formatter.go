// Package format decides how a signature should look and renders it.
//
// There is one formatter per kind of signature — functions (declarations
// and literals), interface methods and func-typed struct fields — because
// each kind has its own rules: interface methods and struct fields may be
// packed aggressively, struct fields carry a tag that counts against the
// line limit. The shared pieces (collapse, packing, guards) live here and
// in pack.go.
package format

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
	"github.com/vsfedorenko/sigfmt/internal/pkg/text"
	"github.com/vsfedorenko/sigfmt/internal/render"
)

// The texts every diagnostic and its suggested fix carry.
const (
	DiagnosticMessage = "Signature can be formatted more compactly"
	FixMessage        = "Format signature"
)

// Formatter formats one kind of signature.
type Formatter interface {
	// Check returns the signature's new text, or "" when no change is
	// warranted.
	Check(loader *source.Loader, sig *domain.Signature) string
}

// base holds what every formatter shares.
type base struct {
	config config.Settings
	packer packer
}

func newBase(cfg config.Settings, r *render.Renderer) base {
	return base{config: cfg, packer: packer{config: cfg, renderer: r}}
}

// check runs the formatter-specific propose function under the shared
// guards:
//
//   - comment preservation: the renderer rebuilds the signature from the
//     AST alone, so any comment inside the rewritten range would be
//     silently dropped. Signatures whose original source contains a
//     comment are left untouched.
//   - no-op guard: output equal to the existing source (modulo the first
//     line's leading indentation) is not reported.
//
// The loader caches file bytes per pass. When the source cannot be read
// the guards fail open (the diagnostic is kept).
func (b base) check(loader *source.Loader, sig *domain.Signature, propose func(*source.File, *domain.Signature) string) string {
	if sig.FuncType == nil || sig.FuncType.Params == nil {
		return ""
	}
	file := loader.Load(sig.Start)
	if file.OK {
		sig.PrefixText = file.WrappedLinePrefix(sig.Start)
		sig.SuffixText = file.LineSuffix(sig.End)
	}
	newText := propose(file, sig)
	if newText == "" {
		return ""
	}
	original, ok := file.Range(sig.Start, sig.End)
	if !ok {
		return newText // cannot verify — keep the diagnostic
	}
	if containsComment(original) {
		return "" // rewriting would drop the comment — leave the signature alone
	}
	if b.hasMultiLineLiteral(file.Fset(), sig.FuncType) {
		return "" // gofmt would put the literal back on several lines
	}
	if normalizeFirstLineIndent(original) == normalizeFirstLineIndent(newText) {
		return "" // no-op fix — the source is already in the target shape
	}
	return newText
}

// format is the decision every kind shares: collapse to one line when the
// signature fits, otherwise pack it when packing is wanted. packKind is the
// kind's own packing switch (pack-interface-methods, pack-struct-fields).
func (b base) format(file *source.File, sig *domain.Signature, packKind bool) string {
	if b.isOneLine(file, sig) && b.prefixLen(sig)+b.width(sig.OneLineText)+b.braceLen(sig) <= b.config.MaxLineLen {
		// Already on one line, and the line fits up to the end of the
		// signature: any overflow is the doing of what follows it (a
		// struct tag, a one-line body). Splitting the signature would not
		// be the fix for that.
		return ""
	}
	if b.fitsOneLine(sig) {
		return sig.OneLineText
	}
	if len(b.config.ParamGroups) > 0 || packKind ||
		!b.paramsVertical(file, sig) ||
		b.typeParamsUnwrapped(file.Fset(), sig) ||
		b.resultsUnwrapped(file, sig) {
		return b.packer.pack(file, sig)
	}
	return ""
}

// resultsUnwrapped reports whether the results run past the limit on
// their line and are not wrapped yet: they cannot fit even after a `)` on
// a line of its own, and the source has them on the line of their `(`.
// Only wrapping them fixes that, whatever the layout of the params.
func (b base) resultsUnwrapped(file *source.File, sig *domain.Signature) bool {
	fset := file.Fset()
	if !b.packer.resultsOverflow(fset, sig, file.Indent(sig.Start)) {
		return false
	}
	res := sig.FuncType.Results
	return fset.Position(res.Opening).Line == fset.Position(fieldStart(res.List[0])).Line
}

// typeParamsUnwrapped reports whether the type params run past the limit
// on the signature's first line: they overflow in the one-line form and
// the source has them on the line of their `[`. Only wrapping them fixes
// that, whatever the layout of the params.
func (b base) typeParamsUnwrapped(fset *token.FileSet, sig *domain.Signature) bool {
	if !b.packer.typeParamsOverflow(fset, sig) {
		return false
	}
	tp := sig.FuncType.TypeParams
	return fset.Position(tp.Opening).Line == fset.Position(fieldStart(tp.List[0])).Line
}

// fitsOneLine reports whether the whole line fits the limit with the
// signature on it in one-line form: the code before it, the signature and
// the code after it (a body's ` {`, a struct tag). A one-line body after a
// signature that spans several lines does not count: gofmt spreads it, and
// so does the fix when the signature stays on several lines, so counting it
// would wrap a signature that fits once the body has moved.
func (b base) fitsOneLine(sig *domain.Signature) bool {
	return b.prefixLen(sig)+b.width(sig.OneLineText)+b.width(lineRest(sig)) <= b.config.MaxLineLen
}

// braceLen is the width of a body's ` {` when nothing follows it on the
// line. That brace cannot leave the signature's line, so it counts as part
// of the signature; a one-line body after it does not (see format).
func (b base) braceLen(sig *domain.Signature) int {
	if sig.SuffixText == " {" {
		return 2
	}
	return 0
}

// prefixLen is the visual width of the line before the signature.
func (b base) prefixLen(sig *domain.Signature) int { return b.width(sig.PrefixText) }

func (b base) width(s string) int { return text.VisualLength(s, b.config.TabWidth) }

func (b base) isOneLine(file *source.File, sig *domain.Signature) bool {
	fset := file.Fset()
	return fset.Position(sig.Start).Line == fset.Position(sig.End).Line
}

// paramsVertical reports whether the source keeps its params in gofmt's
// vertical layout, which format leaves alone: one field per line. A
// signature still on one line is not in that layout even with a single
// field, so when it runs past the limit it is wrapped like any other, as
// long as the params' `(` itself is within the limit: wrapping after a `(`
// already past it (a func literal deep in a call) would not shorten the line.
func (b base) paramsVertical(file *source.File, sig *domain.Signature) bool {
	params := sig.FuncType.Params.List
	if len(params) > 0 && b.isOneLine(file, sig) && b.paramsOpenFits(file, sig) {
		return false
	}
	return paramsOnSeparateLines(file.Fset(), params)
}

// paramsOpenFits reports whether the line up to and including the params'
// `(` fits the limit.
func (b base) paramsOpenFits(file *source.File, sig *domain.Signature) bool {
	head, ok := file.Range(sig.Start, sig.FuncType.Params.Opening+1)
	return ok && b.prefixLen(sig)+b.width(head) <= b.config.MaxLineLen
}

// paramsOnSeparateLines reports whether every parameter starts on its own
// line (one per line). A mixed layout is reformatted.
func paramsOnSeparateLines(fset *token.FileSet, params []*ast.Field) bool {
	if len(params) <= 1 {
		return true
	}
	firstLine := fset.Position(fieldStart(params[0])).Line
	for _, f := range params[1:] {
		if fset.Position(fieldStart(f)).Line == firstLine {
			return false
		}
	}
	return true
}

func fieldStart(f *ast.Field) token.Pos {
	if len(f.Names) > 0 {
		return f.Names[0].Pos()
	}
	return f.Type.Pos()
}

// oneLineLiteralMax is gofmt's size limit for a struct or interface
// literal kept on one line (go/printer isOneLineFieldList).
const oneLineLiteralMax = 30

// hasMultiLineLiteral reports whether the signature holds a struct or
// interface type literal that gofmt always prints on several lines: more
// than one field or method, a tag, or a single entry over gofmt's size
// limit. The renderer writes every type on one line, so rewriting such a
// signature would give a fix that gofmt undoes (or, before the renderer
// joined elements with ";", invalid Go) — leave it alone.
func (b base) hasMultiLineLiteral(fset *token.FileSet, ft *ast.FuncType) bool {
	found := false
	ast.Inspect(ft, func(n ast.Node) bool {
		var fl *ast.FieldList
		switch t := n.(type) {
		case *ast.StructType:
			fl = t.Fields
		case *ast.InterfaceType:
			fl = t.Methods
		}
		if fl != nil && !b.fitsOneLineLiteral(fset, fl) {
			found = true
		}
		return !found
	})
	return found
}

// fitsOneLineLiteral mirrors gofmt's rule for keeping a struct or
// interface literal on one line: empty, or one entry with no tag whose
// type, plus one column when it has names, is at most 30 columns.
func (b base) fitsOneLineLiteral(fset *token.FileSet, fl *ast.FieldList) bool {
	switch {
	case len(fl.List) == 0:
		return true
	case len(fl.List) > 1 || fl.List[0].Tag != nil:
		return false
	}
	f := fl.List[0]
	size := len(b.packer.renderer.Node(fset, f.Type))
	if len(f.Names) > 0 {
		size++ // gofmt counts the names as one blank
	}
	return size <= oneLineLiteralMax
}

// containsComment reports whether the signature's original source text
// contains a line (`//`) or block (`/*`) comment marker. Signatures contain
// only identifiers, types, and punctuation — never string literals — so the
// textual scan cannot false-positive.
func containsComment(src string) bool {
	for i := 0; i+1 < len(src); i++ {
		if src[i] == '/' && (src[i+1] == '/' || src[i+1] == '*') {
			return true
		}
	}
	return false
}

// normalizeFirstLineIndent trims leading whitespace of the first line: the
// packer re-derives indentation from the file, and a signature starting at
// column 0 vs column 1 renders identically apart from that prefix.
func normalizeFirstLineIndent(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimLeft(s[:i], " \t") + s[i:]
	}
	return strings.TrimLeft(s, " \t")
}

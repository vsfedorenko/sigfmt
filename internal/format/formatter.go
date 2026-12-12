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
	if normalizeFirstLineIndent(original) == normalizeFirstLineIndent(newText) {
		return "" // no-op fix — the source is already in the target shape
	}
	return newText
}

// format is the decision every kind shares: collapse to one line when the
// signature fits, otherwise pack it when packing is wanted. packKind is the
// kind's own packing switch (pack-interface-methods, pack-struct-fields).
func (b base) format(file *source.File, sig *domain.Signature, packKind bool) string {
	if b.fitsOneLine(file, sig) {
		if b.isOneLine(file, sig) {
			return ""
		}
		return sig.OneLineText
	}
	if len(b.config.ParamGroups) > 0 || packKind || !paramsOnSeparateLines(file.Fset(), sig.FuncType.Params.List) {
		return b.packer.pack(file, sig)
	}
	return ""
}

// fitsOneLine reports whether the one-line form, plus its suffix (struct
// tag), fits the limit at the signature's indentation.
func (b base) fitsOneLine(file *source.File, sig *domain.Signature) bool {
	indentLen := text.VisualLength(file.Indent(sig.Start), b.config.TabWidth)
	oneLineLen := text.VisualLength(sig.OneLineText, b.config.TabWidth)
	suffixLen := text.VisualLength(sig.SuffixText, b.config.TabWidth)
	return indentLen+oneLineLen+suffixLen <= b.config.MaxLineLen
}

func (b base) isOneLine(file *source.File, sig *domain.Signature) bool {
	fset := file.Fset()
	return fset.Position(sig.Start).Line == fset.Position(sig.End).Line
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

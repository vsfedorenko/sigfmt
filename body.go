package sigfmt

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
)

// bodyEdit returns the edit that spreads a one-line body over several
// lines, one statement per line, the way gofmt lays it out after a
// signature that spans several lines. It reports false when the body is
// not on the signature's last line, or holds a comment or a label, which
// are left for gofmt.
func bodyEdit(fset *token.FileSet, file *ast.File, src *source.File, sig *domain.Signature, body *ast.BlockStmt) (analysis.TextEdit, bool) {
	if body == nil || !body.Lbrace.IsValid() || !body.Rbrace.IsValid() {
		return analysis.TextEdit{}, false
	}
	line := fset.Position(sig.End).Line
	if fset.Position(body.Lbrace).Line != line || fset.Position(body.Rbrace).Line != line {
		return analysis.TextEdit{}, false
	}
	for _, cg := range file.Comments {
		if cg.Pos() < body.Rbrace && cg.End() > body.Lbrace {
			return analysis.TextEdit{}, false
		}
	}

	indent := src.Indent(sig.Start)
	var b strings.Builder
	b.WriteString("{\n")
	for _, stmt := range body.List {
		if _, ok := stmt.(*ast.LabeledStmt); ok {
			return analysis.TextEdit{}, false
		}
		text, ok := src.Range(stmt.Pos(), stmt.End())
		if !ok {
			return analysis.TextEdit{}, false
		}
		b.WriteString(indent + "\t" + text + "\n")
	}
	b.WriteString(indent + "}")
	return analysis.TextEdit{Pos: body.Lbrace, End: body.Rbrace + 1, NewText: []byte(b.String())}, true
}

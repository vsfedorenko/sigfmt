// Package astinfo turns AST nodes into domain.Signature values.
package astinfo

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/pkg/field"
	"github.com/vsfedorenko/sigfmt/internal/render"
)

// Extractor extracts signature information from AST nodes.
type Extractor struct {
	renderer *render.Renderer
}

// New creates a new Extractor.
func New(renderer *render.Renderer) *Extractor {
	return &Extractor{renderer: renderer}
}

// FuncDecl extracts a function or method declaration.
func (e *Extractor) FuncDecl(fset *token.FileSet, decl *ast.FuncDecl) *domain.Signature {
	head := "func " + decl.Name.Name
	if decl.Recv != nil {
		head = "func " + e.renderer.FieldList(fset, decl.Recv, "(", ")") + " " + decl.Name.Name
	}
	return e.signature(fset, decl.Type.Func, head, decl.Type)
}

// FuncLit extracts a function literal.
func (e *Extractor) FuncLit(fset *token.FileSet, lit *ast.FuncLit) *domain.Signature {
	return e.signature(fset, lit.Type.Func, "func", lit.Type)
}

// Method extracts an interface method. Interface methods are always
// declared with a single name.
func (e *Extractor) Method(fset *token.FileSet, names []*ast.Ident, ft *ast.FuncType) *domain.Signature {
	if len(names) == 0 {
		return nil
	}
	return e.signature(fset, names[0].Pos(), names[0].Name, ft)
}

// StructField extracts a func-typed struct field. A field may be declared
// with several names (`Handler, Fallback func(...)`); all of them are
// rendered and rewritten together — dropping any would silently delete a
// struct field.
func (e *Extractor) StructField(fset *token.FileSet, names []*ast.Ident, ft *ast.FuncType) *domain.Signature {
	if len(names) == 0 {
		return nil
	}
	return e.signature(fset, names[0].Pos(), field.RenderNames(names)+" func", ft)
}

// FuncType extracts a named func type (`type Handler func(...)`). The
// signature starts at its `func` keyword: the name and any type params
// before it stay as written and count as the line's prefix. It returns nil
// when the keyword has no position.
func (e *Extractor) FuncType(fset *token.FileSet, ft *ast.FuncType) *domain.Signature {
	if !ft.Func.IsValid() || ft.Params == nil {
		return nil
	}
	return e.signature(fset, ft.Func, "func", ft)
}

// signature builds the Signature spanning start to the end of the params
// or results. It returns nil when a position is missing.
func (e *Extractor) signature(fset *token.FileSet, start token.Pos, head string, ft *ast.FuncType) *domain.Signature {
	end := ft.Params.End()
	diagPos := ft.Params.Closing
	if ft.Results != nil {
		end = ft.Results.End()
		if ft.Results.Closing.IsValid() {
			diagPos = ft.Results.Closing
		}
	}
	if !start.IsValid() || !end.IsValid() {
		return nil
	}

	var sb strings.Builder
	sb.WriteString(head)
	if ft.TypeParams != nil {
		sb.WriteString(e.renderer.FieldList(fset, ft.TypeParams, "[", "]"))
	}
	sb.WriteString(e.renderer.FieldList(fset, ft.Params, "(", ")"))
	if ft.Results != nil {
		sb.WriteString(e.renderer.Results(fset, ft.Results))
	}

	return &domain.Signature{
		Start:       start,
		End:         end,
		DiagPos:     diagPos,
		Head:        head,
		OneLineText: sb.String(),
		FuncType:    ft,
	}
}

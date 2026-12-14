package render

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/scanner"
	"go/token"
	"strings"

	"github.com/vsfedorenko/sigfmt/internal/pkg/field"
)

// Renderer handles AST-to-text rendering and indentation calculations.
type Renderer struct {
	tabWidth int
}

// New creates a new Renderer.
func New(tabWidth int) *Renderer {
	return &Renderer{tabWidth: tabWidth}
}

// Results converts the results list (return values) to a string.
// It handles cases with and without parentheses.
func (r *Renderer) Results(fset *token.FileSet, results *ast.FieldList) string {
	if results == nil || len(results.List) == 0 {
		return ""
	}

	// Special case: Single unnamed result doesn't need parentheses
	if len(results.List) == 1 && len(results.List[0].Names) == 0 {
		return " " + r.Node(fset, results.List[0].Type)
	}

	return " " + r.FieldList(fset, results, "(", ")")
}

// Node converts an AST node to its string representation.
func (r *Renderer) Node(fset *token.FileSet, n ast.Node) string {
	if n == nil {
		return ""
	}

	// Optimization: Direct dispatch for FieldList
	if fl, ok := n.(*ast.FieldList); ok {
		return r.FieldList(fset, fl, "(", ")")
	}

	// Fast path: the plain type expressions that dominate parameter lists
	// (identifiers, qualified names, pointers, slices/arrays/maps/chans of
	// those) render identically to go/printer but without its tabwriter
	// machinery — profiling showed printer.Fprint at ~68% of analyzer
	// allocations.
	if s, ok := plainTypeString(n); ok {
		return s
	}

	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, n); err != nil {
		return ""
	}
	if strings.Contains(buf.String(), "\n") {
		// The printer keeps the source's line breaks, and how it spaces a
		// binary expression depends on them: `A[0%\n\t0]` would join to
		// `A[0% 0]`, where gofmt writes `A[0%0]` on one line. Printed
		// without positions it lays the node out as if written on one
		// line; only struct and interface types stay multi-line.
		// The first print succeeded, so this one cannot fail.
		buf.Reset()
		_ = printer.Fprint(&buf, token.NewFileSet(), n)
	}

	return normalizeSpacing(buf.String())
}

// plainTypeString renders simple type expressions without go/printer.
// The ok result is false for anything with literals, composite structure,
// ellipses, funcs, interfaces, structs or generics — those keep the
// printer path, whose output normalizeSpacing joins onto one line.
func plainTypeString(n ast.Node) (string, bool) {
	switch t := n.(type) {
	case *ast.Ident:
		return t.Name, true
	case *ast.SelectorExpr:
		prefix, ok := plainTypeString(t.X)
		if !ok {
			return "", false
		}
		return prefix + "." + t.Sel.Name, true
	case *ast.StarExpr:
		prefix, ok := plainTypeString(t.X)
		if !ok {
			return "", false
		}
		return "*" + prefix, true
	case *ast.ArrayType:
		if t.Len != nil {
			return "", false // sized arrays may carry expressions
		}
		elem, ok := plainTypeString(t.Elt)
		if !ok {
			return "", false
		}
		return "[]" + elem, true
	case *ast.MapType:
		key, ok := plainTypeString(t.Key)
		if !ok {
			return "", false
		}
		val, ok := plainTypeString(t.Value)
		if !ok {
			return "", false
		}
		return "map[" + key + "]" + val, true
	case *ast.ChanType:
		elem, ok := plainTypeString(t.Value)
		if !ok {
			return "", false
		}
		switch t.Dir {
		case ast.RECV:
			return "<-chan " + elem, true
		case ast.SEND:
			return "chan<- " + elem, true
		default:
			return "chan " + elem, true
		}
	case *ast.Ellipsis:
		elem, ok := plainTypeString(t.Elt)
		if !ok {
			return "", false
		}
		return "..." + elem, true
	}
	return "", false
}

// normalizeSpacing joins go/printer output onto one line. The printer
// keeps a composite type multi-line when it was multi-line in the source
// (`interface {\n\t*S\n\tast.Node\n}`), and there a newline separates
// elements: replacing it with a space would give invalid Go. The text is
// scanned as Go tokens and re-joined the way gofmt writes a one-line form:
//
//   - a newline that ends an element becomes "; " (`interface{ *S; ast.Node }`),
//     or a space before the closing brace;
//   - no space after `(` or `[`, and a trailing comma before `)` or `]`
//     is dropped (`func(a int, b string)`);
//   - `interface {` and `struct {` lose the space before the brace;
//   - any other whitespace becomes one space.
//
// Token text, string and rune literals included, is copied byte for byte.
func normalizeSpacing(src string) string {
	fset := token.NewFileSet()
	file := fset.AddFile("", -1, len(src))
	var s scanner.Scanner
	s.Init(file, []byte(src), nil, 0)

	var sb strings.Builder
	sb.Grow(len(src))

	prev := token.ILLEGAL
	prevEnd := 0
	semi := false // a newline ended the previous element
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON && lit == "\n" {
			semi = true // automatic semicolon: the newline after an element
			continue
		}
		off := file.Offset(pos)
		text := lit
		if text == "" {
			text = tok.String()
		}
		if prev != token.ILLEGAL {
			sb.WriteString(separator(prev, tok, src[prevEnd:off], semi, &sb))
		}
		sb.WriteString(src[off : off+len(text)])
		prev, prevEnd, semi = tok, off+len(text), false
	}
	return sb.String()
}

// separator returns what goes between two tokens given the whitespace gap
// between them in the printer output. It may trim a trailing comma from sb.
func separator(prev, next token.Token, gap string, semi bool, sb *strings.Builder) string {
	closing := next == token.RPAREN || next == token.RBRACK
	switch {
	case semi && next == token.RBRACE:
		return " "
	case semi && !closing:
		return "; "
	case (prev == token.INTERFACE || prev == token.STRUCT) && next == token.LBRACE:
		return ""
	case prev == token.LBRACE && next == token.RBRACE:
		return ""
	case gap == "":
		return ""
	case closing:
		if prev == token.COMMA && strings.Contains(gap, "\n") {
			out := strings.TrimSuffix(sb.String(), ",")
			sb.Reset()
			sb.WriteString(out)
		}
		return ""
	case (prev == token.LPAREN || prev == token.LBRACK) && strings.Contains(gap, "\n"):
		return ""
	default:
		return " "
	}
}

// FieldList converts a list of fields (parameters, results, generics) to a comma-separated string.
func (r *Renderer) FieldList(fset *token.FileSet, fl *ast.FieldList, openBracket, closeBracket string) string {
	if fl == nil || len(fl.List) == 0 {
		return openBracket + closeBracket
	}

	var sb strings.Builder
	sb.WriteString(openBracket)

	for i, f := range fl.List {
		if i > 0 {
			sb.WriteString(", ")
		}

		names := field.RenderNames(f.Names)
		if names != "" {
			sb.WriteString(names)
			sb.WriteString(" ")
		}

		sb.WriteString(r.Node(fset, f.Type))
	}

	sb.WriteString(closeBracket)
	return sb.String()
}

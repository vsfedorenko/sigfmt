package format

import (
	"go/ast"
	"go/printer"
	"go/token"
	"strings"
)

// noLines is an empty file set. Printed against it a node has no line
// information, so go/printer lays it out as if it were written on one
// line, whatever line breaks the source has.
var noLines = token.NewFileSet()

// expr returns the gofmt text of a type or expression on one line.
//
// The text holds a newline only when gofmt never writes the node on one
// line: a struct or interface type with several fields, a tag, or a single
// field over go/printer's size limit. A signature with such a type is left
// alone (see formatter.format).
func (f *formatter) expr(n ast.Expr) string {
	// The plain types that fill most parameter lists need no printer.
	if s, ok := plainType(n); ok {
		return s
	}
	var sb strings.Builder
	if err := printer.Fprint(&sb, f.fset, n); err != nil {
		return "\n" // unprintable: never rewrite
	}
	if strings.Contains(sb.String(), "\n") {
		// The printer kept the line breaks of the source, such as those
		// of a func type with a parameter per line. Print again without
		// them. (Not the first time round: without line information the
		// printer spreads the body of a func literal.)
		sb.Reset()
		_ = printer.Fprint(&sb, noLines, n) // printed once already: cannot fail
	}
	return sb.String()
}

// plainType prints identifiers, qualified names and the pointers, slices,
// maps, channels and variadics built from them, exactly as go/printer does
// but without its cost.
func plainType(n ast.Expr) (string, bool) {
	switch t := n.(type) {
	case *ast.Ident:
		return t.Name, true
	case *ast.SelectorExpr:
		if x, ok := plainType(t.X); ok {
			return x + "." + t.Sel.Name, true
		}
	case *ast.StarExpr:
		if x, ok := plainType(t.X); ok {
			return "*" + x, true
		}
	case *ast.Ellipsis:
		if t.Elt == nil {
			return "", false
		}
		if elem, ok := plainType(t.Elt); ok {
			return "..." + elem, true
		}
	case *ast.ArrayType:
		if t.Len != nil {
			return "", false // the length may be any expression
		}
		if elem, ok := plainType(t.Elt); ok {
			return "[]" + elem, true
		}
	case *ast.MapType:
		key, ok := plainType(t.Key)
		if !ok {
			return "", false
		}
		if value, ok := plainType(t.Value); ok {
			return "map[" + key + "]" + value, true
		}
	case *ast.ChanType:
		elem, ok := plainType(t.Value)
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
	}
	return "", false
}

// field returns a field's names and type: `a, b int`, or `int` alone.
func (f *formatter) field(fld *ast.Field) string {
	typ := f.expr(fld.Type)
	if len(fld.Names) == 0 {
		return typ
	}
	return names(fld.Names) + " " + typ
}

// fieldList returns the fields between the given brackets on one line.
func (f *formatter) fieldList(fl *ast.FieldList, open, closing string) string {
	var sb strings.Builder
	sb.WriteString(open)
	for i, fld := range fl.List {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(f.field(fld))
	}
	sb.WriteString(closing)
	return sb.String()
}

// results returns the results as they follow the parameters, leading space
// included: ` error`, ` (int, error)`, or nothing.
func (f *formatter) results(fl *ast.FieldList) string {
	switch {
	case fl == nil || len(fl.List) == 0:
		return ""
	case bare(fl):
		return " " + f.expr(fl.List[0].Type)
	}
	return " " + f.fieldList(fl, "(", ")")
}

// bare reports whether the results are a single unnamed type, which gofmt
// writes without parentheses.
func bare(results *ast.FieldList) bool {
	return len(results.List) == 1 && len(results.List[0].Names) == 0
}

// names joins identifiers with ", ".
func names(idents []*ast.Ident) string {
	if len(idents) == 1 {
		return idents[0].Name
	}
	var sb strings.Builder
	for i, id := range idents {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(id.Name)
	}
	return sb.String()
}

// width is the number of columns s takes, a tab counting for TabWidth.
func (f *formatter) width(s string) int {
	n := 0
	for _, r := range s {
		if r == '\t' {
			n += f.opts.TabWidth
		} else {
			n++
		}
	}
	return n
}

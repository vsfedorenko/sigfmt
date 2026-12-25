package format

import (
	"go/ast"
	"go/token"
	"slices"
)

// kind is where a signature appears. Each kind has its own packing rule.
type kind int

const (
	funcSig   kind = iota // function, method, func literal
	methodSig             // interface method
	fieldSig              // func-typed struct field
	typeSig               // named func type, or that of a variable, map or slice
)

// signature is one signature of a file. The text from start to end() is
// what a fix rewrites.
type signature struct {
	kind  kind
	typ   *ast.FuncType
	start token.Pos

	// head is the text before the type parameters and parameters:
	// `func (r *T) Name`, `func` for a literal or a func type,
	// `Method` for an interface method, `A, B func` for a struct field.
	head string

	// tagged marks a struct field with a tag. The tag ends whichever line
	// the signature closes on, so every packed line leaves room for it.
	tagged bool
}

// end is the end of the results, or of the parameters when there are none.
func (s *signature) end() token.Pos {
	if s.typ.Results != nil {
		return s.typ.Results.End()
	}
	return s.typ.Params.End()
}

// pos is where the signature is reported: its last closing parenthesis.
func (s *signature) pos() token.Pos {
	if res := s.typ.Results; res != nil && res.Closing.IsValid() {
		return res.Closing
	}
	return s.typ.Params.Closing
}

// signatures returns the signatures of file in source order.
//
// A signature is rewritten as a whole, so the struct and interface types
// inside one (a parameter, a result, a type constraint) are not visited:
// their edits would overlap the signature's own.
func signatures(file *ast.File, f *formatter) []*signature {
	var sigs []*signature
	add := func(k kind, start token.Pos, head string, ft *ast.FuncType) *signature {
		if !start.IsValid() || ft.Params == nil {
			return nil
		}
		sig := &signature{kind: k, typ: ft, start: start, head: head}
		sigs = append(sigs, sig)
		return sig
	}

	// oneLiners counts the enclosing blocks written on one line, such as
	// the body of `func (s *S) Len() int { return len(s.items) }`, and the
	// struct and interface types, such as `struct{ F func(a int) }`. gofmt
	// spreads one as soon as something inside it spans several lines, which
	// moves everything on the line. A signature in there is measured
	// against a line that would no longer exist, so it is left alone.
	var (
		stack     []ast.Node
		oneLiners int
	)
	oneLiner := func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			return n.Rbrace.IsValid() && f.line(n.Lbrace) == f.line(n.Rbrace)
		case *ast.StructType:
			return !f.multiLine(n.Struct, n.Fields)
		case *ast.InterfaceType:
			return !f.multiLine(n.Interface, n.Methods)
		}
		return false
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			if oneLiner(stack[len(stack)-1]) {
				oneLiners--
			}
			stack = stack[:len(stack)-1]
			return true
		}
		if ft, ok := n.(*ast.FuncType); ok {
			// The type of a declaration, a literal, a method or a field is
			// added with it, below. A type that names or holds a func type
			// has a signature that starts at the `func` keyword: what is
			// before it, such as `map[string]`, stays as written and counts
			// as the line's prefix. Func types elsewhere, as in the
			// assertion `v.(func(a int))`, are part of an expression and
			// are left alone.
			switch stack[len(stack)-1].(type) {
			case *ast.TypeSpec, *ast.ValueSpec, *ast.MapType, *ast.ArrayType:
				if oneLiners == 0 {
					add(typeSig, ft.Func, "func", ft)
				}
			}
			return false
		}
		stack = append(stack, n)
		if oneLiner(n) {
			oneLiners++
		}
		if oneLiners > 0 {
			return true
		}

		switch n := n.(type) {
		case *ast.FuncDecl:
			head := "func " + n.Name.Name
			if n.Recv != nil {
				head = "func " + f.fieldList(n.Recv, "(", ")") + " " + n.Name.Name
			}
			add(funcSig, n.Type.Func, head, n.Type)
		case *ast.FuncLit:
			add(funcSig, n.Type.Func, "func", n.Type)
		case *ast.InterfaceType:
			for _, m := range n.Methods.List {
				if ft, ok := m.Type.(*ast.FuncType); ok && len(m.Names) > 0 {
					add(methodSig, m.Names[0].Pos(), m.Names[0].Name, ft)
				}
			}
		case *ast.StructType:
			for _, fld := range n.Fields.List {
				// A field may declare several names at once
				// (`OnOpen, OnClose func(...)`): the head carries all
				// of them, so none is lost in the rewrite.
				if ft, ok := fld.Type.(*ast.FuncType); ok && len(fld.Names) > 0 {
					if sig := add(fieldSig, fld.Names[0].Pos(), names(fld.Names)+" func", ft); sig != nil {
						sig.tagged = fld.Tag != nil
					}
				}
			}
		}
		return true
	})

	slices.SortFunc(sigs, func(a, b *signature) int { return int(a.start - b.start) })
	return sigs
}

// multiLine reports whether a struct or interface type has its fields on
// lines of their own. A one-line `struct{ F func(a int) }` is what gofmt
// keeps for a single short field: wrapping the field inside it would make
// gofmt spread the whole type, a larger change than the fix shows.
func (f *formatter) multiLine(keyword token.Pos, fields *ast.FieldList) bool {
	if fields == nil || !fields.Closing.IsValid() {
		return false
	}
	return f.line(keyword) != f.line(fields.Closing)
}

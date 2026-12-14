package render

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNode(t *testing.T) {
	fset := token.NewFileSet()
	r := New(8)

	tests := []struct {
		name     string
		node     ast.Node
		expected string
	}{
		{"Ident", &ast.Ident{Name: "int"}, "int"},
		{"StarExpr", &ast.StarExpr{X: &ast.Ident{Name: "Context"}}, "*Context"},
		{"SelectorExpr", &ast.SelectorExpr{X: &ast.Ident{Name: "context"}, Sel: &ast.Ident{Name: "Context"}}, "context.Context"},
		{"ArrayType", &ast.ArrayType{Elt: &ast.Ident{Name: "string"}}, "[]string"},
		{"MapType", &ast.MapType{Key: &ast.Ident{Name: "string"}, Value: &ast.Ident{Name: "int"}}, "map[string]int"},
		{"FuncType", &ast.FuncType{Params: &ast.FieldList{List: []*ast.Field{{Type: &ast.Ident{Name: "int"}}}}}, "func(int)"},
		{"InterfaceType", &ast.InterfaceType{Methods: &ast.FieldList{}}, "interface{}"},
		{"EmptyFieldList", &ast.FieldList{}, "()"},
		{"NilNode", nil, ""},

		// fast-path branches of plainTypeString (62.9% -> full)
		{"ChanRecv", &ast.ChanType{Dir: ast.RECV, Value: &ast.Ident{Name: "int"}}, "<-chan int"},
		{"ChanSend", &ast.ChanType{Dir: ast.SEND, Value: &ast.Ident{Name: "int"}}, "chan<- int"},
		{"ChanBoth", &ast.ChanType{Dir: ast.RECV | ast.SEND, Value: &ast.Ident{Name: "int"}}, "chan int"},
		{"Ellipsis", &ast.Ellipsis{Elt: &ast.Ident{Name: "int"}}, "...int"},
		{"ChanOfPtr", &ast.ChanType{Dir: ast.RECV, Value: &ast.StarExpr{X: &ast.Ident{Name: "T"}}}, "<-chan *T"},
		{"MapOfSlices", &ast.MapType{Key: &ast.Ident{Name: "string"}, Value: &ast.ArrayType{Elt: &ast.Ident{Name: "byte"}}}, "map[string][]byte"},
		{"SizedArrayFallsBackToPrinter", &ast.ArrayType{Len: &ast.Ident{Name: "N"}, Elt: &ast.Ident{Name: "byte"}}, "[N]byte"},
		{"ChanOfSizedArray", &ast.ChanType{Dir: ast.RECV, Value: &ast.ArrayType{Len: &ast.Ident{Name: "N"}, Elt: &ast.Ident{Name: "byte"}}}, "<-chan [N]byte"},
		{"EllipsisOfSizedArray", &ast.Ellipsis{Elt: &ast.ArrayType{Len: &ast.Ident{Name: "N"}, Elt: &ast.Ident{Name: "byte"}}}, "...[N]byte"},
		{"MapOfChan", &ast.MapType{Key: &ast.ChanType{Dir: ast.SEND, Value: &ast.Ident{Name: "int"}}, Value: &ast.Ident{Name: "bool"}}, "map[chan<- int]bool"},
		{"StructFallsBackToPrinter", &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{{Type: &ast.Ident{Name: "int"}}}}}, "struct{ int }"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, r.Node(fset, tt.node))
		})
	}
}

func TestFieldList(t *testing.T) {
	fset := token.NewFileSet()
	r := New(8)

	tests := []struct {
		name         string
		fieldList    *ast.FieldList
		openBracket  string
		closeBracket string
		expected     string
	}{
		{"Empty", &ast.FieldList{}, "(", ")", "()"},
		{"SingleNamed", &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{{Name: "a"}}, Type: &ast.Ident{Name: "int"}}}}, "(", ")", "(a int)"},
		{"MultipleNamed", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "a"}}, Type: &ast.Ident{Name: "int"}},
			{Names: []*ast.Ident{{Name: "b"}}, Type: &ast.Ident{Name: "string"}},
		}}, "(", ")", "(a int, b string)"},
		{"MultipleSameType", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "a"}, {Name: "b"}}, Type: &ast.Ident{Name: "int"}},
		}}, "(", ")", "(a, b int)"},
		{"Mixed", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "a"}, {Name: "b"}}, Type: &ast.Ident{Name: "int"}},
			{Names: []*ast.Ident{{Name: "c"}}, Type: &ast.Ident{Name: "string"}},
		}}, "(", ")", "(a, b int, c string)"},
		{"TypeParams", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "T"}}, Type: &ast.Ident{Name: "any"}},
			{Names: []*ast.Ident{{Name: "R"}}, Type: &ast.Ident{Name: "comparable"}},
		}}, "[", "]", "[T any, R comparable]"},
		{"Variadic", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "args"}}, Type: &ast.Ellipsis{Elt: &ast.Ident{Name: "interface{}"}}},
		}}, "(", ")", "(args ...interface{})"},
		{"FuncTypeParam", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "fn"}}, Type: &ast.FuncType{
				Params:  &ast.FieldList{List: []*ast.Field{{Type: &ast.Ident{Name: "int"}}}},
				Results: &ast.FieldList{List: []*ast.Field{{Type: &ast.Ident{Name: "string"}}}},
			}},
		}}, "(", ")", "(fn func(int) string)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, r.FieldList(fset, tt.fieldList, tt.openBracket, tt.closeBracket))
		})
	}
}

func TestResults(t *testing.T) {
	fset := token.NewFileSet()
	r := New(8)

	tests := []struct {
		name     string
		results  *ast.FieldList
		expected string
	}{
		{"Empty", &ast.FieldList{}, ""},
		{"SingleUnnamed", &ast.FieldList{List: []*ast.Field{{Type: &ast.Ident{Name: "error"}}}}, " error"},
		{"SingleNamed", &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{{Name: "err"}}, Type: &ast.Ident{Name: "error"}}}}, " (err error)"},
		{"MultipleUnnamed", &ast.FieldList{List: []*ast.Field{
			{Type: &ast.Ident{Name: "int"}},
			{Type: &ast.Ident{Name: "error"}},
		}}, " (int, error)"},
		{"MultipleNamed", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "count"}}, Type: &ast.Ident{Name: "int"}},
			{Names: []*ast.Ident{{Name: "err"}}, Type: &ast.Ident{Name: "error"}},
		}}, " (count int, err error)"},
		{"Mixed", &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{{Name: "count"}}, Type: &ast.Ident{Name: "int"}},
			{Type: &ast.Ident{Name: "error"}},
		}}, " (count int, error)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, r.Results(fset, tt.results))
		})
	}
}

// TestNodeSplitExpression pins how a type split over lines is joined: as
// gofmt writes it on one line, not with a space where the line break was
// (gofmt spaces a binary expression by its depth, which the break changes).
func TestNodeSplitExpression(t *testing.T) {
	src := "package p\n\n" +
		"func (A[0%\n\t0]) M(a [3 *\n\t4]int, b interface {\n\tM()\n\tN(x int,\n\t\ty string)\n}, c interface {\n\t~int |\n\t\t~string\n})\n"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	require.NoError(t, err)
	fn := f.Decls[0].(*ast.FuncDecl)
	r := New(8)

	assert.Equal(t, "A[0%0]", r.Node(fset, fn.Recv.List[0].Type))
	params := fn.Type.Params.List
	assert.Equal(t, "[3 * 4]int", r.Node(fset, params[0].Type))
	assert.Equal(t, "interface{ M(); N(x int, y string) }", r.Node(fset, params[1].Type))
	assert.Equal(t, "interface{ ~int | ~string }", r.Node(fset, params[2].Type))
}

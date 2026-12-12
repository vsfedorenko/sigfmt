package sigfmt

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInlineTypeChecked(t *testing.T) {
	src := "package p\n\nvar a struct{ F func() }\n\nvar b struct {\n\tF func()\n}\n"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	require.NoError(t, err)

	var structs []*ast.StructType
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.StructType); ok {
			structs = append(structs, s)
		}
		return true
	})
	require.Len(t, structs, 2)

	assert.False(t, inlineTypeChecked(fset, structs[0].Struct, structs[0].Fields), "one-line type")
	assert.True(t, inlineTypeChecked(fset, structs[1].Struct, structs[1].Fields), "multi-line type")
	assert.False(t, inlineTypeChecked(fset, structs[1].Struct, nil), "no field list")
	assert.False(t, inlineTypeChecked(fset, structs[1].Struct, &ast.FieldList{}), "no closing brace")
}

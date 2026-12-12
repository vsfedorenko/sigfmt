package render

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNormalizeSpacing verifies that go/printer output is joined onto one
// line as gofmt would write it, with literals preserved byte for byte.
func TestNormalizeSpacing(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"collapse spaces", "a  b\t c", "a b c"},
		{"newline between elements becomes a semicolon", "interface {\n\t*S\n\tast.Node\n}", "interface{ *S; ast.Node }"},
		{"struct fields with a tag", "struct {\n\tA\tint `json:\"a  b\"`\n\tB string\n}", "struct{ A int `json:\"a  b\"`; B string }"},
		{"empty interface", "interface {\n}", "interface{}"},
		{"multi-line params drop the trailing comma", "func(\n\ta int,\n\tb string,\n) error", "func(a int, b string) error"},
		{"multi-line type params", "[\n\tT any,\n]", "[T any]"},
		{"raw string kept", "[len(`a  b`)]byte", "[len(`a  b`)]byte"},
		{"rune literal kept", "[len(\"x\") + ' ']byte", "[len(\"x\") + ' ']byte"},
		{"trim ends", "  x  ", "x"},
		{"empty", "   ", ""},
		{
			"literal spaces preserved",
			`[unsafe.Sizeof("a  b")]byte`,
			`[unsafe.Sizeof("a  b")]byte`,
		},
		{
			"literal with spaces and trailing text",
			`x  [len("k  k")]int  y`,
			`x [len("k  k")]int y`,
		},
		{
			"two literals",
			`f("a  b",  "c   d")`,
			`f("a  b", "c   d")`,
		},
		{
			"escaped quote keeps literal tracking sane",
			`[len("a \"q\"  b")]byte`,
			`[len("a \"q\"  b")]byte`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeSpacing(tt.in)
			assert.Equal(t, tt.want, got, "normalizeSpacing(%q)", tt.in)
		})
	}
}

// TestRenderer_Node_ArrayTypeWithLiteral guards the regression: rendering
// an array type whose length expression contains a string literal with
// consecutive spaces must not collapse them — the old strings.Fields
// normalization rewrote "a  b" into "a b" inside the literal.
func TestRenderer_Node_ArrayTypeWithLiteral(t *testing.T) {
	src := "package p\n\nvar buf [unsafe.Sizeof(\"a  b\")]byte\n"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	require.NoError(t, err)

	var array *ast.ArrayType
	ast.Inspect(f, func(n ast.Node) bool {
		if at, ok := n.(*ast.ArrayType); ok {
			array = at
		}
		return true
	})
	require.NotNil(t, array, "no ArrayType found in source")

	got := New(8).Node(fset, array)
	want := `[unsafe.Sizeof("a  b")]byte`
	assert.Equal(t, want, got, "Node()")
}

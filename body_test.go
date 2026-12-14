package sigfmt

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
)

// TestOneLineBodySpread pins the raw fix text, before any formatter runs:
// when a signature is wrapped, a one-line body after it is spread over
// lines the way gofmt does, so the fix alone leaves the file gofmt-clean.
func TestOneLineBodySpread(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "empty body",
			src:  "package p\n\nfunc Beta(firstArgument string, secondArgument int) {}\n",
			want: "package p\n\nfunc Beta(firstArgument string,\n\tsecondArgument int) {\n}\n",
		},
		{
			name: "one statement",
			src:  "package p\n\nfunc Alpha(firstArgument string, secondArgument int) error { return nil }\n",
			want: "package p\n\nfunc Alpha(firstArgument string,\n\tsecondArgument int) error {\n\treturn nil\n}\n",
		},
		{
			name: "one statement per line",
			src:  "package p\n\nfunc Gamma(firstArgument string, secondArgument int) { a(); b() }\n",
			want: "package p\n\nfunc Gamma(firstArgument string,\n\tsecondArgument int) {\n\ta()\n\tb()\n}\n",
		},
		{
			name: "a literal keeps the indentation of its line",
			src:  "package p\n\nfunc f() {\n\tcall(func(firstArgument string, secondArgument int) error { return nil })\n}\n",
			want: "package p\n\nfunc f() {\n\tcall(func(firstArgument string,\n\t\tsecondArgument int,\n\t) error {\n\t\treturn nil\n\t})\n}\n",
		},
		{
			name: "a body with a comment is left for gofmt",
			src:  "package p\n\nfunc Delta(firstArgument string, secondArgument int) { /* x */ }\n",
			want: "package p\n\nfunc Delta(firstArgument string,\n\tsecondArgument int) { /* x */ }\n",
		},
		{
			name: "a body with a label is left for gofmt",
			src:  "package p\n\nfunc Omega(firstArgument string, secondArgument int) { L: goto L }\n",
			want: "package p\n\nfunc Omega(firstArgument string,\n\tsecondArgument int) { L: goto L }\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := fuzzApply(t, tt.src, "-max-line-len=40")
			require.True(t, ok)
			assert.Equal(t, tt.want, got)
		})
	}

	// Every case without a comment or label is a gofmt fixed point as is.
	for _, tt := range tests[:4] {
		formatted, err := format.Source([]byte(tt.want))
		require.NoError(t, err)
		assert.Equal(t, tt.want, string(formatted), tt.name)
	}
}

func TestBodyEditGuards(t *testing.T) {
	src := "package p\n\nfunc f(a int) { g() }\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	require.NoError(t, err)
	decl := file.Decls[0].(*ast.FuncDecl)
	sig := &domain.Signature{Start: decl.Type.Func, End: decl.Type.End()}

	_, ok := bodyEdit(fset, file, &source.File{}, sig, nil)
	assert.False(t, ok, "no body")

	_, ok = bodyEdit(fset, file, &source.File{}, sig, decl.Body)
	assert.False(t, ok, "unreadable source")

	// A nil signature reports nothing.
	p := &PluginLineWrap{}
	p.checkFunc(nil, file, nil, decl.Body, nil, nil)
}

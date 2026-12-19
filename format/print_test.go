package format

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"strings"
	"testing"
)

// parseFile parses src and returns its formatter.
func parseFile(t *testing.T, src string) (*formatter, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return newFormatter(fset, file, []byte(src), DefaultOptions()), file
}

// TestExpr pins how a type split over lines in the source is written on
// one line: as gofmt writes it, not with a space where each break was.
func TestExpr(t *testing.T) {
	const src = "package p\n\nfunc F(\n" +
		"\ta [3 *\n\t\t4]int,\n" +
		"\tc func(\n\t\tx int,\n\t\ty string,\n\t) error,\n" +
		"\td struct {\n\t\tA int\n\t},\n" +
		"\te interface {\n\t},\n" +
		"\tf interface {\n\t\t~int |\n\t\t\t~string\n\t},\n" +
		"\tg map[string][]*pkg.Type,\n" +
		"\th ...<-chan int,\n" +
		") {\n}\n"
	want := []string{
		"[3 * 4]int",
		"func(x int, y string) error",
		"struct{ A int }",
		"interface{}",
		"interface{ ~int | ~string }",
		"map[string][]*pkg.Type",
		"...<-chan int",
	}
	f, file := parseFile(t, src)
	params := file.Decls[0].(*ast.FuncDecl).Type.Params.List
	for i, p := range params {
		if got := f.expr(p.Type); got != want[i] {
			t.Errorf("param %s: got %q, want %q", p.Names[0], got, want[i])
		}
	}

	// gofmt spaces a binary expression by its depth, which a line break
	// in the source changes.
	f, file = parseFile(t, "package p\n\nfunc (A[0%\n\t0]) M() {}\n")
	recv := file.Decls[0].(*ast.FuncDecl).Recv.List[0].Type
	if got, want := f.expr(recv), "A[0%0]"; got != want {
		t.Errorf("receiver: got %q, want %q", got, want)
	}
}

// Types gofmt never writes on one line come back with their newlines,
// which is how format knows to leave the signature alone.
func TestExprMultiLine(t *testing.T) {
	const src = "package p\n\nfunc F(\n" +
		"\ta struct {\n\t\tA int\n\t\tB string\n\t},\n" +
		"\tb struct {\n\t\tA int `json:\"a\"`\n\t},\n" +
		"\tc interface {\n\t\tM(firstArgument, secondArgument int) error\n\t},\n" +
		") {\n}\n"
	f, file := parseFile(t, src)
	for _, p := range file.Decls[0].(*ast.FuncDecl).Type.Params.List {
		if got := f.expr(p.Type); !strings.Contains(got, "\n") {
			t.Errorf("param %s: got %q on one line", p.Names[0], got)
		}
	}
}

// plainType is a shortcut around go/printer: it must print the same text.
func TestPlainType(t *testing.T) {
	types := []string{
		"int", "pkg.Type", "*T", "**pkg.T", "[]byte", "[][]*T", "map[string]int",
		"map[pkg.K][]*pkg.V", "chan int", "<-chan *T", "chan<- []T", "...string", "...*pkg.T",
	}
	for _, typ := range types {
		f, file := parseFile(t, "package p\n\nfunc F(x "+typ+") {}\n")
		expr := file.Decls[0].(*ast.FuncDecl).Type.Params.List[0].Type

		got, ok := plainType(expr)
		if !ok {
			t.Errorf("%s: not a plain type", typ)
			continue
		}
		var want strings.Builder
		if err := printer.Fprint(&want, f.fset, expr); err != nil {
			t.Fatal(err)
		}
		if got != want.String() {
			t.Errorf("%s: plainType %q, go/printer %q", typ, got, want.String())
		}
	}

	for _, typ := range []string{
		"[4]int", "func()", "struct{}", "T[int]", "map[string]func()", "map[[4]int]string", "chan struct{}",
		"*[4]int", "[][4]int", "...func()", "pkg.T[int]",
	} {
		_, file := parseFile(t, "package p\n\nfunc F(x "+typ+") {}\n")
		if got, ok := plainType(file.Decls[0].(*ast.FuncDecl).Type.Params.List[0].Type); ok {
			t.Errorf("%s: plainType = %q, want it left to go/printer", typ, got)
		}
	}
}

func TestPlainTypeEllipsis(t *testing.T) {
	if _, ok := plainType(&ast.Ellipsis{}); ok {
		t.Error("plainType of ... without a type: want it left to go/printer")
	}
}

// A file with syntax errors can leave holes in the tree: signatures
// without parameters or without a place are skipped.
func TestSignaturesIncomplete(t *testing.T) {
	f, file := parseFile(t, "package p\n\nfunc F(a int) {}\n\ntype T struct {\n\tF func()\n}\n")
	file.Decls[0].(*ast.FuncDecl).Type.Params = nil
	if got := signatures(file, f); len(got) != 1 || got[0].kind != fieldSig {
		t.Errorf("got %d signatures, want only the struct field", len(got))
	}
	if f.multiLine(file.Pos(), nil) || f.multiLine(file.Pos(), &ast.FieldList{}) {
		t.Error("a type without a field list or a closing brace is not multi-line")
	}
}

func TestWidth(t *testing.T) {
	f := &formatter{opts: Options{TabWidth: 4}}
	for s, want := range map[string]int{"": 0, "abc": 3, "\t": 4, "\t\tx": 9, "héllo": 5} {
		if got := f.width(s); got != want {
			t.Errorf("width(%q) = %d, want %d", s, got, want)
		}
	}
}

package format_test

import (
	"bytes"
	"flag"
	gofmt "go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/flags"
)

var update = flag.Bool("update", false, "update the .golden files")

// TestGolden formats every testdata/**/*.input file and compares the
// result with the .golden file next to it. As in gofmt's tests, the first
// line of an input may give flags: `//sigfmt -line-length=80`.
//
// Run `go test ./format -update` to rewrite the golden files.
func TestGolden(t *testing.T) {
	for _, input := range inputFiles(t) {
		name := strings.TrimSuffix(input, ".input")
		title := filepath.ToSlash(strings.TrimPrefix(name, "testdata"+string(filepath.Separator)))
		t.Run(title, func(t *testing.T) {
			src, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}
			got := formatSource(t, src, inputOptions(t, src))

			golden := name + ".golden"
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s: formatted source differs from %s\n--- got ---\n%s", input, golden, got)
			}
		})
	}
}

// inputFiles returns the paths of the testdata/**/*.input files.
func inputFiles(t *testing.T) []string {
	t.Helper()
	var inputs []string
	err := filepath.WalkDir("testdata", func(path string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(path, ".input") {
			inputs = append(inputs, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 {
		t.Fatal("no testdata")
	}
	return inputs
}

// A source with "\r\n" line endings is formatted as the same source with
// "\n" endings is, and keeps its own: every golden case is run with them.
func TestCRLF(t *testing.T) {
	crlf := func(src []byte) []byte { return bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n")) }
	for _, input := range inputFiles(t) {
		t.Run(filepath.ToSlash(input), func(t *testing.T) {
			src, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(strings.TrimSuffix(input, ".input") + ".golden")
			if err != nil {
				t.Fatal(err)
			}
			if got := formatSource(t, crlf(src), inputOptions(t, src)); !bytes.Equal(got, crlf(want)) {
				t.Errorf("the result is not the golden file with \\r\\n endings\n%q", got)
			}
		})
	}
}

// A fix of a "\r\n" source is reported where its signature closes.
func TestCRLFFixPos(t *testing.T) {
	src := []byte("package p\r\n\r\nfunc F(\r\n\ta int,\r\n) error {\r\n\treturn nil\r\n}\r\n")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	fixes := format.Fixes(fset, file, src, format.DefaultOptions())
	if len(fixes) != 1 {
		t.Fatalf("got %d fixes, want 1", len(fixes))
	}
	if got, want := fset.Position(fixes[0].Pos).Offset, bytes.IndexByte(src, ')'); got != want {
		t.Errorf("the fix is at offset %d, want %d", got, want)
	}
}

// What the parser makes of a broken source has no fixes.
func TestCRLFBroken(t *testing.T) {
	src := []byte("package p\r\n\r\nfunc F(\r\n\ta int,\r\n) error {\r\n")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, parser.ParseComments)
	if err == nil {
		t.Fatal("the source parses")
	}
	if fixes := format.Fixes(fset, file, src, format.DefaultOptions()); len(fixes) != 0 {
		t.Errorf("got %v, want no fixes", fixes)
	}
}

// inputOptions returns the options an input file asks for on its first
// line, or the defaults.
func inputOptions(t *testing.T, src []byte) format.Options {
	t.Helper()
	opts := format.DefaultOptions()
	line, _, _ := bytes.Cut(src, []byte("\n"))
	if args, ok := strings.CutPrefix(string(line), "//sigfmt "); ok {
		var s config.Settings
		fs := flag.NewFlagSet("sigfmt", flag.ContinueOnError)
		flags.Register(fs, &s)
		if err := fs.Parse(strings.Fields(args)); err != nil {
			t.Fatal(err)
		}
		opts = s.Options()
	}
	return opts
}

// formatSource formats src and checks what must hold for any input:
//
//   - the result parses, and formatting it again changes nothing;
//   - a gofmt-formatted source stays gofmt-formatted;
//   - Fixes describes the same change as Source, in sorted edits that do
//     not overlap.
func formatSource(t *testing.T, src []byte, opts format.Options) []byte {
	t.Helper()
	got, err := format.Source(src, opts)
	if err != nil {
		t.Fatalf("Source: %v", err)
	}

	again, err := format.Source(got, opts)
	if err != nil {
		t.Fatalf("the result does not parse: %v\n%s", err, got)
	}
	if !bytes.Equal(again, got) {
		t.Errorf("formatting the result again changes it\n--- first ---\n%s--- second ---\n%s", got, again)
	}

	if isGofmt(src) && !isGofmt(got) {
		t.Errorf("a gofmt-formatted source is no longer gofmt-formatted\n%s", got)
	}

	if fixed := applyFixes(t, src, opts); !bytes.Equal(fixed, got) {
		t.Errorf("Fixes and Source disagree\n--- Fixes ---\n%s--- Source ---\n%s", fixed, got)
	}
	return got
}

func isGofmt(src []byte) bool {
	out, err := gofmt.Source(src)
	return err == nil && bytes.Equal(out, src)
}

// applyFixes applies the edits of format.Fixes to src.
func applyFixes(t *testing.T, src []byte, opts format.Options) []byte {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var out []byte
	last := 0
	for _, fix := range format.Fixes(fset, file, src, opts) {
		if !fix.Pos.IsValid() {
			t.Errorf("fix without a position")
		}
		for _, e := range fix.Edits {
			start, end := fset.Position(e.Pos).Offset, fset.Position(e.End).Offset
			if start < last || end < start {
				t.Fatalf("edits overlap or are out of order at offset %d", start)
			}
			out = append(out, src[last:start]...)
			out = append(out, e.Text...)
			last = end
		}
	}
	return append(out, src[last:]...)
}

func TestSource(t *testing.T) {
	tests := []struct {
		name string
		max  int
		src  string
		want string // "" means unchanged
	}{
		{
			name: "collapse",
			src:  "package p\n\nfunc F(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n",
			want: "package p\n\nfunc F(a int, b string) error {\n\treturn nil\n}\n",
		},
		{
			name: "pack",
			max:  40,
			src:  "package p\n\ntype I interface {\n\tDo(alpha int, beta string, gamma float64) error\n}\n",
			want: "package p\n\ntype I interface {\n\tDo(alpha int, beta string,\n\t\tgamma float64) error\n}\n",
		},
		{
			name: "nothing to do returns the source",
			src:  "package p\n\nfunc F(a int) {}\n",
		},
		{
			name: "generated files are left alone",
			src:  "// Code generated by x. DO NOT EDIT.\n\npackage p\n\nfunc F(\n\ta int,\n) {\n}\n",
		},
		{
			name: "a comment inside a signature keeps it as it is",
			src:  "package p\n\nfunc F(\n\ta int, // first\n\tb string,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "a //line directive does not move the layout",
			src:  "package p\n\n//line other.go:100\nfunc F(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n",
			want: "package p\n\n//line other.go:100\nfunc F(a int, b string) error {\n\treturn nil\n}\n",
		},
		{
			name: "several names of one struct field are kept",
			src:  "package p\n\ntype S struct {\n\tOnOpen, OnClose func(\n\t\tid int,\n\t) error\n}\n",
			want: "package p\n\ntype S struct {\n\tOnOpen, OnClose func(id int) error\n}\n",
		},
		{
			name: "a signature inside a one-line body is left alone",
			max:  60,
			src:  "package p\n\nfunc markTree(n *Node) { walkTree(n, \"\", func(path string, n *Node) { n.mark++ }) }\n",
		},
		{
			name: "a result kept in parentheses",
			src:  "package p\n\nfunc F(\n\ta int,\n) (int) {\n\treturn 0\n}\n",
			want: "package p\n\nfunc F(a int) int {\n\treturn 0\n}\n",
		},
		{
			name: "a result that needs its parentheses is left alone",
			src:  "package p\n\nfunc F(\n\ta int,\n) (A[0]) {\n}\n",
		},
		{
			name: "a one-line struct type is left alone",
			max:  30,
			src:  "package p\n\ntype T struct{ F func(first, second int) }\n",
		},
		{
			name: "zero options mean the default limits",
			max:  -1,
			src:  "package p\n\nfunc F(\n\ta int,\n) {\n}\n",
			want: "package p\n\nfunc F(a int) {\n}\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := format.DefaultOptions()
			switch {
			case tt.max < 0:
				opts = format.Options{}
			case tt.max > 0:
				opts.MaxLineLen = tt.max
			}
			got := string(formatSource(t, []byte(tt.src), opts))
			want := tt.want
			if want == "" {
				want = tt.src
			}
			if got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestSourceSyntaxError(t *testing.T) {
	if _, err := format.Source([]byte("package p\n\nfunc F( {\n"), format.DefaultOptions()); err == nil {
		t.Error("Source of invalid Go: want an error")
	}
}

// TestSourceGofmt pins what happens around a rewritten signature in a
// gofmt-formatted file: the result is what gofmt would make of it.
func TestSourceGofmt(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{
			name: "a one-line body is spread after a wrapped signature",
			src:  "package p\n\nfunc Alpha(firstArgument string, secondArgument int) error { return nil }\n",
			want: "package p\n\nfunc Alpha(firstArgument string,\n\tsecondArgument int) error {\n\treturn nil\n}\n",
		},
		{
			name: "its statements go one to a line",
			src:  "package p\n\nfunc Gamma(firstArgument string, secondArgument int) { a(); b() }\n",
			want: "package p\n\nfunc Gamma(firstArgument string,\n\tsecondArgument int) {\n\ta()\n\tb()\n}\n",
		},
		{
			name: "an empty body too",
			src:  "package p\n\nfunc Beta(firstArgument string, secondArgument int) {}\n",
			want: "package p\n\nfunc Beta(firstArgument string,\n\tsecondArgument int) {\n}\n",
		},
		{
			name: "a literal's body keeps the indentation of its line",
			src:  "package p\n\nfunc f() {\n\tcall(func(firstArgument string, secondArgument int) error { return nil })\n}\n",
			want: "package p\n\nfunc f() {\n\tcall(func(firstArgument string,\n\t\tsecondArgument int,\n\t) error {\n\t\treturn nil\n\t})\n}\n",
		},
		{
			name: "trailing comments around a wrapped field are realigned",
			src: "package p\n\ntype T struct {\n" +
				"\tName string                                               // the name\n" +
				"\tRuns func(firstArgument string, secondArgument int) error // the runner\n" +
				"\tLast bool                                                 // the end\n}\n",
			want: "package p\n\ntype T struct {\n" +
				"\tName string // the name\n" +
				"\tRuns func(firstArgument string,\n\t\tsecondArgument int,\n\t) error // the runner\n" +
				"\tLast bool // the end\n}\n",
		},
		{
			name: "collapsed fields are aligned with their neighbours",
			src:  "package p\n\ntype T struct {\n\tOnOpen func(\n\t\tid int,\n\t) error\n\tOnShutdown func(\n\t\tid int,\n\t) error\n}\n",
			want: "package p\n\ntype T struct {\n\tOnOpen     func(id int) error\n\tOnShutdown func(id int) error\n}\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !isGofmt([]byte(tt.src)) {
				t.Fatal("the source must be gofmt-formatted")
			}
			opts := format.DefaultOptions()
			opts.MaxLineLen = 40
			if got := string(formatSource(t, []byte(tt.src), opts)); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// A file gofmt would rewrite anyway gets its signatures formatted and
// nothing else: sigfmt does not format what it did not change.
func TestSourceNotGofmt(t *testing.T) {
	const (
		src = "package p\n\ntype T struct {\n" +
			"\tName string     // the name\n" +
			"\tRuns func(firstArgument string, secondArgument int) error    // the runner\n}\n" +
			"func Alpha(firstArgument string, secondArgument int) error { return nil }\n"
		want = "package p\n\ntype T struct {\n" +
			"\tName string     // the name\n" +
			"\tRuns func(firstArgument string,\n\t\tsecondArgument int,\n\t) error    // the runner\n}\n" +
			"func Alpha(firstArgument string,\n\tsecondArgument int) error { return nil }\n"
	)
	opts := format.DefaultOptions()
	opts.MaxLineLen = 40
	if got := string(formatSource(t, []byte(src), opts)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFixes(t *testing.T) {
	const src = "package p\n\ntype T struct {\n\tOnOpen func(\n\t\tid int,\n\t) error\n\tOnShutdown bool\n}\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	fixes := format.Fixes(fset, file, []byte(src), format.DefaultOptions())
	if len(fixes) != 1 {
		t.Fatalf("got %d fixes, want 1", len(fixes))
	}
	fix := fixes[0]
	if got, want := fset.Position(fix.Pos).String(), "src.go:6:2"; got != want {
		t.Errorf("fix reported at %s, want %s: the closing parenthesis", got, want)
	}
	// The signature itself, with the padding gofmt aligns it by.
	if got, want := fix.Edits[0].Text, "OnOpen     func(id int) error"; got != want {
		t.Errorf("edit text %q, want %q", got, want)
	}

	// A source that is not the text the file was parsed from has no fixes.
	if got := format.Fixes(fset, file, []byte(src+"\n"), format.DefaultOptions()); got != nil {
		t.Errorf("Fixes with another source = %v, want none", got)
	}
}

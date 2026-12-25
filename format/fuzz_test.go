package format_test

import (
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
)

// corpus holds sources that have tripped the formatter before, or are
// built to: extreme parameter lists, nested generics, comments in odd
// places, //line directives, struct tags. They seed FuzzSource, so plain
// `go test` checks each of them against the invariants in formatSource.
var corpus = []string{
	// Hostile signatures.

	// Many parameters that no longer fit one line — packing path.
	"package g\n\nfunc Many(a1, a2 int, b1, b2 string, c1, c2 bool, d float64, e rune, f byte,\n\tg1, g2, g3, g4, g5, g6, g7, g8 int, h [16]byte, i chan int, j map[string]int,\n\tk func(), l interface{}, m any, n error, o ...int) {\n\t_ = a1\n}\n",

	// Nested generics with unions and constraints.
	"package g\n\nfunc Nested[T any, U ~int | ~string, V comparable](\n\tt T,\n\tu U,\n\tv V,\n) (r1 T, r2 U, r3 V) {\n\treturn t, u, v\n}\n",

	// Generic receiver with pointer-of-pointer parameter.
	"package g\n\ntype Container[T any] struct{ val T }\n\nfunc (c *Container[T]) Get(\n\tother *Container[T],\n\tdeep ***T,\n) T {\n\treturn c.val\n}\n",

	// Variadic of a map of slice of funcs.
	"package g\n\nfunc OnlyVariadic(\n\trest ...map[string][]func(int) error,\n) {\n}\n",

	// Curried function return type.
	//nolint:dupword // "func() func()" is a legitimate curried type, not a typo
	"package g\n\nfunc Curried(\n\tx int,\n) func() func() error {\n\treturn nil\n}\n",

	// Struct field with func type (packing path).
	"package g\n\ntype Handler struct {\n\tProcess func(\n\t\tctx int,\n\t\tevent string,\n\t) error\n}\n",

	// Interface method with multi-line params (aggressive packing).
	"package g\n\ntype Service interface {\n\tDo(\n\t\tctx int,\n\t\tid string,\n\t) error\n}\n",

	// Single very long parameter (no split possible inside one param).
	"package g\n\nfunc OneHuge(\n\tparam map[string]map[int][]func(string) (map[string]error, error),\n) error {\n\treturn nil\n}\n",

	// Type params too long for the first line, with and without params
	// (type-param wrapping path).
	"package g\n\nfunc Wrap[FirstKeyTypeParameter comparable, SecondValueTypeParameter any, ThirdAccumulatorTypeParameterName ~int | ~int64](a FirstKeyTypeParameter, b SecondValueTypeParameter) {\n}\n\nfunc WrapNoParams[FirstKeyTypeParameter comparable, SecondValueTypeParameter any, ThirdAccumulatorTypeParameterName ~int]() (int, error) {\n\treturn 0, nil\n}\n",

	// Results too long even after a `)` on its own line, on a func and an
	// interface method (result-wrapping path).
	"package g\n\nfunc Load(path string, mode int) (configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPathOnDisk string, err error) {\n\tpanic(0)\n}\n\ntype Fetcher interface {\n\tFetch(key string) (valueBytesByName map[string][]byte, revisionNumber int64, servedFromCache bool, servedByNode string, err error)\n}\n",

	// Comments inside and around signatures: none may be lost.

	// Trailing parameter comments.
	"package p\n\nfunc A(\n\ta int, // param a\n\tb string, // param b\n) error {\n\treturn nil\n}\n",

	// Standalone comment line inside the parameter list.
	"package p\n\nfunc B(\n\t// ctx is required\n\tctx context.Context,\n\tname string,\n) error {\n\treturn nil\n}\n",

	// Comment before the closing paren.
	"package p\n\nfunc C(\n\ta int,\n\tb int,\n\t// both required\n) error {\n\treturn nil\n}\n",

	// Block comment inside the signature.
	"package p\n\nfunc D(\n\ta int, /* alpha */\n\tb int,\n) error {\n\treturn nil\n}\n",

	// Comment in a long signature that cannot collapse (packing path).
	"package p\n\nfunc E(ctx context.Context, request *Request, options map[string]string, // options map\n\ttimeout time.Duration, retries int, logger *Logger) (*Response, error) {\n\treturn nil, nil\n}\n",

	// Comment in an interface method.
	"package p\n\ntype I interface {\n\tM(\n\t\ta int, // a\n\t\tb int, // b\n\t) error\n}\n",

	// Comment in a struct field with func type.
	"package p\n\ntype S struct {\n\tF func(\n\t\tx int, // x\n\t\ty int,\n\t) error\n}\n",

	// Doc comment above the func is OUTSIDE the signature: collapsing is
	// still allowed; the doc comment must survive untouched.
	"package p\n\n// F does nothing.\nfunc F(\n\ta int,\n\tb int,\n) {\n}\n",

	// Mixed: one commented signature (must be skipped) and one clean
	// signature (must still be collapsed).
	"package p\n\nfunc G(\n\ta int, // keep me\n\tb int,\n) {\n}\n\nfunc H(\n\ta int,\n\tb int,\n) {\n}\n",

	// Generic function with comments inside the parameter list — the
	// generics renderer branch (#61) must skip it, not rewrite it.
	"package p\n\nfunc Map[T any, U any](\n\titems []T, // input slice\n\tfn func(T) U, // mapping fn\n) []U {\n\treturn nil\n}\n",
	// Generic interface method: comment inside the parameters of a method
	// whose interface type is generic.
	"package p\n\ntype I[T any] interface {\n\tM(\n\t\tx T, // x\n\t) T\n}\n",
	// Multi-name struct field (Handler, Fallback) with a comment inside
	// the func-typed field signature — the multi-name renderer branch must
	// skip the whole field, keeping every name.
	"package p\n\ntype T struct {\n\tHandler, Fallback func(\n\t\tw string, // w\n\t\tr string,\n\t) error\n}\n",
	// Variadic parameter carrying a trailing comment — the ellipsis
	// branch must skip the signature.
	"package p\n\nfunc V(\n\ta int, // a\n\trest ...string, // rest\n) error {\n\treturn nil\n}\n",
	// Method with a receiver and a commented parameter list — the
	// receiver-prefix branch must skip it.
	"package p\n\ntype S struct{}\n\nfunc (s *S) M(\n\tx int, // x\n\ty int,\n) error {\n\treturn nil\n}\n",
	// Struct tag after a commented func-typed field: the tag is outside
	// the rewritten span and must survive untouched.
	"package p\n\ntype T struct {\n\tF func(\n\t\tx int, // x\n\t\ty int,\n\t) error `json:\"f\"`\n}\n",
	// Plain-type fast path (#53): every parameter type is a plain
	// identifier rendered without go/printer — a comment must still veto
	// the rewrite before the fast path runs.
	"package p\n\nfunc FP(\n\ta int, // a\n\tb string, // b\n\tc bool, // c\n\tr rune, // r\n) error {\n\treturn nil\n}\n",

	// //line directives: layout goes by where the text really is.

	// //line directive remapping a signature to another file's coordinates.
	"package p\n\n//line other.go:100\nfunc F(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n",

	// /*line*/ block form of the same directive.
	"package p\n\n/*line other.go:42:7*/\nfunc G(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n",

	// Directive between declarations: the renderer must still resolve
	// indents of the following signature without panicking.
	"package p\n\nfunc H(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n\n//line gen.go:500\nfunc I(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n",

	// Interface method after a directive.
	"package p\n\n//line other.go:7\ntype I interface {\n\tM(\n\t\ta int,\n\t\tb string,\n\t) error\n}\n",

	// Struct func-field after a directive.
	"package p\n\n//line other.go:9\ntype S struct {\n\tF func(\n\t\tx int,\n\t\ty string,\n\t) error\n}\n",

	// Code that parses but does not compile must still parse after.

	// A single result in parentheses whose index is no type: without the
	// parentheses `A[000]` is no longer a type (found by FuzzSource).
	"package p\n\nfunc f(\n\ta int,\n) (A[000]) {\n}\n",

	// Windows line endings.

	// "\r\n" throughout, with a raw string and a comment that hold line
	// ends too.
	"package p\r\n\r\nvar s = `a\r\nb`\r\n\r\n/* c\r\n d */\r\nfunc F(\r\n\ta int, b string,\r\n) error {\r\n\treturn nil\r\n}\r\n",

	// "\r\n" on some lines only.
	"package p\r\n\nfunc F(\r\n\ta int,\n\tb string,\r\n) error {\n\treturn nil\r\n}\n",

	// Struct tags: they count against the line and stay as written.

	// Short signature + short tag: collapses, tag keeps the line under the
	// limit trivially.
	"package g\n\ntype S struct {\n\tHandler func(\n\t\tw int,\n\t\tr string,\n\t) error `json:\"handler\"`\n}\n",

	// Short signature + LONG tag: without tag awareness the collapsed line
	// would exceed 120 (signature ~30 + tag ~95); it must stay split.
	"package g\n\ntype S struct {\n\tHandler func(\n\t\tw int,\n\t\tr string,\n\t) error `json:\"handler\" validate:\"required,min=1,max=64,oneof=start stop restart\" yaml:\"handler_key_for_serialization\"`\n}\n",

	// Many parameters + tag: packing must budget the tag (and results)
	// into the last line's width.
	"package g\n\ntype Registry struct {\n\tProcessOrderEntry func(\n\t\tfirstParameterName string,\n\t\tsecondParameterName int64,\n\t\tthirdParameterName int,\n\t\tfourthParameterName string,\n\t) (result string, err error) `json:\"process_order_entry\" validate:\"required\"`\n}\n",

	// Multi-name field + tag: every name and the tag must survive.
	"package g\n\ntype Multi struct {\n\tOnEvent, OnSignal func(\n\t\tid string,\n\t) error `json:\"on_event\"`\n}\n",

	// Already-shaped one-liner with a tag: fits — must be left alone
	// (idempotence on clean input).
	"package g\n\ntype Clean struct {\n\tSimple func(id string) error `json:\"simple\"`\n}\n",

	// Tagged field inside a struct whose neighbours also carry tags (the
	// aligned-table case): the rewrite must not fight the layout.
	"package g\n\ntype Table struct {\n\tAddr    string `json:\"addr\"`\n\tHandler func(\n\t\tw int,\n\t\tr string,\n\t) error `json:\"handler\"`\n\tTimeout int `json:\"timeout\"`\n}\n",

	// A nolint comment that covers the first signature of two on one line, and
	// one in an aligned block.
	"package p\n\nfunc f() {\n\tg(func(\n\t\ta int,\n\t) {\n\t}, func(\n\t\tb int,\n\t) { //nolint:sigfmt\n\t})\n}\n",
	"package p\n\ntype T struct {\n\t//nolint:sigfmt\n\tF func(\n\t\ta int,\n\t)\n\tLong func(\n\t\ta int,\n\t)\n}\n",
}

// FuzzSource checks, for any source that parses, that formatting it
// holds the invariants of formatSource at several line limits, and that
// no comment is lost.
//
//	go test ./format -fuzz=FuzzSource -fuzztime=60s
//
// New failures land in testdata/fuzz/FuzzSource and are replayed by
// plain `go test`.
func FuzzSource(f *testing.F) {
	for _, src := range corpus {
		f.Add(src)
	}
	inputs, _ := filepath.Glob("testdata/*/*.input")
	nested, _ := filepath.Glob("testdata/*/*/*.input")
	for _, input := range append(inputs, nested...) {
		src, err := os.ReadFile(input)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(src))
	}

	f.Fuzz(func(t *testing.T, src string) {
		for _, limit := range []int{120, 60} {
			opts := format.DefaultOptions()
			opts.MaxLineLen = limit
			opts.Nolint = limit == 60 // on for one of the two
			if _, err := format.Source([]byte(src), opts); err != nil {
				t.Skip("the source does not parse")
			}
			got := formatSource(t, []byte(src), opts)
			if in, out := comments(src), comments(string(got)); in != out {
				t.Errorf("limit %d: %d comments in, %d out\n%s", limit, in, out, got)
			}
		}
	})
}

// comments counts the comments of src.
func comments(src string) int {
	var s scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(src))
	s.Init(file, []byte(src), nil, scanner.ScanComments)
	n := 0
	for {
		_, tok, _ := s.Scan()
		switch tok {
		case token.EOF:
			return n
		case token.COMMENT:
			n++
		}
	}
}

// TestCorpusLineLimit checks that formatting never makes the longest line
// of a file longer than both the limit and what the source already had.
func TestCorpusLineLimit(t *testing.T) {
	opts := format.DefaultOptions()
	for i, src := range corpus {
		got, err := format.Source([]byte(src), opts)
		if err != nil {
			t.Fatalf("corpus[%d]: %v", i, err)
		}
		if in, out := longestLine(src), longestLine(string(got)); out > max(in, opts.MaxLineLen) {
			t.Errorf("corpus[%d]: longest line grew from %d to %d columns\n%s", i, in, out, got)
		}
	}
}

func longestLine(src string) int {
	longest := 0
	for line := range strings.SplitSeq(src, "\n") {
		longest = max(longest, len(line)+7*strings.Count(line, "\t"))
	}
	return longest
}

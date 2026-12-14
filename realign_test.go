package sigfmt

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"

	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
)

// applyFixes runs the analyzer over one file and applies every suggested
// edit as golangci-lint --fix does: raw, with no gofmt afterwards.
func applyFixes(t *testing.T, src string, args ...string) string {
	t.Helper()

	analyzer := NewAnalyzer()
	require.NoError(t, analyzer.Flags.Parse(args))
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "realign.go", src, parser.ParseComments)
	require.NoError(t, err)

	var edits []analysis.TextEdit
	pass := &analysis.Pass{
		Analyzer: analyzer,
		Fset:     fset,
		Files:    []*ast.File{f},
		ReadFile: func(string) ([]byte, error) { return []byte(src), nil },
		Report: func(d analysis.Diagnostic) {
			for _, fix := range d.SuggestedFixes {
				edits = append(edits, fix.TextEdits...)
			}
		},
	}
	_, err = analyzer.Run(pass)
	require.NoError(t, err)

	sort.Slice(edits, func(a, b int) bool { return edits[a].Pos > edits[b].Pos })
	out := src
	for _, e := range edits {
		start, end := fset.Position(e.Pos).Offset, fset.Position(e.End).Offset
		out = out[:start] + string(e.NewText) + out[end:]
	}
	return out
}

func TestRealign(t *testing.T) {
	tests := []struct {
		name, src, want string
		part            bool // want is a part of the output
		gofmtClean      bool
	}{
		{
			name: "trailing comments of the fields around a wrapped one",
			src: `package p

type T struct {
	Name string // the name
	Runs func(firstArgument string, secondArgument int) error // the runner
	Last bool // the end
}
`,
			want: `package p

type T struct {
	Name string // the name
	Runs func(firstArgument string,
		secondArgument int,
	) error // the runner
	Last bool // the end
}
`,
			gofmtClean: true,
		},
		{
			// The wrapped function's own body is gofmt's to spread out;
			// its neighbour loses the padding either way.
			name: "one-line bodies of the functions around a wrapped one",
			src: `package p

func A() int {}
func B[First comparable, Second any]() (n int) {}
`,
			want: "\nfunc A() int {}\nfunc B[\n",
			part: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, err := format.Source([]byte(tt.src))
			require.NoError(t, err)
			require.NotEqual(t, tt.src, string(src), "the case must start padded")

			got := applyFixes(t, string(src), "-max-line-len=40")
			if tt.part {
				assert.Contains(t, got, tt.want)
			} else {
				assert.Equal(t, tt.want, got)
			}
			if tt.gofmtClean {
				formatted, err := format.Source([]byte(got))
				require.NoError(t, err)
				assert.Equal(t, string(formatted), got)
			}
		})
	}
}

// TestRealignNotGofmtClean pins that sigfmt formats only what it changes:
// in a file gofmt would already rewrite, the lines around a fix stay.
func TestRealignNotGofmtClean(t *testing.T) {
	src := `package p

type T struct {
	Name    string                                               // the name
	Runs func(firstArgument string, secondArgument int) error // the runner
}
`
	got := applyFixes(t, src, "-max-line-len=40")
	assert.Contains(t, got, "\tName    string                                               // the name\n")
	assert.NotContains(t, got, "firstArgument string, secondArgument")
}

func TestRealignGuards(t *testing.T) {
	src := []byte("package p\n\nvar a = 1\n")
	fset := token.NewFileSet()
	tf := fset.AddFile("p.go", -1, len(src))
	tf.SetLinesForContent(src)
	edit := func(start, end int, text string) analysis.TextEdit {
		return analysis.TextEdit{Pos: tf.Pos(start), End: tf.Pos(end), NewText: []byte(text)}
	}

	edits, _ := realign(src, tf, nil)
	assert.Nil(t, edits, "no fixes")
	edits, _ = realign(src, tf, []analysis.TextEdit{edit(11, 14, "var"), edit(12, 13, "x")})
	assert.Nil(t, edits, "overlapping fixes")
	edits, _ = realign(src, tf, []analysis.TextEdit{edit(19, 20, "1 +")})
	assert.Nil(t, edits, "a fix gofmt cannot parse")
}

func TestPairLines(t *testing.T) {
	lines := func(s ...string) [][]byte {
		out := make([][]byte, len(s))
		for i, l := range s {
			out[i] = []byte(l)
		}
		return out
	}
	got := lines("a  b", "f() { return }", "c", "d")
	want := lines("a b", "f() {", "\treturn", "}", "c", "x")
	assert.Equal(t, [][2]int{{0, 0}, {2, 4}}, pairLines(got, want))
}

func TestSpaceRuns(t *testing.T) {
	assert.Equal(t, []spaceRun{{1, 3, " "}, {4, 4, " "}, {5, 5, " "}},
		spaceRuns([]byte("a  b=c\n"), []byte("a b = c\n")))
	assert.Nil(t, spaceRuns([]byte("a b"), []byte("a c")), "another letter")
	assert.Nil(t, spaceRuns([]byte("ab"), []byte("a")), "another length")
}

func TestNearest(t *testing.T) {
	fset := token.NewFileSet()
	tf := fset.AddFile("p.go", -1, 100)
	fixes := []analysis.TextEdit{
		{Pos: tf.Pos(10), End: tf.Pos(20)},
		{Pos: tf.Pos(50), End: tf.Pos(60)},
	}
	assert.Equal(t, 0, nearest(tf, fixes, 0))
	assert.Equal(t, 0, nearest(tf, fixes, 30))
	assert.Equal(t, 1, nearest(tf, fixes, 45))
	assert.Equal(t, 1, nearest(tf, fixes, 90))
}

func TestRealignPendingUnreadFile(t *testing.T) {
	pending := []analysis.Diagnostic{{SuggestedFixes: []analysis.SuggestedFix{{}}}}
	realignPending(&source.File{}, pending)
	assert.Empty(t, pending[0].SuggestedFixes[0].TextEdits)
}

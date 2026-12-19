package format

import (
	"strings"
	"testing"
)

// posOf returns a formatter over src and the offset of the first
// occurrence of marker in it.
func posOf(t *testing.T, src, marker string) (*formatter, int) {
	t.Helper()
	f, _ := parseFile(t, src)
	i := strings.Index(src, marker)
	if i < 0 {
		t.Fatalf("%q not in source", marker)
	}
	return f, i
}

func TestLinePrefixAndSuffix(t *testing.T) {
	const src = "package p\n\n" +
		"var x = func(a int) error { // note\n\treturn nil\n}\n\n" +
		"type S struct {\n\tF func(a int) `json:\"f\" doc:\"http://x\"` // why\n}\n"
	f, i := posOf(t, src, "func(a int) error")
	pos := f.file.Pos(i)
	if got, want := f.linePrefix(pos), "var x = "; got != want {
		t.Errorf("linePrefix = %q, want %q", got, want)
	}
	if got := f.indent(pos); got != "" {
		t.Errorf("indent = %q, want none", got)
	}
	end := f.file.Pos(i + len("func(a int) error"))
	if got, want := f.lineSuffix(end), " {"; got != want {
		t.Errorf("lineSuffix = %q, want %q: the comment does not count", got, want)
	}

	f, i = posOf(t, src, "F func(a int)")
	pos = f.file.Pos(i)
	if got, want := f.indent(pos), "\t"; got != want {
		t.Errorf("indent = %q, want %q", got, want)
	}
	end = f.file.Pos(i + len("F func(a int)"))
	if got, want := f.lineSuffix(end), " `json:\"f\" doc:\"http://x\"`"; got != want {
		t.Errorf("lineSuffix = %q, want %q: a // inside a tag is not a comment", got, want)
	}
	if got := f.lineSuffix(f.file.Pos(len(src))); got != "" {
		t.Errorf("lineSuffix at the end of the file = %q, want none", got)
	}
}

func TestWrappedLinePrefix(t *testing.T) {
	tests := []struct {
		name string
		src  string // the signature starts at the first "func"
		want string
	}{
		{
			name: "no padding",
			src:  "var (\n\tx = func() {}\n)\n",
			want: "\tx = ",
		},
		{
			name: "padding for a line below is dropped",
			src:  "var (\n\tx          = func() {}\n\tlongerName = 1\n)\n",
			want: "\tx = ",
		},
		{
			name: "padding for a line above is kept",
			src:  "var (\n\tlongerName = 1\n\tx          = func() {}\n\ty          = 2\n)\n",
			want: "\tx          = ",
		},
		{
			name: "only as much as the lines above need",
			src:  "var (\n\tabc        = 1\n\tx          = func() {}\n\tlongerName = 2\n)\n",
			want: "\tx   = ",
		},
		{
			name: "a comment line ends the lines above",
			src:  "var (\n\tlongerName = 1\n\t// note\n\tx          = func() {}\n\ty          = 2\n)\n",
			want: "\tx = ",
		},
		{
			name: "a long comment line ends the lines above",
			src:  "var (\n\tlongerName = 1\n\t// abcdefg reaches the column\n\tx          = func() {}\n\ty          = 2\n)\n",
			want: "\tx = ",
		},
		{
			name: "a deeper line ends the lines above",
			src:  "var (\n\tlongerName = g(\n\t\tvalue     +z)\n\tx          = func() {}\n\ty          = 2\n)\n",
			want: "\tx = ",
		},
		{
			name: "a blank line ends the lines above",
			src:  "var (\n\tlongerName = 1\n\n\tx          = func() {}\n\ty          = 2\n)\n",
			want: "\tx = ",
		},
		{
			name: "a key's value is not aligned once wrapped",
			src:  "var m = T{\n\tLongerKey: 1,\n\tK:         func() {},\n}\n",
			want: "\tK: ",
		},
		{
			name: "nor is a string key's",
			src:  "var m = T{\n\t\"longer key\": 1,\n\t\"k\":          func() {},\n}\n",
			want: "\t\"k\": ",
		},
		{
			name: "spaces in a string are not padding",
			src:  "var x = f(\"a  b\", func() {})\n",
			want: "var x = f(\"a  b\", ",
		},
		{
			name: "spaces in a comment are not padding",
			src:  "var x = f(a, /* a  b */ func() {})\n",
			want: "var x = f(a, /* a  b */ ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, i := posOf(t, "package p\n\n"+tt.src, "func")
			if got := f.wrappedLinePrefix(f.file.Pos(i)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

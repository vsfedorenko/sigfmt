package source

import (
	"go/token"
	"testing"
)

func TestLinePrefixAndSuffix(t *testing.T) {
	src := "package p\n\n\tx := func(a int) error { // note\n" +
		"\tF func(a int) `json:\"f\" doc:\"http://x\"` // why\n" +
		"end"
	fset := token.NewFileSet()
	tf := fset.AddFile("p.go", -1, len(src))
	tf.SetLinesForContent([]byte(src))
	f := NewFile(fset, tf, []byte(src))
	at := func(off int) token.Pos { return tf.Pos(off) }

	funcAt := indexOf(t, src, "func(a int) error")
	if got, want := f.LinePrefix(at(funcAt)), "\tx := "; got != want {
		t.Errorf("LinePrefix = %q, want %q", got, want)
	}
	errorEnd := funcAt + len("func(a int) error")
	if got, want := f.LineSuffix(at(errorEnd)), " {"; got != want {
		t.Errorf("LineSuffix = %q, want %q", got, want)
	}

	tagStart := indexOf(t, src, " `json")
	if got, want := f.LineSuffix(at(tagStart)), " `json:\"f\" doc:\"http://x\"`"; got != want {
		t.Errorf("LineSuffix with tag = %q, want %q", got, want)
	}

	if got := f.LineSuffix(at(len(src))); got != "" {
		t.Errorf("LineSuffix at end of content = %q, want empty", got)
	}
	if got := f.LinePrefix(at(len(src) - len("end"))); got != "" {
		t.Errorf("LinePrefix at line start = %q, want empty", got)
	}

	missing := &File{}
	if missing.LinePrefix(at(0)) != "" || missing.LineSuffix(at(0)) != "" {
		t.Error("unreadable file should give empty prefix and suffix")
	}
	short := NewFile(fset, tf, []byte("package p"))
	if short.LinePrefix(at(len(src))) != "" {
		t.Error("position past the content should give an empty prefix")
	}
	if f.LineSuffix(token.NoPos) != "" {
		t.Error("invalid position should give an empty suffix")
	}
}

func indexOf(t *testing.T, s, sub string) int {
	t.Helper()
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	t.Fatalf("%q not found", sub)
	return -1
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
			src:  "var (\n\tx           = func() {}\n\tlongerName = 1\n)\n",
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
			src:  "var (\n\tlongerName = g(\n\t\tvalue     z)\n\tx          = func() {}\n\ty          = 2\n)\n",
			want: "\tx = ",
		},
		{
			name: "a blank line ends the lines above",
			src:  "var (\n\tlongerName = 1\n\n\tx          = func() {}\n\ty          = 2\n)\n",
			want: "\tx = ",
		},
		{
			name: "a struct field keeps the padding above",
			src:  "type S struct {\n\tLongerName int\n\tF          func()\n}\n",
			want: "\tF          ",
		},
		{
			name: "a key's value is not aligned once wrapped",
			src:  "var m = T{\n\tLongerKey: 1,\n\tK:         func() {},\n}\n",
			want: "\tK: ",
		},
		{
			name: "spaces in a string are not padding",
			src:  "var x = f(\"a  b\", func() {})\n",
			want: "var x = f(\"a  b\", ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			tf := fset.AddFile("p.go", -1, len(tt.src))
			tf.SetLinesForContent([]byte(tt.src))
			f := NewFile(fset, tf, []byte(tt.src))
			pos := tf.Pos(indexOf(t, tt.src, "func"))
			if got := f.WrappedLinePrefix(pos); got != tt.want {
				t.Errorf("WrappedLinePrefix = %q, want %q", got, tt.want)
			}
		})
	}

	missing := &File{}
	if missing.WrappedLinePrefix(token.NoPos) != "" {
		t.Error("unreadable file should give an empty prefix")
	}
}

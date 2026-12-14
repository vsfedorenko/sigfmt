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

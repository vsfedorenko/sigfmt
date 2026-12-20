package format

import (
	"reflect"
	"strings"
	"testing"
)

// converge keeps the fixes of the first pass when the passes after it
// cannot be turned back into fixes of the source. format never produces
// such fixes: these are built by hand.
func TestConvergeKeepsFixesItCannotTurnBack(t *testing.T) {
	const src = "package p\n\nfunc F(\n\ta int,\n) {\n}\n"
	pkg := strings.Index(src, "p\n")
	for name, text := range map[string]string{
		"the fixed text does not parse": "",
		"a fix changes a token":         "q",
	} {
		f, file := parseFile(t, src)
		fixes := []fix{{edits: []edit{{pkg, pkg + 1, text}}}}
		if got := f.converge(file, fixes); !reflect.DeepEqual(got, fixes) {
			t.Errorf("%s: fixes changed to %v", name, got)
		}
	}
}

func TestFixesToWithoutASignature(t *testing.T) {
	f, file := parseFile(t, "package p\n\nvar  x = 1\n")
	if fixes, ok := f.fixesTo(file, []byte("package p\n\nvar x = 1\n")); ok {
		t.Errorf("fixes for a change outside every signature: %v", fixes)
	}
}

func TestTokenEdits(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		ok   bool
	}{
		{name: "equal", a: "f(a int)", b: "f(a int)", ok: true},
		{name: "spacing", a: "f(\n\ta int,\n\tb int,\n)", b: "f(a int, b int)", ok: true},
		{name: "a comma added", a: "f(a int, b int)", b: "f(\n\ta int,\n\tb int,\n)", ok: true},
		{name: "commas in both", a: "f(a, b int)", b: "f(\n\ta, b int,\n)", ok: true},
		{name: "another token", a: "x = 1", b: "x = 2"},
		{name: "a carriage return", a: "x = 1\r\n", b: "x = 1\n"},
		{name: "a carriage return in the result", a: "x = 1\n", b: "x = 1\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edits, ok := tokenEdits([]byte(tt.a), []byte(tt.b))
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if !ok {
				return
			}
			if got := string(apply([]byte(tt.a), []fix{{edits: edits}})); got != tt.b {
				t.Errorf("the edits give %q, want %q", got, tt.b)
			}
		})
	}
}

// A signature inside another one, as in a receiver of struct type (which
// parses, though it does not type-check), is rewritten with the outer one.
func TestFixesToNestedSignature(t *testing.T) {
	const src = "package p\n\nfunc (s struct {\n\tF func(a int)\n}) M(\n\ta int,\n) {\n}\n"
	const want = "package p\n\nfunc (s struct {\n\tF func(a int)\n}) M(a int) {\n}\n"
	f, file := parseFile(t, src)
	fixes, ok := f.fixesTo(file, []byte(want))
	if !ok || len(fixes) != 1 {
		t.Fatalf("got %d fixes, ok = %v; want one", len(fixes), ok)
	}
	if got := string(apply([]byte(src), fixes)); got != want {
		t.Errorf("the fixes give %q, want %q", got, want)
	}
}

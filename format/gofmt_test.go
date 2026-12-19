package format

import "testing"

func TestSpacingEdits(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		ok   bool
	}{
		{name: "equal", a: "package p\n", b: "package p\n", ok: true},
		{name: "a body spread over lines", a: "func f() { a(); b() }\n", b: "func f() {\n\ta()\n\tb()\n}\n", ok: true},
		{name: "padding removed", a: "x   int // c\ny string  // d", b: "x int // c\ny string // d", ok: true},
		{name: "space at the end", a: "package p", b: "package p\n", ok: true},
		{name: "space inside a string is not spacing", a: `x = "a  b"`, b: `x = "a b"`},
		{name: "another token", a: "x = 1", b: "x = 2"},
		{name: "fewer tokens", a: "x = 1 + 2", b: "x = 1"},
		{name: "a carriage return", a: "x = 1\r\n", b: "x = 1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edits, ok := spacingEdits([]byte(tt.a), []byte(tt.b))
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

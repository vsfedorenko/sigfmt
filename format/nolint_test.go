package format_test

import (
	"strings"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
)

func TestNolint(t *testing.T) {
	// Each source has signatures that would be collapsed. Those named Skip
	// are covered by a comment, those named Format are not.
	tests := []struct{ name, src string }{
		{"above a function", "//nolint:sigfmt\nfunc Skip(\n\ta int,\n) {\n}\n\nfunc Format(\n\ta int,\n) {\n}\n"},
		{"in a doc comment", "// Skip is wide.\n//\n//nolint:sigfmt // a table\nfunc Skip(\n\ta int,\n) {\n}\n"},
		{"after the signature", "func Skip(\n\ta int,\n) { //nolint:sigfmt\n}\n\nfunc Format(\n\ta int,\n) {\n}\n"},
		{"in the body", "func Format(\n\ta int,\n) {\n\t//nolint:sigfmt\n\t_ = a\n}\n"},
		{"covers the body", "//nolint:sigfmt\nfunc Skip(\n\ta int,\n) {\n\tSkip := func(\n\t\tb int,\n\t) {\n\t}\n\t_ = Skip\n}\n"},
		{"above a statement", "func f() {\n\t//nolint:sigfmt\n\tSkip := func(\n\t\ta int,\n\t) {\n\t}\n\tFormat := func(\n\t\ta int,\n\t) {\n\t}\n\t_, _ = Skip, Format\n}\n"},
		{"above a method", "type I interface {\n\t//nolint:sigfmt\n\tSkip(\n\t\ta int,\n\t)\n\tFormat(\n\t\ta int,\n\t)\n}\n"},
		{"above a type", "//nolint:sigfmt\ntype S struct {\n\tSkip func(\n\t\ta int,\n\t)\n}\n\ntype U struct {\n\tFormat func(\n\t\ta int,\n\t)\n}\n"},
		{"apart from the function", "//nolint:sigfmt\n\nfunc Format(\n\ta int,\n) {\n}\n"},
		{"all linters", "//nolint\nfunc Skip(\n\ta int,\n) {\n}\n"},
		{"all linters, with a reason", "//nolint // a table\nfunc Skip(\n\ta int,\n) {\n}\n"},
		{"all linters by name", "//nolint:all\nfunc Skip(\n\ta int,\n) {\n}\n"},
		{"one of several linters", "// nolint:lll, SigFmt\nfunc Skip(\n\ta int,\n) {\n}\n"},
		{"another linter", "//nolint:lll // not sigfmt\nfunc Format(\n\ta int,\n) {\n}\n"},
		{"another word", "//nolintlint\nfunc Format(\n\ta int,\n) {\n}\n"},
		{"a mention", "// Format has no nolint:sigfmt.\nfunc Format(\n\ta int,\n) {\n}\n"},
	}
	opts := format.DefaultOptions()
	opts.Nolint = true
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "package p\n\n" + tt.src
			for _, eol := range []string{"\n", "\r\n"} {
				got := string(formatSource(t, []byte(strings.ReplaceAll(src, "\n", eol)), opts))
				checkNolint(t, strings.ReplaceAll(got, eol, "\n"))
			}

			// The comments mean nothing unless asked for.
			got := string(formatSource(t, []byte(src), format.DefaultOptions()))
			if strings.Contains(got, "(\n") {
				t.Errorf("without Nolint a signature is left alone:\n%s", got)
			}
		})
	}

	t.Run("above the package clause", func(t *testing.T) {
		src := "//nolint:sigfmt\npackage p\n\nfunc Skip(\n\ta int,\n) {\n}\n"
		checkNolint(t, string(formatSource(t, []byte(src), opts)))
	})
}

// checkNolint checks that got has the signatures named Skip on several
// lines and those named Format on one.
func checkNolint(t *testing.T, got string) {
	t.Helper()
	for line := range strings.Lines(got) {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		wrapped := strings.HasSuffix(line, "(\n")
		if strings.Contains(line, "Format") && wrapped || strings.Contains(line, "Skip") && strings.Contains(line, "int") {
			t.Errorf("wrong layout of %q in:\n%s", strings.TrimSpace(line), got)
		}
	}
}

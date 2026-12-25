package format_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
)

// docExample matches a diff of the documentation, with the flags it is
// shown for in an HTML comment on the line before, if there are any.
var docExample = regexp.MustCompile("(?ms)(?:^<!-- sigfmt ([^\n]*) -->\n)?^```diff\n(.*?)^```$")

// TestDocs checks the examples of the documentation: formatting the lines
// before each change gives the lines after it.
func TestDocs(t *testing.T) {
	for _, tt := range []struct {
		file string
		from string // heading of the first example: a diff before it is not sigfmt's
		min  int    // fewer examples than this means that their form changed
	}{
		{"README.md", "How It Works\n", 5},
		{"docs/examples.md", "# Examples\n", 25},
		{"docs/cookbook.md", "## 1.", 3},
	} {
		t.Run(tt.file, func(t *testing.T) { checkExamples(t, tt.file, tt.from, tt.min) })
	}
}

func checkExamples(t *testing.T, file, from string, atLeast int) {
	content, err := os.ReadFile("../" + file)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	start := strings.Index(text, from)
	if start < 0 {
		t.Fatalf("%s has no heading %q", file, from)
	}
	checked := 0
	for _, m := range docExample.FindAllStringSubmatchIndex(text, -1) {
		if m[0] < start {
			continue
		}
		args := ""
		if m[2] >= 0 {
			args = text[m[2]:m[3]]
		}
		before, after := sides(text[m[4]:m[5]])
		opts := inputOptions(t, []byte("//sigfmt "+args))
		if _, err := format.Source([]byte(before), opts); err != nil {
			// Not declarations: statements.
			before, after = inFunc(before), inFunc(after)
		}
		if got := string(formatSource(t, []byte(before), opts)); got != after {
			line := 1 + strings.Count(text[:m[0]], "\n")
			t.Errorf("%s:%d: the example shows\n%s\nsigfmt gives\n%s", file, line, after, got)
		}
		checked++
	}
	if checked < atLeast {
		t.Errorf("found %d examples in %s, want at least %d", checked, file, atLeast)
	}
}

// sides returns the source files before and after an example's change.
func sides(diff string) (before, after string) {
	var b, a strings.Builder
	for line := range strings.Lines(diff) {
		mark, code := line[0], line[min(2, len(line)):]
		// The documentation indents by four spaces, the source by tabs.
		text := strings.TrimLeft(code, " ")
		code = strings.Repeat("\t", (len(code)-len(text))/4) + text
		if text == "" {
			code = "\n"
		}
		if mark != '+' {
			b.WriteString(code)
		}
		if mark != '-' {
			a.WriteString(code)
		}
	}
	return complete(b.String()), complete(a.String())
}

// complete makes a source file of an example, which may leave out a body.
func complete(code string) string {
	code = strings.ReplaceAll(code, "{ ... }", "{}")
	if strings.HasSuffix(code, "{\n") {
		code += "}\n"
	}
	return "package p\n\n" + code
}

func inFunc(file string) string {
	return strings.Replace(file, "package p\n\n", "package p\n\nfunc _() {\n", 1) + "}\n"
}

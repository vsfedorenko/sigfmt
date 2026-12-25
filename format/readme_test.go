package format_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
)

// readmeExample matches a diff of README.md, with the flags it is shown
// for in an HTML comment on the line before, if there are any.
var readmeExample = regexp.MustCompile("(?ms)(?:^<!-- sigfmt ([^\n]*) -->\n)?^```diff\n(.*?)^```$")

// TestReadme checks the examples of README.md: formatting the lines before
// each change gives the lines after it.
func TestReadme(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)
	// The diffs before this heading are not sigfmt's: they show the
	// problem it solves.
	start := strings.Index(text, "How It Works\n")
	checked := 0
	for _, m := range readmeExample.FindAllStringSubmatchIndex(text, -1) {
		if m[0] < start {
			continue
		}
		args := ""
		if m[2] >= 0 {
			args = text[m[2]:m[3]]
		}
		line := 1 + strings.Count(text[:m[0]], "\n")
		before, after := sides(text[m[4]:m[5]])
		opts := inputOptions(t, []byte("//sigfmt "+args))
		if _, err := format.Source([]byte(before), opts); err != nil {
			// Not declarations: statements.
			before, after = inFunc(before), inFunc(after)
		}
		if got := string(formatSource(t, []byte(before), opts)); got != after {
			t.Errorf("README.md:%d: the example shows\n%s\nsigfmt gives\n%s", line, after, got)
		}
		checked++
	}
	if checked < 30 {
		t.Errorf("found %d examples in README.md: has their form changed?", checked)
	}
}

// sides returns the source files before and after an example's change.
func sides(diff string) (before, after string) {
	var b, a strings.Builder
	for line := range strings.Lines(diff) {
		mark, code := line[0], line[min(2, len(line)):]
		// The README indents by four spaces, the source by tabs.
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

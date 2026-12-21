package sigfmt_test

import (
	"flag"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/vsfedorenko/sigfmt"
)

// TestAnalyzer runs the analyzer the way a driver does: the diagnostics
// must sit where the `// want` comments of testdata/src/a expect them, and
// the fixes must turn each file into its .golden.
func TestAnalyzer(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), sigfmt.NewAnalyzer(), "a")
}

func TestAnalyzerIgnoreTests(t *testing.T) {
	a := sigfmt.NewAnalyzer()
	if err := a.Flags.Set("ignore-tests", "true"); err != nil {
		t.Fatal(err)
	}
	// main_test.go has signatures to fix and no `// want` comment.
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), a, "ignoretests")
}

func TestAnalyzerFlags(t *testing.T) {
	want := map[string]string{
		"line-length":            "120",
		"max-line-len":           "120",
		"tab-width":              "8",
		"pack-struct-fields":     "true",
		"pack-interface-methods": "true",
		"param-groups":           "",
		"ignore-tests":           "false",
	}
	a := sigfmt.NewAnalyzer()
	a.Flags.VisitAll(func(f *flag.Flag) {
		def, ok := want[f.Name]
		if !ok {
			t.Errorf("unexpected flag -%s", f.Name)
		} else if f.DefValue != def {
			t.Errorf("-%s defaults to %q, want %q", f.Name, f.DefValue, def)
		}
		delete(want, f.Name)
	})
	for name := range want {
		t.Errorf("flag -%s is missing", name)
	}

	// Each analyzer has flags of its own.
	if err := a.Flags.Set("line-length", "80"); err != nil {
		t.Fatal(err)
	}
	if got := sigfmt.NewAnalyzer().Flags.Lookup("line-length").Value.String(); got != "120" {
		t.Errorf("a new analyzer has -line-length=%s, want 120", got)
	}
}

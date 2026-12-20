package sigfmt

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/vsfedorenko/sigfmt/format"
	sigconfig "github.com/vsfedorenko/sigfmt/internal/config"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name        string
		conf        any
		want        format.Options
		ignoreTests bool
	}{
		{
			name: "no settings",
			conf: nil,
			want: format.DefaultOptions(),
		},
		{
			name: "empty settings",
			conf: map[string]any{},
			want: format.DefaultOptions(),
		},
		{
			name: "every setting",
			conf: map[string]any{
				"line-length":            100,
				"tab-width":              4.0, // numbers arrive as int or float64
				"pack-struct-fields":     false,
				"pack-interface-methods": false,
				"param-groups":           []any{[]any{"context.Context", "*sql.Tx"}, []any{"io.Reader"}},
				"ignore-tests":           true,
			},
			want: format.Options{
				MaxLineLen:  100,
				TabWidth:    4,
				ParamGroups: [][]string{{"context.Context", "*sql.Tx"}, {"io.Reader"}},
			},
			ignoreTests: true,
		},
		{
			name: "the old name of line-length",
			conf: map[string]any{"max-line-len": 90},
			want: format.Options{
				MaxLineLen:           90,
				TabWidth:             format.DefaultTabWidth,
				PackStructFields:     true,
				PackInterfaceMethods: true,
			},
		},
		{
			name: "one setting keeps the other defaults",
			conf: map[string]any{"pack-struct-fields": false},
			want: format.Options{
				MaxLineLen:           format.DefaultMaxLineLen,
				TabWidth:             format.DefaultTabWidth,
				PackInterfaceMethods: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := New(tt.conf)
			if err != nil {
				t.Fatal(err)
			}
			s := p.(*plugin).settings
			if got := s.Options(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if got := s.SkipsTests(); got != tt.ignoreTests {
				t.Errorf("ignore-tests = %v, want %v", got, tt.ignoreTests)
			}
		})
	}
}

func TestNewErrors(t *testing.T) {
	for name, conf := range map[string]any{
		"unknown setting": map[string]any{"max-line-length": 100},
		"wrong type":      map[string]any{"max-line-len": "wide"},
		"not a map":       "max-line-len=100",
		"no columns":      map[string]any{"line-length": 0},
		"both names":      map[string]any{"line-length": 100, "max-line-len": 80},
		"editorconfig":    map[string]any{"editorconfig": true},
	} {
		if _, err := New(conf); err == nil {
			t.Errorf("%s: New(%v) returned no error", name, conf)
		}
	}
}

func TestPlugin(t *testing.T) {
	p, err := New(map[string]any{"ignore-tests": true})
	if err != nil {
		t.Fatal(err)
	}
	if got := p.GetLoadMode(); got != register.LoadModeSyntax {
		t.Errorf("load mode %q, want %q: sigfmt needs no type information", got, register.LoadModeSyntax)
	}
	analyzers, err := p.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(analyzers) != 1 || analyzers[0].Name != "sigfmt" {
		t.Fatalf("got analyzers %v, want one named sigfmt", analyzers)
	}
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), analyzers[0], "a", "ignoretests")
}

// The plugin must be registered under the name golangci-lint looks up.
func TestRegistered(t *testing.T) {
	if _, err := register.GetPlugin("sigfmt"); err != nil {
		t.Error(err)
	}
}

// A file whose text cannot be read, such as cgo output that is gone by
// the time the analyzer runs, is skipped.
func TestRunUnreadableFile(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "gone.go", "package p\n\nfunc F(\n\ta int,\n) {\n}\n", parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pass := &analysis.Pass{
		Fset:     fset,
		Files:    []*ast.File{file},
		ReadFile: func(string) ([]byte, error) { return nil, errors.New("gone") },
		Report:   func(d analysis.Diagnostic) { t.Errorf("unexpected diagnostic: %s", d.Message) },
	}
	var c config
	if _, err := c.run(pass); err != nil {
		t.Error(err)
	}
}

// Settings the analyzer cannot use stop its run.
func TestRunInvalidSettings(t *testing.T) {
	c := config{settings: sigconfig.Settings{TabWidth: new(-1)}}
	if _, err := c.run(&analysis.Pass{}); err == nil {
		t.Error("no error for tab-width -1")
	}
}

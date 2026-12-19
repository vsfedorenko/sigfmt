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
)

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		conf any
		want config
	}{
		{
			name: "no settings",
			conf: nil,
			want: config{opts: format.DefaultOptions()},
		},
		{
			name: "empty settings",
			conf: map[string]any{},
			want: config{opts: format.DefaultOptions()},
		},
		{
			name: "every setting",
			conf: map[string]any{
				"max-line-len":           100,
				"tab-width":              4.0, // numbers arrive as int or float64
				"pack-struct-fields":     false,
				"pack-interface-methods": false,
				"param-groups":           []any{[]any{"context.Context", "*sql.Tx"}, []any{"io.Reader"}},
				"ignore-tests":           true,
			},
			want: config{
				opts: format.Options{
					MaxLineLen:  100,
					TabWidth:    4,
					ParamGroups: [][]string{{"context.Context", "*sql.Tx"}, {"io.Reader"}},
				},
				ignoreTests: true,
			},
		},
		{
			name: "one setting keeps the other defaults",
			conf: map[string]any{"pack-struct-fields": false},
			want: config{opts: format.Options{
				MaxLineLen:           format.DefaultMaxLineLen,
				TabWidth:             format.DefaultTabWidth,
				PackInterfaceMethods: true,
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := New(tt.conf)
			if err != nil {
				t.Fatal(err)
			}
			if got := p.(*plugin).config; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNewErrors(t *testing.T) {
	for name, conf := range map[string]any{
		"unknown setting": map[string]any{"max-line-length": 100},
		"wrong type":      map[string]any{"max-line-len": "wide"},
		"not a map":       "max-line-len=100",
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
	c := config{opts: format.DefaultOptions()}
	if _, err := c.run(pass); err != nil {
		t.Error(err)
	}
}

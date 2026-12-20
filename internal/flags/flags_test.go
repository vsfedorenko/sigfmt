package flags

import (
	"flag"
	"io"
	"reflect"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
	"github.com/vsfedorenko/sigfmt/internal/config"
)

func TestParseParamGroups(t *testing.T) {
	tests := []struct {
		in   string
		want [][]string
	}{
		{"", nil},
		{"   ", nil},
		{";,;", nil},
		{"context.Context", [][]string{{"context.Context"}}},
		{"context.Context,error", [][]string{{"context.Context", "error"}}},
		{"context.Context,error;io.Reader,io.Writer", [][]string{{"context.Context", "error"}, {"io.Reader", "io.Writer"}}},
		{" context.Context , error ; io.Reader ", [][]string{{"context.Context", "error"}, {"io.Reader"}}},
		{"a,b,;", [][]string{{"a", "b"}}},
	}
	for _, tt := range tests {
		if got := ParseParamGroups(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("ParseParamGroups(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestRegister(t *testing.T) {
	var s config.Settings
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	Register(fs, &s)
	RegisterEditorConfig(fs, &s)

	// Before parsing, every flag shows its default and sets nothing.
	defaults := map[string]string{
		"line-length": "120", "max-line-len": "120", "tab-width": "8",
		"pack-struct-fields": "true", "pack-interface-methods": "true",
		"param-groups": "", "ignore-tests": "false", "editorconfig": "true",
	}
	fs.VisitAll(func(f *flag.Flag) {
		if f.DefValue != defaults[f.Name] {
			t.Errorf("-%s defaults to %q, want %q", f.Name, f.DefValue, defaults[f.Name])
		}
	})
	if !reflect.DeepEqual(s, config.Settings{}) {
		t.Errorf("settings set before parsing: %+v", s)
	}

	args := []string{
		"-line-length=80", "-max-line-len=80", "-tab-width=4", "-pack-struct-fields=false",
		"-pack-interface-methods=false", "-param-groups=context.Context,*sql.Tx;io.Reader",
		"-ignore-tests", "-editorconfig=false",
	}
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	want := format.Options{
		MaxLineLen:  80,
		TabWidth:    4,
		ParamGroups: [][]string{{"context.Context", "*sql.Tx"}, {"io.Reader"}},
	}
	if got := s.Options(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if !s.SkipsTests() || *s.EditorConfig {
		t.Errorf("ignore-tests %v, editorconfig %v", *s.IgnoreTests, *s.EditorConfig)
	}
	fs.VisitAll(func(f *flag.Flag) {
		if f.Name != "param-groups" && f.Value.String() == f.DefValue {
			t.Errorf("-%s still shows its default %q", f.Name, f.DefValue)
		}
	})
	if got := fs.Lookup("param-groups").Value.String(); got != "context.Context,*sql.Tx;io.Reader" {
		t.Errorf("-param-groups shows %q", got)
	}
}

func TestRegisterErrors(t *testing.T) {
	for _, arg := range []string{"-line-length=wide", "-pack-struct-fields=maybe"} {
		var s config.Settings
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		Register(fs, &s)
		if err := fs.Parse([]string{arg}); err == nil {
			t.Errorf("%s: no error", arg)
		}
	}
}

// An empty -param-groups is set: it clears the groups of a config file.
func TestEmptyParamGroups(t *testing.T) {
	var s config.Settings
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	Register(fs, &s)
	if err := fs.Parse([]string{"-param-groups="}); err != nil {
		t.Fatal(err)
	}
	if s.ParamGroups == nil || len(*s.ParamGroups) != 0 {
		t.Errorf("param-groups = %v, want set and empty", s.ParamGroups)
	}
}

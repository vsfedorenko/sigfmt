package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
)

func TestMerge(t *testing.T) {
	base := Settings{MaxLineLen: new(80), TabWidth: new(4), ParamGroups: &[][]string{{"a"}}}
	over := Settings{LineLength: new(100), ParamGroups: &[][]string{}, IgnoreTests: new(true)}
	got := base.Merge(over)
	want := Settings{LineLength: new(100), TabWidth: new(4), ParamGroups: &[][]string{}, IgnoreTests: new(true)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := over.Merge(Settings{}); !reflect.DeepEqual(got, over) {
		t.Errorf("merging nothing changed the settings: %+v", got)
	}
}

func TestValidate(t *testing.T) {
	for _, tt := range []struct {
		name string
		s    Settings
		err  string // "" for none
	}{
		{"nothing set", Settings{}, ""},
		{"both names, same value", Settings{LineLength: new(80), MaxLineLen: new(80)}, ""},
		{"both names, two values", Settings{LineLength: new(80), MaxLineLen: new(100)}, "different values"},
		{"zero line length", Settings{LineLength: new(0)}, "line-length must be"},
		{"negative tab width", Settings{TabWidth: new(-4)}, "tab-width must be"},
		{"empty group", Settings{ParamGroups: &[][]string{{"a"}, {}}}, "param-groups[1] is empty"},
		{"blank type", Settings{ParamGroups: &[][]string{{"a", " "}}}, "param-groups[0][1] is empty"},
	} {
		err := tt.s.Validate()
		switch {
		case tt.err == "" && err != nil:
			t.Errorf("%s: %v", tt.name, err)
		case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
			t.Errorf("%s: error %v, want one with %q", tt.name, err, tt.err)
		}
	}
}

func TestOptions(t *testing.T) {
	if got := (Settings{}).Options(); !reflect.DeepEqual(got, format.DefaultOptions()) {
		t.Errorf("no settings give %+v, want the defaults", got)
	}
	s := Settings{
		MaxLineLen: new(90), TabWidth: new(4), PackStructFields: new(false),
		PackInterfaceMethods: new(false), ParamGroups: &[][]string{{"a", "b"}},
	}
	want := format.Options{MaxLineLen: 90, TabWidth: 4, ParamGroups: [][]string{{"a", "b"}}}
	if got := s.Options(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if notes := s.Deprecated(); len(notes) != 1 || !strings.Contains(notes[0], "line-length") {
		t.Errorf("deprecation notes %q", notes)
	}
	if notes := (Settings{LineLength: new(90)}).Deprecated(); notes != nil {
		t.Errorf("deprecation notes %q for current names", notes)
	}
}

func TestEffective(t *testing.T) {
	got := Settings{MaxLineLen: new(100), IgnoreTests: new(true)}.Effective()
	want := Settings{
		LineLength: new(100), TabWidth: new(8), PackStructFields: new(true), PackInterfaceMethods: new(true),
		ParamGroups: &[][]string{}, IgnoreTests: new(true), EditorConfig: new(true),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if (Settings{EditorConfig: new(false)}).ReadsEditorConfig() || (Settings{}).SkipsTests() {
		t.Error("editorconfig: false still reads .editorconfig, or tests are skipped by default")
	}
}

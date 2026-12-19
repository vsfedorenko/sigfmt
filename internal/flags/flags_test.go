package flags

import (
	"flag"
	"reflect"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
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
	opts := format.DefaultOptions()
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	Register(fs, &opts)

	args := []string{
		"-max-line-len=80", "-tab-width=4", "-pack-struct-fields=false",
		"-pack-interface-methods=false", "-param-groups=context.Context,*sql.Tx;io.Reader",
	}
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	want := format.Options{
		MaxLineLen:  80,
		TabWidth:    4,
		ParamGroups: [][]string{{"context.Context", "*sql.Tx"}, {"io.Reader"}},
	}
	if !reflect.DeepEqual(opts, want) {
		t.Errorf("got %+v, want %+v", opts, want)
	}
}

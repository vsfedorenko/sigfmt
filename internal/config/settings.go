// Package config holds sigfmt's settings: what they are called, how they
// are checked and how two sources of them combine.
//
// The same keys are used everywhere: in a .sigfmt.yml file, in the
// settings of the golangci-lint plugin and, with a leading dash, as flags.
// Package configfile reads them from files for the command. The
// golangci-lint plugin takes only its own settings, so that golangci-lint's
// configuration and cache stay the single source of truth there.
package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/vsfedorenko/sigfmt/format"
)

// Settings are sigfmt's settings. A nil field is not set, so that one
// source of settings can be laid over another (see Merge).
//
// The JSON names are those of the golangci-lint plugin settings, the YAML
// names those of .sigfmt.yml; they are the same. This package depends on
// the standard library only, so the plugin carries nothing more: reading
// files is package configfile's.
type Settings struct {
	// LineLength is the longest line a signature may sit on, in columns.
	// The name is golangci-lint's (its lll linter's line-length).
	LineLength *int `json:"line-length,omitempty" yaml:"line-length,omitempty"`

	// MaxLineLen is the name LineLength had up to sigfmt 1.6. It is still
	// read, with a note that it is deprecated.
	MaxLineLen *int `json:"max-line-len,omitempty" yaml:"max-line-len,omitempty"`

	// TabWidth is the number of columns a tab counts for.
	TabWidth *int `json:"tab-width,omitempty" yaml:"tab-width,omitempty"`

	// PackStructFields and PackInterfaceMethods pack every func-typed
	// struct field and interface method that does not fit one line.
	PackStructFields     *bool `json:"pack-struct-fields,omitempty" yaml:"pack-struct-fields,omitempty"`
	PackInterfaceMethods *bool `json:"pack-interface-methods,omitempty" yaml:"pack-interface-methods,omitempty"`

	// ParamGroups lists runs of parameter types kept together on one line.
	// An empty list is set: it clears the groups of a source below.
	ParamGroups *[][]string `json:"param-groups,omitempty" yaml:"param-groups,omitempty"`

	// IgnoreTests skips files whose names end in _test.go.
	IgnoreTests *bool `json:"ignore-tests,omitempty" yaml:"ignore-tests,omitempty"`

	// EditorConfig reads max_line_length and tab_width from .editorconfig
	// files. It is on unless set to false. The golangci-lint plugin does
	// not read .editorconfig.
	EditorConfig *bool `json:"editorconfig,omitempty" yaml:"editorconfig,omitempty"`
}

// Merge returns s with the settings of over laid on top: a setting set in
// over wins.
func (s Settings) Merge(over Settings) Settings {
	pick(&s.TabWidth, over.TabWidth)
	pick(&s.PackStructFields, over.PackStructFields)
	pick(&s.PackInterfaceMethods, over.PackInterfaceMethods)
	pick(&s.ParamGroups, over.ParamGroups)
	pick(&s.IgnoreTests, over.IgnoreTests)
	pick(&s.EditorConfig, over.EditorConfig)
	if over.LineLength != nil || over.MaxLineLen != nil {
		// One source names the line length: the old name of a source
		// below does not override it.
		s.LineLength, s.MaxLineLen = over.LineLength, over.MaxLineLen
	}
	return s
}

func pick[T any](dst **T, value *T) {
	if value != nil {
		*dst = value
	}
}

// Validate reports the first setting with a value that cannot be used.
func (s Settings) Validate() error {
	if s.LineLength != nil && s.MaxLineLen != nil && *s.LineLength != *s.MaxLineLen {
		return errors.New("line-length and max-line-len are set to different values; max-line-len is the old name of line-length")
	}
	for _, v := range []struct {
		name  string
		value *int
	}{{"line-length", s.LineLength}, {"max-line-len", s.MaxLineLen}, {"tab-width", s.TabWidth}} {
		if v.value != nil && *v.value <= 0 {
			return fmt.Errorf("%s must be a positive number of columns, not %d", v.name, *v.value)
		}
	}
	if s.ParamGroups != nil {
		for i, group := range *s.ParamGroups {
			if len(group) == 0 {
				return fmt.Errorf("param-groups[%d] is empty", i)
			}
			for j, typ := range group {
				if strings.TrimSpace(typ) == "" {
					return fmt.Errorf("param-groups[%d][%d] is empty", i, j)
				}
			}
		}
	}
	return nil
}

// Deprecated returns a note for each deprecated name s uses.
func (s Settings) Deprecated() []string {
	if s.MaxLineLen != nil {
		return []string{"max-line-len is deprecated: use line-length"}
	}
	return nil
}

// Options returns the formatting options s sets, the defaults for the
// others.
func (s Settings) Options() format.Options {
	opts := format.DefaultOptions()
	set(&opts.MaxLineLen, s.MaxLineLen)
	set(&opts.MaxLineLen, s.LineLength)
	set(&opts.TabWidth, s.TabWidth)
	set(&opts.PackStructFields, s.PackStructFields)
	set(&opts.PackInterfaceMethods, s.PackInterfaceMethods)
	if s.ParamGroups != nil && len(*s.ParamGroups) > 0 {
		opts.ParamGroups = *s.ParamGroups
	}
	return opts
}

// SkipsTests reports whether IgnoreTests is set to true.
func (s Settings) SkipsTests() bool {
	return s.IgnoreTests != nil && *s.IgnoreTests
}

// ReadsEditorConfig reports whether EditorConfig is not set to false.
func (s Settings) ReadsEditorConfig() bool {
	return s.EditorConfig == nil || *s.EditorConfig
}

func set[T any](dst *T, value *T) {
	if value != nil {
		*dst = *value
	}
}

// Effective returns s with every setting set: the value that applies,
// under its current name.
func (s Settings) Effective() Settings {
	opts := s.Options()
	groups := opts.ParamGroups
	if groups == nil {
		groups = [][]string{}
	}
	return Settings{
		LineLength:           &opts.MaxLineLen,
		TabWidth:             &opts.TabWidth,
		PackStructFields:     &opts.PackStructFields,
		PackInterfaceMethods: &opts.PackInterfaceMethods,
		ParamGroups:          &groups,
		IgnoreTests:          new(s.SkipsTests()),
		EditorConfig:         new(s.ReadsEditorConfig()),
	}
}

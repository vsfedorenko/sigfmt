package sigfmt

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/vsfedorenko/sigfmt/format"
)

func init() {
	register.Plugin(name, New)
}

// settings are the linter's settings in .golangci.yml. A setting left out
// keeps its default.
type settings struct {
	MaxLineLen           *int       `json:"max-line-len"`
	TabWidth             *int       `json:"tab-width"`
	PackStructFields     *bool      `json:"pack-struct-fields"`
	PackInterfaceMethods *bool      `json:"pack-interface-methods"`
	ParamGroups          [][]string `json:"param-groups"`
	IgnoreTests          bool       `json:"ignore-tests"`
}

// plugin is sigfmt as a golangci-lint module plugin.
type plugin struct {
	config
}

// New returns the golangci-lint plugin for the given settings, the
// `settings` map of the linter in .golangci.yml. It returns an error for a
// setting it does not know or whose value has the wrong type.
func New(conf any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[settings](conf)
	if err != nil {
		return nil, err
	}
	opts := format.DefaultOptions()
	set(&opts.MaxLineLen, s.MaxLineLen)
	set(&opts.TabWidth, s.TabWidth)
	set(&opts.PackStructFields, s.PackStructFields)
	set(&opts.PackInterfaceMethods, s.PackInterfaceMethods)
	opts.ParamGroups = s.ParamGroups
	return &plugin{config{opts: opts, ignoreTests: s.IgnoreTests}}, nil
}

// set stores *value in dst when the setting was given.
func set[T any](dst *T, value *T) {
	if value != nil {
		*dst = *value
	}
}

// BuildAnalyzers implements register.LinterPlugin.
func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{{Name: name, Doc: doc, Run: p.run}}, nil
}

// GetLoadMode implements register.LinterPlugin. Signatures are formatted
// from syntax alone: no type information is loaded.
func (p *plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}

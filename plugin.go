package sigfmt

import (
	"errors"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	sigconfig "github.com/vsfedorenko/sigfmt/internal/config"
)

func init() {
	register.Plugin(name, New)
}

// plugin is sigfmt as a golangci-lint module plugin.
type plugin struct {
	config
}

// New returns the golangci-lint plugin for the given settings, the
// `settings` map of the linter in .golangci.yml. Their keys are those of
// .sigfmt.yml and of the command's flags (see internal/config). It returns
// an error for a setting it does not know, whose value has the wrong type
// or cannot be used.
//
// The plugin takes only these settings: it reads no .sigfmt.yml or
// .editorconfig, so golangci-lint's configuration and cache stay the
// single source of truth.
func New(conf any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[sigconfig.Settings](conf)
	if err != nil {
		return nil, err
	}
	if s.EditorConfig != nil {
		return nil, errors.New("editorconfig is a setting of the sigfmt command: the golangci-lint plugin does not read .editorconfig, set line-length and tab-width instead")
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &plugin{config{settings: s}}, nil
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

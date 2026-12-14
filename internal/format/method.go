package format

import (
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/render"
	"github.com/vsfedorenko/sigfmt/internal/signature"
	"github.com/vsfedorenko/sigfmt/internal/source"
)

// InterfaceMethod formats interface method signatures. With
// pack-interface-methods on (the default) a signature that does not fit
// one line is packed, several params per line.
type InterfaceMethod struct{ base }

// NewInterfaceMethod returns the formatter for interface methods.
func NewInterfaceMethod(cfg config.Settings, r *render.Renderer) *InterfaceMethod {
	return &InterfaceMethod{newBase(cfg, r)}
}

// Check implements Formatter.
func (m *InterfaceMethod) Check(loader *source.Loader, sig *signature.Signature) string {
	return m.check(loader, sig, func(file *source.File, sig *signature.Signature) string {
		return m.format(file, sig, m.config.PackInterfaceMethods)
	})
}

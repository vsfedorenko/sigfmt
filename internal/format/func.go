package format

import (
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/render"
	"github.com/vsfedorenko/sigfmt/internal/signature"
	"github.com/vsfedorenko/sigfmt/internal/source"
)

// Func formats function declarations, methods and function literals.
// Packing is conservative: only a mixed layout or configured param groups
// trigger it.
type Func struct{ base }

// NewFunc returns the formatter for functions and function literals.
func NewFunc(cfg config.Settings, r *render.Renderer) *Func {
	return &Func{newBase(cfg, r)}
}

// Check implements Formatter.
func (f *Func) Check(loader *source.Loader, sig *signature.Signature) string {
	return f.check(loader, sig, func(file *source.File, sig *signature.Signature) string {
		return f.format(file, sig, false)
	})
}

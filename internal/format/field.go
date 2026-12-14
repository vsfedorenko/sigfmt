package format

import (
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/render"
	"github.com/vsfedorenko/sigfmt/internal/signature"
	"github.com/vsfedorenko/sigfmt/internal/source"
)

// StructField formats func-typed struct fields. With pack-struct-fields on
// (the default) a signature that does not fit one line is packed. The
// struct tag is never rewritten, but it counts against the line limit.
type StructField struct{ base }

// NewStructField returns the formatter for func-typed struct fields.
func NewStructField(cfg config.Settings, r *render.Renderer) *StructField {
	return &StructField{newBase(cfg, r)}
}

// Check implements Formatter.
func (s *StructField) Check(loader *source.Loader, sig *signature.Signature) string {
	return s.check(loader, sig, func(file *source.File, sig *signature.Signature) string {
		return s.format(file, sig, s.config.PackStructFields)
	})
}

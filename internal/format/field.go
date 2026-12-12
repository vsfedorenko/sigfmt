package format

import (
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
	"github.com/vsfedorenko/sigfmt/internal/pkg/text"
	"github.com/vsfedorenko/sigfmt/internal/render"
)

// StructField formats func-typed struct fields. With pack-struct-fields on
// (the default) a signature that does not fit one line is packed. The
// struct tag (SuffixText) is never rewritten, but it counts against the
// line limit.
type StructField struct{ base }

// NewStructField returns the formatter for func-typed struct fields.
func NewStructField(cfg config.Settings, r *render.Renderer) *StructField {
	return &StructField{newBase(cfg, r)}
}

func (s *StructField) Check(loader *source.Loader, sig *domain.Signature) string {
	return s.check(loader, sig, func(file *source.File, sig *domain.Signature) string {
		// A tagged field already declared on one line that fits the limit
		// on its own is maximally compact: the overflow (if any) is the
		// tag's doing. Rewriting would split a compact one-liner without
		// fixing the line — churn.
		if sig.SuffixText != "" && s.isCompactOneLiner(file, sig) {
			return ""
		}
		return s.format(file, sig, s.config.PackStructFields)
	})
}

// isCompactOneLiner reports whether the signature is declared on a single
// line that fits the limit WITHOUT its suffix (struct tag).
func (s *StructField) isCompactOneLiner(file *source.File, sig *domain.Signature) bool {
	if !s.isOneLine(file, sig) {
		return false
	}
	indentLen := text.VisualLength(file.Indent(sig.Start), s.config.TabWidth)
	oneLineLen := text.VisualLength(sig.OneLineText, s.config.TabWidth)
	return indentLen+oneLineLen <= s.config.MaxLineLen
}

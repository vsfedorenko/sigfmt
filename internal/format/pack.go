package format

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/pkg/field"
	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
	"github.com/vsfedorenko/sigfmt/internal/pkg/text"
	"github.com/vsfedorenko/sigfmt/internal/render"
)

// packer renders a signature across several lines, fitting as many params
// on each line as the limit allows and keeping configured param groups
// together.
type packer struct {
	config   config.Settings
	renderer *render.Renderer
}

// pack renders the head, type params, the packed params and the results.
func (p packer) pack(file *source.File, sig *domain.Signature) string {
	fset := file.Fset()

	var sb strings.Builder
	sb.WriteString(sig.Head)
	if sig.FuncType.TypeParams != nil {
		sb.WriteString(p.renderer.FieldList(fset, sig.FuncType.TypeParams, "[", "]"))
	}

	baseIndent := file.Indent(sig.Start)
	indentUnit := "\t"
	if strings.Contains(baseIndent, " ") && !strings.Contains(baseIndent, "\t") {
		indentUnit = "    "
	}

	// Rendered once: used by the packing budgets and appended at the end.
	var results string
	if sig.FuncType.Results != nil {
		results = p.renderer.Results(fset, sig.FuncType.Results)
	}

	sb.WriteString(p.params(fset, sig, baseIndent, baseIndent+indentUnit, results))
	sb.WriteString(results)
	return sb.String()
}

// params packs the parameter list, brackets included.
func (p packer) params(fset *token.FileSet, sig *domain.Signature, baseIndent, indent, results string) string {
	fl := sig.FuncType.Params
	if len(fl.List) == 0 {
		return "()"
	}

	// The first line starts where the `(` sits in the one-line form.
	startLen := text.VisualLength(baseIndent, p.config.TabWidth) +
		p.width(sig.OneLineText) -
		p.width(p.renderer.FieldList(fset, fl, "(", ")")) -
		p.width(results) +
		1

	w := p.newLineWriter(indent, baseIndent, startLen, p.trailerLen(sig, results))

	for i := 0; i < len(fl.List); {
		n, isGroup := p.groupAt(fset, fl.List, i)
		for _, f := range fl.List[i : i+n] {
			w.add(p.renderField(fset, f))
		}
		i += n
		if isGroup && i < len(fl.List) && !w.fits(p.remainingLen(fset, fl.List[i:])) {
			w.breakLine()
		}
	}

	return w.close(")")
}

// trailerLen returns the visual length of everything that lands on the
// last line after the rewritten range: the field suffix (struct tag) and,
// when a suffix exists, the results that precede it. For tagless
// signatures it returns 0, keeping the historical packing budget.
func (p packer) trailerLen(sig *domain.Signature, results string) int {
	if sig.SuffixText == "" {
		return 0
	}
	return p.width(sig.SuffixText) + p.width(results)
}

// groupAt returns how many fields starting at i to emit together, and
// whether they match a configured param group.
func (p packer) groupAt(fset *token.FileSet, list []*ast.Field, i int) (int, bool) {
	for _, group := range p.config.ParamGroups {
		if p.matchesGroup(fset, list, i, group) {
			return len(group), true
		}
	}
	return 1, false
}

func (p packer) matchesGroup(fset *token.FileSet, list []*ast.Field, start int, group []string) bool {
	if start+len(group) > len(list) {
		return false
	}
	for i, typeName := range group {
		if p.renderer.Node(fset, list[start+i].Type) != typeName {
			return false
		}
	}
	return true
}

// renderField renders a single field: names and type.
func (p packer) renderField(fset *token.FileSet, f *ast.Field) string {
	typ := p.renderer.Node(fset, f.Type)
	if names := field.RenderNames(f.Names); names != "" {
		return names + " " + typ
	}
	return typ
}

// remainingLen is the visual length of fields joined with ", ".
func (p packer) remainingLen(fset *token.FileSet, fields []*ast.Field) int {
	n := 0
	for i, f := range fields {
		if i > 0 {
			n += 2
		}
		n += p.width(p.renderField(fset, f))
	}
	return n
}

func (p packer) width(s string) int { return text.VisualLength(s, p.config.TabWidth) }

// lineWriter accumulates packed params, wrapping at the line limit.
type lineWriter struct {
	p       packer
	lines   []string
	line    strings.Builder
	lineLen int
	indent  string
	// parentIndent is one level shallower than indent: where the closing
	// bracket lands when the params must be split (`func(\n\t\tparam,\n\t)`).
	parentIndent string
	// trailerLen is reserved for what follows the closing bracket on the
	// last line (results, struct tag). Every line the writer may close
	// must leave room for it.
	trailerLen int
}

func (p packer) newLineWriter(indent, parentIndent string, startLen, trailerLen int) *lineWriter {
	w := &lineWriter{
		p:            p,
		indent:       indent,
		parentIndent: parentIndent,
		lineLen:      startLen,
		trailerLen:   trailerLen,
	}
	w.line.WriteString("(")
	return w
}

func (w *lineWriter) add(s string) {
	sLen := w.p.width(s)
	current := w.line.String()
	needsComma := current != "(" && current != w.indent

	want := w.lineLen + sLen
	if needsComma {
		want += 2
	}
	// For tagged fields any closed line may be the last one: reserve room
	// for the trailer and the closing bracket.
	if w.trailerLen > 0 {
		want += w.trailerLen + 1
	}

	if want > w.p.config.MaxLineLen && current != w.indent {
		if current != "(" {
			w.line.WriteString(",")
		}
		w.newLine(w.indent)
		needsComma = false
	}

	if needsComma {
		w.line.WriteString(", ")
		w.lineLen += 2
	}
	w.line.WriteString(s)
	w.lineLen += sLen
}

// breakLine ends the current line after a comma.
func (w *lineWriter) breakLine() {
	w.line.WriteString(",")
	w.newLine(w.indent)
}

func (w *lineWriter) newLine(indent string) {
	w.lines = append(w.lines, w.line.String())
	w.line.Reset()
	w.line.WriteString(indent)
	w.lineLen = w.p.width(indent)
}

// fits reports whether n more characters (after ", ") fit on this line,
// trailer included for tagged fields.
func (w *lineWriter) fits(n int) bool {
	want := w.lineLen + 2 + n
	if w.trailerLen > 0 {
		want += w.trailerLen + 1
	}
	return want <= w.p.config.MaxLineLen
}

func (w *lineWriter) close(closeBracket string) string {
	if w.trailerLen > 0 && len(w.lines) > 0 &&
		w.lineLen+w.p.width(closeBracket)+w.trailerLen > w.p.config.MaxLineLen {
		// Closing here would overflow once the trailer is appended: put
		// the closing bracket on the parent-indent line instead.
		w.line.WriteString(",")
		w.newLine(w.parentIndent)
	}
	w.line.WriteString(closeBracket)
	w.lines = append(w.lines, w.line.String())
	return strings.Join(w.lines, "\n")
}

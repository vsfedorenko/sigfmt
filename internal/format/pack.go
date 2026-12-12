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

	// The first line starts where the `(` sits in the one-line form, after
	// whatever precedes the signature on its line.
	startLen := p.width(sig.PrefixText) +
		p.width(sig.OneLineText) -
		p.width(p.renderer.FieldList(fset, fl, "(", ")")) -
		p.width(results) +
		1

	closeTrailerLen := p.width(sig.SuffixText) + p.width(results)
	w := p.newLineWriter(indent, baseIndent, startLen, p.trailerLen(sig, results), closeTrailerLen)

	for i := 0; i < len(fl.List); {
		n, isGroup := p.groupAt(fset, fl.List, i)
		for j, f := range fl.List[i : i+n] {
			w.add(p.renderField(fset, f), i+j == len(fl.List)-1)
		}
		i += n
		if isGroup && i < len(fl.List) && !w.fits(p.remainingLen(fset, fl.List[i:])) {
			w.breakLine()
		}
	}

	return w.close(")")
}

// trailerLen returns the room every line must reserve for the trailer.
// With a struct tag any closed line may become the last one (see
// lineWriter.close), so each line reserves the tag and the results.
// Untagged signatures reserve nothing here: only the last field makes room
// for `)`, the results and the rest of the line (lineWriter.add).
func (p packer) trailerLen(sig *domain.Signature, results string) int {
	if !sig.Tagged {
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
	// closeTrailerLen is what follows the closing bracket on the last
	// line (results, struct tag), whether or not trailerLen reserves it
	// on every line. close checks it before closing on a wrapped line.
	closeTrailerLen int
}

func (p packer) newLineWriter(indent, parentIndent string, startLen, trailerLen, closeTrailerLen int) *lineWriter {
	w := &lineWriter{
		p:               p,
		indent:          indent,
		parentIndent:    parentIndent,
		lineLen:         startLen,
		trailerLen:      trailerLen,
		closeTrailerLen: closeTrailerLen,
	}
	w.line.WriteString("(")
	return w
}

// add appends a field. last marks the final field: the closing bracket
// and the trailer follow it, so it moves to a new line when they would not
// fit after it.
func (w *lineWriter) add(s string, last bool) {
	sLen := w.p.width(s)
	current := w.line.String()
	needsComma := current != "(" && current != w.indent

	want := w.lineLen + sLen
	if needsComma {
		want += 2
	}
	switch {
	case w.trailerLen > 0:
		// For tagged fields any closed line may be the last one: reserve
		// room for the trailer and the closing bracket.
		want += w.trailerLen + 1
	case last:
		// The closing bracket and the results follow the last field.
		want += w.closeTrailerLen + 1
	default:
		// A comma follows: either the line ends with it or more fields do.
		want++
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

// fits reports whether the remaining fields, n characters after ", ",
// fit on this line together with the closing bracket and the trailer.
func (w *lineWriter) fits(n int) bool {
	return w.lineLen+2+n+1+w.closeTrailerLen <= w.p.config.MaxLineLen
}

func (w *lineWriter) close(closeBracket string) string {
	if len(w.lines) > 0 &&
		w.lineLen+w.p.width(closeBracket)+w.closeTrailerLen > w.p.config.MaxLineLen {
		// Closing here would overflow once the trailer is appended: put
		// the closing bracket on the parent-indent line instead.
		w.line.WriteString(",")
		w.newLine(w.parentIndent)
	}
	w.line.WriteString(closeBracket)
	w.lines = append(w.lines, w.line.String())
	return strings.Join(w.lines, "\n")
}

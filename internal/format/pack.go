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

	baseIndent := file.Indent(sig.Start)
	indentUnit := "\t"
	if strings.Contains(baseIndent, " ") && !strings.Contains(baseIndent, "\t") {
		indentUnit = "    "
	}

	var sb strings.Builder
	sb.WriteString(sig.Head)
	// paramsStart is where the `(` sits when the type params are wrapped:
	// right after the `]` that closes them on the parent-indent line.
	paramsStart := -1
	if p.typeParamsOverflow(fset, sig) {
		sb.WriteString(p.wrapList(fset, sig.FuncType.TypeParams, "[", "]", baseIndent, baseIndent+indentUnit))
		paramsStart = p.width(baseIndent) + 1
	} else if sig.FuncType.TypeParams != nil {
		sb.WriteString(p.renderer.FieldList(fset, sig.FuncType.TypeParams, "[", "]"))
	}

	// Rendered once: used by the packing budgets and appended at the end.
	var results string
	if sig.FuncType.Results != nil {
		results = p.renderer.Results(fset, sig.FuncType.Results)
	}

	// What follows the params' `)` on its line: the results and the rest
	// of the line, or only ` (` when the results are wrapped themselves.
	trailer := p.width(results) + p.width(lineRest(sig))
	wrapResults := p.resultsOverflow(fset, sig, baseIndent)
	if wrapResults {
		trailer = 2
	}

	sb.WriteString(p.params(fset, sig, baseIndent, baseIndent+indentUnit, p.width(results), trailer, paramsStart))
	if wrapResults {
		sb.WriteString(" " + p.wrapList(fset, sig.FuncType.Results, "(", ")", baseIndent, baseIndent+indentUnit))
	} else {
		sb.WriteString(results)
	}
	return sb.String()
}

// resultsOverflow reports whether the results in parentheses cannot fit
// even on a line of their own after the params' `)` at the signature's
// indent, together with the rest of the line. Then only wrapping the
// result list itself can keep the line within the limit. With no params
// and no type params nothing can move to another line before the results:
// they follow `()` on the signature's first line. That is only measured
// for a signature that starts its line (a declaration or an interface
// method): a func literal inside an expression keeps the measure above, so
// a short literal deep in a call is not split for the code around it.
func (p packer) resultsOverflow(fset *token.FileSet, sig *domain.Signature, baseIndent string) bool {
	res := sig.FuncType.Results
	if res == nil || len(res.List) == 0 || (len(res.List) == 1 && len(res.List[0].Names) == 0) {
		return false // no results, or a single unnamed type without parentheses
	}
	lead := p.width(baseIndent) + 1 // the params' `)` on a line of its own
	if ft := sig.FuncType; len(ft.Params.List) == 0 &&
		(ft.TypeParams == nil || len(ft.TypeParams.List) == 0) &&
		strings.TrimSpace(sig.PrefixText) == "" {
		lead = p.width(sig.PrefixText) + p.width(sig.Head) + 2 // `()` after the head
	}
	return lead+
		p.width(p.renderer.Results(fset, res))+
		p.width(lineRest(sig)) > p.config.MaxLineLen
}

// lineRest is what stays on the signature's last line after it once the
// signature is packed. A body's ` {` stays, but a one-line body after it
// does not: gofmt moves it to its own lines once the signature spans
// several, so only the brace counts. Anything else, such as a struct tag,
// stays whole.
func lineRest(sig *domain.Signature) string {
	if strings.HasPrefix(sig.SuffixText, " {") {
		return " {"
	}
	return sig.SuffixText
}

// typeParamsOverflow reports whether the line cannot fit without wrapping
// the type params: in the one-line form, the code before the signature, the
// head and the type params run past the limit together with what must stay
// on their line. That is the params' `(` — packing can break the line
// after it — or, with no params, `()`, the results and the rest of the
// line.
func (p packer) typeParamsOverflow(fset *token.FileSet, sig *domain.Signature) bool {
	ft := sig.FuncType
	if ft.TypeParams == nil || len(ft.TypeParams.List) == 0 {
		return false
	}
	rest := 1
	if len(ft.Params.List) == 0 {
		switch {
		case p.resultsOverflow(fset, sig, ""):
			rest = 4 // `() (`: the results are wrapped after it
		case ft.Results != nil:
			rest = 2 + p.width(p.renderer.Results(fset, ft.Results)) + p.width(sig.SuffixText)
		default:
			rest = 2 + p.width(sig.SuffixText)
		}
	}
	return p.width(sig.PrefixText)+
		p.width(sig.Head)+
		p.width(p.renderer.FieldList(fset, ft.TypeParams, "[", "]"))+
		rest > p.config.MaxLineLen
}

// wrapList renders a type-param or result list in gofmt's split form: the
// open bracket ends the first line, the fields are packed on indented
// lines, and the close bracket sits on the parent-indent line after a
// trailing comma.
//
//	func Map[
//		Key comparable, Value any,
//	](m map[Key]Value) (
//		keys []Key, values []Value,
//	)
func (p packer) wrapList(fset *token.FileSet, fl *ast.FieldList, openBracket, closeBracket, baseIndent, indent string) string {
	w := p.newLineWriter(openBracket, indent, baseIndent, 0, 0, 0)
	w.newLine(indent)
	for _, f := range fl.List {
		w.add(p.renderField(fset, f), false)
	}
	w.line.WriteString(",")
	w.newLine(baseIndent)
	w.line.WriteString(closeBracket)
	w.lines = append(w.lines, w.line.String())
	return strings.Join(w.lines, "\n")
}

// params packs the parameter list, brackets included. start is the width
// of the line before the `(`, or -1 to take it from the one-line form.
// resultsLen is the width of the results in the one-line form; trailer is
// the width of what follows the `)` on its line.
func (p packer) params(fset *token.FileSet, sig *domain.Signature, baseIndent, indent string, resultsLen, trailer, start int) string {
	fl := sig.FuncType.Params
	if len(fl.List) == 0 {
		return "()"
	}

	// The first line starts where the `(` sits in the one-line form, after
	// whatever precedes the signature on its line.
	startLen := start + 1
	if start < 0 {
		startLen = p.width(sig.PrefixText) +
			p.width(sig.OneLineText) -
			p.width(p.renderer.FieldList(fset, fl, "(", ")")) -
			resultsLen +
			1
	}

	w := p.newLineWriter("(", indent, baseIndent, startLen, p.trailerLen(sig, trailer), trailer)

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
func (p packer) trailerLen(sig *domain.Signature, trailer int) int {
	if !sig.Tagged {
		return 0
	}
	return trailer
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
	p packer
	// openBracket starts the first line: `(` for params, `[` for type
	// params.
	openBracket string
	lines       []string
	line        strings.Builder
	lineLen     int
	indent      string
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

func (p packer) newLineWriter(openBracket, indent, parentIndent string, startLen, trailerLen, closeTrailerLen int) *lineWriter {
	w := &lineWriter{
		p:               p,
		openBracket:     openBracket,
		indent:          indent,
		parentIndent:    parentIndent,
		lineLen:         startLen,
		trailerLen:      trailerLen,
		closeTrailerLen: closeTrailerLen,
	}
	w.line.WriteString(openBracket)
	return w
}

// add appends a field. last marks the final field: the closing bracket
// and the trailer follow it, so it moves to a new line when they would not
// fit after it.
func (w *lineWriter) add(s string, last bool) {
	sLen := w.p.width(s)
	current := w.line.String()
	needsComma := current != w.openBracket && current != w.indent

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
		if current != w.openBracket {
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

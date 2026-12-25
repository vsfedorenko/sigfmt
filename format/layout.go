package format

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// layout is a signature together with what deciding its layout needs: its
// one-line text and the rest of the line it sits on.
type layout struct {
	*formatter
	*signature

	// One-line text of the type parameters (brackets included, empty when
	// there are none), the parameters and the results (leading space
	// included).
	typeParams, params, results string

	// prefix is the source before the signature on its first line, as
	// gofmt lays it out once the signature is wrapped. suffix is the code
	// after it on its last line. Neither is rewritten: both only count
	// against the line limit.
	prefix, suffix string

	// oneLine reports whether the source has the signature on one line.
	oneLine bool

	// closeAlone puts the `)` of packed parameters on a line of its own,
	// whether or not it fits after the last one (see gofumptText).
	closeAlone bool
}

// format returns the new text of a signature, or "" to leave it as it is.
func (f *formatter) format(sig *signature) string {
	original := f.text(sig.start, sig.end())
	if hasComment(original) {
		return "" // the text is rebuilt from the syntax tree: a comment would be lost
	}

	l := &layout{
		formatter: f,
		signature: sig,
		params:    f.fieldList(sig.typ.Params, "(", ")"),
		results:   f.results(sig.typ.Results),
		prefix:    f.wrappedLinePrefix(sig.start),
		suffix:    f.lineSuffix(sig.end()),
		oneLine:   f.line(sig.start) == f.line(sig.end()),
	}
	if sig.typ.TypeParams != nil {
		l.typeParams = f.fieldList(sig.typ.TypeParams, "[", "]")
	}
	if strings.Contains(l.collapsed(), "\n") {
		return "" // holds a type gofmt keeps on several lines (see formatter.expr)
	}
	if !l.resultParses() {
		return "" // dropping the parentheses would break the code
	}

	text := l.arrange()
	if text == original || strings.Contains(text, "\n") && l.gofumptText() == original {
		return ""
	}
	return text
}

// gofumptText returns the packed signature as gofumpt writes it before a
// body: with the parameters' `)` on a line of its own.
//
//	func Name(first int, second string,
//		third bool,
//	) error {
//
// It is accepted as well as sigfmt's own layout. If it were not, a
// project that runs both tools would have each undo the other. gofumpt
// does this only for a signature with a body, and so it is "" for others.
func (l *layout) gofumptText() string {
	if l.kind == typeSig || !strings.HasPrefix(strings.TrimSpace(l.suffix), "{") {
		return ""
	}
	l.closeAlone = true
	return l.pack()
}

// resultParses reports whether a single unnamed result still parses once
// written without the parentheses it has in the source, as gofmt writes
// it. Only code that does not compile can break: in `func f() (A[0])` the
// index is no type argument, and `func f() A[0]` is no longer Go.
func (l *layout) resultParses() bool {
	res := l.typ.Results
	if res == nil || !res.Opening.IsValid() || !bare(res) {
		return true
	}
	src := "package p\n\nfunc _()" + l.results + "\n"
	_, err := parser.ParseFile(token.NewFileSet(), "", src, parser.SkipObjectResolution)
	return err == nil
}

// collapsed returns the signature on one line.
func (l *layout) collapsed() string {
	return l.head + l.typeParams + l.params + l.results
}

// arrange picks the layout: one line when the line fits, packed lines when
// it cannot and packing is called for, otherwise "" to keep the source.
func (l *layout) arrange() string {
	lineLen := l.width(l.prefix) + l.width(l.collapsed())

	// Already on one line that fits up to the end of the signature, a
	// body's ` {` included: what runs past the limit after that (a struct
	// tag, a one-line body) is not for the signature to fix.
	if l.oneLine && lineLen+l.width(l.brace()) <= l.opts.MaxLineLen {
		return ""
	}
	if lineLen+l.width(l.rest()) <= l.opts.MaxLineLen {
		return l.collapsed()
	}

	wrapTypeParams := l.typeParamsOverflow() && onOpeningLine(l.formatter, l.typ.TypeParams)
	wrapResults := l.resultsOverflow(l.indent(l.start)) && l.resultsUnwrapped()

	// Packing breaks lines only after the parameters' `(`. When that
	// parenthesis is itself past the limit (a func literal deep in a
	// call), the first line stays too long whatever is done.
	if l.oneLine && !l.paramsOpenFit() && !wrapTypeParams {
		return ""
	}
	if len(l.opts.ParamGroups) > 0 || l.packed() || !l.vertical() || wrapTypeParams || wrapResults {
		return l.pack()
	}
	return ""
}

// packed reports whether the options ask for this kind of signature to be
// packed whenever it does not fit one line.
func (l *layout) packed() bool {
	switch l.kind {
	case methodSig:
		return l.opts.PackInterfaceMethods
	case fieldSig:
		return l.opts.PackStructFields
	default:
		return false
	}
}

// vertical reports whether the source has the parameters in gofmt's
// vertical layout, one field per line, which is kept. A signature still
// on one line is not in that layout, even with a single field.
func (l *layout) vertical() bool {
	params := l.typ.Params.List
	if len(params) == 0 {
		return true
	}
	if l.oneLine {
		return false
	}
	first := l.line(params[0].Pos())
	for _, p := range params[1:] {
		if l.line(p.Pos()) == first {
			return false
		}
	}
	return true
}

// paramsOpenFit reports whether the line fits the limit up to and
// including the parameters' `(`.
func (l *layout) paramsOpenFit() bool {
	head := l.text(l.start, l.typ.Params.Opening+1)
	return l.width(l.prefix)+l.width(head) <= l.opts.MaxLineLen
}

// brace is a body's ` {` when nothing follows it on the line. That brace
// cannot leave the signature's line, so it counts as part of it.
func (l *layout) brace() string {
	if l.suffix == " {" {
		return l.suffix
	}
	return ""
}

// rest is what stays after the signature on its last line once the
// signature spans several lines. A body's `{` stays, but a one-line body
// after it does not: gofmt moves it to lines of its own. Nor does the
// padding gofmt puts before the bodies of consecutive one-line functions.
// Anything else, such as a struct tag or the elements of a literal of type
// `[]func()`, stays whole.
func (l *layout) rest() string {
	i := strings.IndexByte(l.suffix, '{')
	if i < 0 || l.kind == typeSig || strings.TrimSpace(l.suffix[:i]) != "" {
		return l.suffix
	}
	if i > 1 && l.gofmtFormatted() {
		return " {"
	}
	return l.suffix[:i+1]
}

// typeParamsOverflow reports whether the first line cannot fit unless the
// type parameters are wrapped: the code before the signature, the head and
// the type parameters run past the limit together with what must stay on
// their line. That is the parameters' `(`, after which packing can break
// the line, or, with no parameters, `()`, the results and the rest of the
// line.
func (l *layout) typeParamsOverflow() bool {
	if !l.hasTypeParams() {
		return false
	}
	after := len("(")
	if len(l.typ.Params.List) == 0 {
		switch {
		case l.resultsOverflow(""):
			after = len("()") + l.width(l.resultsOpen()) // the results are wrapped after it
		default:
			after = len("()") + l.width(l.results) + l.width(l.suffix)
		}
	}
	return l.width(l.prefix)+l.width(l.head)+l.width(l.typeParams)+after > l.opts.MaxLineLen
}

// resultsOverflow reports whether the results cannot fit even on a line
// of their own, after the parameters' `)` at the given indentation and
// before the rest of the line. Then only wrapping the results keeps the
// line within the limit. That takes a parenthesized result list, or a
// single func type whose parameters can be wrapped (see funcResult).
//
// With no parameters and no type parameters nothing can move to another
// line before the results: they follow `()` on the signature's first
// line. That is measured only for a signature that starts its line (a
// declaration, an interface method), so a short func literal deep in a
// call is not split for the sake of the code around it.
func (l *layout) resultsOverflow(indent string) bool {
	res := l.typ.Results
	if res == nil || len(res.List) == 0 {
		return false
	}
	if bare(res) {
		// Wrapping a func-typed result helps only when its own results
		// then fit after its `)`.
		ft := l.funcResult()
		if ft == nil || l.width(indent)+len(")")+l.width(l.formatter.results(ft.Results))+l.width(l.rest()) > l.opts.MaxLineLen {
			return false
		}
	}
	lead := l.width(indent) + len(")")
	if len(l.typ.Params.List) == 0 && !l.hasTypeParams() && strings.TrimSpace(l.prefix) == "" {
		lead = l.width(l.prefix) + l.width(l.head) + len("()")
	}
	return lead+l.width(l.results)+l.width(l.rest()) > l.opts.MaxLineLen
}

// funcResult returns the type of a single unnamed result that is a func
// type with parameters, as in `func Middleware() func(next Handler)
// Handler`. gofmt writes such a result without parentheses, so it is
// wrapped inside: its own parameters are split the way gofmt splits a
// list.
//
//	func NewHandler(name string) func(
//		ctx context.Context, req *Request,
//	) (*Response, error)
//
// It returns nil for any other results.
func (l *layout) funcResult() *ast.FuncType {
	res := l.typ.Results
	if res == nil || !bare(res) {
		return nil
	}
	ft, ok := res.List[0].Type.(*ast.FuncType)
	if !ok || len(ft.Params.List) == 0 {
		return nil
	}
	return ft
}

// resultsOpen is what stays on the line of the parameters' `)` when the
// results are wrapped: ` (`, or ` func(` for a func-typed result.
func (l *layout) resultsOpen() string {
	if l.funcResult() != nil {
		return " func("
	}
	return " ("
}

// resultsUnwrapped reports whether the results are not wrapped yet: the
// first result, or the first parameter of a func-typed result, sits on the
// line of the bracket before it.
func (l *layout) resultsUnwrapped() bool {
	if ft := l.funcResult(); ft != nil {
		return onOpeningLine(l.formatter, ft.Params)
	}
	return onOpeningLine(l.formatter, l.typ.Results)
}

func (l *layout) hasTypeParams() bool {
	return l.typ.TypeParams != nil && len(l.typ.TypeParams.List) > 0
}

// onOpeningLine reports whether the first field of a list sits on the
// line of the list's opening bracket: the list is not wrapped yet.
func onOpeningLine(f *formatter, fl *ast.FieldList) bool {
	return f.line(fl.Opening) == f.line(fl.List[0].Pos())
}

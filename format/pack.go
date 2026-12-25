package format

import (
	"go/ast"
	"strings"
)

// pack returns the signature on several lines, with as many parameters on
// each as the limit allows:
//
//	func Name(first int, second string,
//		third bool) error
//
// Type parameters and results that cannot fit either way are wrapped in
// gofmt's split form (see wrap).
func (l *layout) pack() string {
	indent := l.indent(l.start)
	inner := indent + "\t"
	if strings.Contains(indent, " ") && !strings.Contains(indent, "\t") {
		inner = indent + "    "
	}

	var sb strings.Builder
	sb.WriteString(l.head)

	// column is where the parameters' `(` sits on its line.
	column := l.width(l.prefix) + l.width(l.head) + l.width(l.typeParams)
	if l.typeParamsOverflow() {
		sb.WriteString(l.wrap(l.typ.TypeParams, "[", "]", indent, inner))
		column = l.width(indent) + len("]")
	} else {
		sb.WriteString(l.typeParams)
	}

	// trailer is the width of what follows the parameters' `)` on its
	// line: the results and the rest of the line, or only ` (` (` func(`)
	// when the results are wrapped themselves.
	wrapResults := l.resultsOverflow(indent)
	trailer := l.width(l.results) + l.width(l.rest())
	if wrapResults {
		trailer = l.width(l.resultsOpen())
	}

	sb.WriteString(l.packParams(indent, inner, column, trailer))
	switch ft := l.funcResult(); {
	case !wrapResults:
		sb.WriteString(l.results)
	case ft != nil:
		sb.WriteString(" func" + l.wrap(ft.Params, "(", ")", indent, inner) + l.formatter.results(ft.Results))
	default:
		sb.WriteString(" " + l.wrap(l.typ.Results, "(", ")", indent, inner))
	}
	return sb.String()
}

// wrap returns a type parameter or result list in gofmt's split form: the
// opening bracket ends its line, the fields are packed on indented lines,
// and the closing bracket starts a line of its own after a trailing comma.
//
//	func Map[
//		Key comparable, Value any,
//	](m map[Key]Value) (
//		keys []Key, values []Value,
//	)
func (l *layout) wrap(fl *ast.FieldList, open, closing, indent, inner string) string {
	w := l.newLineWriter(open, inner, 0, 0)
	w.newLine(inner)
	for _, fld := range fl.List {
		w.add(l.field(fld), false)
	}
	w.line.WriteString(",")
	w.newLine(indent)
	return w.finish(closing)
}

// packParams returns the packed parameter list, parentheses included.
// column is where its `(` sits, and trailer the width of what follows its
// `)` on the same line.
func (l *layout) packParams(indent, inner string, column, trailer int) string {
	params := l.typ.Params.List
	if len(params) == 0 {
		return "()"
	}

	// A struct tag follows the `)` wherever it lands, so every line makes
	// room for it. Otherwise only the last parameter does.
	reserve := 0
	if l.tagged {
		reserve = trailer
	}
	w := l.newLineWriter("(", inner, column+len("("), trailer)
	w.reserve = reserve

	for i := 0; i < len(params); {
		n, group := l.groupAt(params[i:])
		for j, fld := range params[i : i+n] {
			w.add(l.field(fld), i+j == len(params)-1)
		}
		i += n
		// A parameter group ends its line, unless everything left still
		// fits on it.
		if group && i < len(params) && !w.fits(l.joinedWidth(params[i:])) {
			w.line.WriteString(",")
			w.newLine(inner)
		}
	}

	if len(w.lines) > 0 && (l.closeAlone || w.col+len(")")+trailer > l.opts.MaxLineLen) {
		// The trailer does not fit after the last parameter: close on a
		// line of its own, the way gofmt splits a list.
		w.line.WriteString(",")
		w.newLine(indent)
	}
	return w.finish(")")
}

// groupAt returns how many of the leading params to add together, and
// whether they are one of the configured parameter groups.
func (l *layout) groupAt(params []*ast.Field) (n int, group bool) {
next:
	for _, types := range l.opts.ParamGroups {
		if len(types) == 0 || len(types) > len(params) {
			continue
		}
		for i, typ := range types {
			if l.expr(params[i].Type) != typ {
				continue next
			}
		}
		return len(types), true
	}
	return 1, false
}

// joinedWidth is the width of the fields joined with ", ".
func (l *layout) joinedWidth(fields []*ast.Field) int {
	n := len(", ") * (len(fields) - 1)
	for _, fld := range fields {
		n += l.width(l.field(fld))
	}
	return n
}

// lineWriter lays out the fields of a list, starting a new line whenever
// the next field would run past the limit.
type lineWriter struct {
	max   int
	width func(string) int

	lines []string        // the finished lines
	line  strings.Builder // the line being written
	col   int             // its width so far
	empty bool            // it has no field yet

	// inner indents the lines after the first.
	inner string

	// trailer is the width of what follows the closing bracket on the
	// last line. The last field leaves room for it.
	trailer int

	// reserve is room that every line leaves after its last field, for a
	// struct tag that follows the closing bracket wherever it lands.
	reserve int
}

// newLineWriter starts a list with its opening bracket at the given
// column of the current line.
func (l *layout) newLineWriter(open, inner string, col, trailer int) *lineWriter {
	w := &lineWriter{max: l.opts.MaxLineLen, width: l.width, col: col, empty: true, inner: inner, trailer: trailer}
	w.line.WriteString(open)
	return w
}

// add appends a field. last marks the final one: the closing bracket and
// the trailer follow it, so it moves to a new line when they would not
// fit after it.
func (w *lineWriter) add(field string, last bool) {
	end := w.col + w.width(field)
	if !w.empty {
		end += len(", ")
	}
	switch {
	case w.reserve > 0:
		end += len(")") + w.reserve
	case last:
		end += len(")") + w.trailer
	default:
		end += len(",") // the line ends with a comma, or more fields follow
	}

	// A field alone on a wrapped line stays there however long it is.
	if end > w.max && (!w.empty || len(w.lines) == 0) {
		if !w.empty {
			w.line.WriteString(",")
		}
		w.newLine(w.inner)
	}

	if !w.empty {
		w.line.WriteString(", ")
		w.col += len(", ")
	}
	w.line.WriteString(field)
	w.col += w.width(field)
	w.empty = false
}

// newLine finishes the current line and starts one with the given indent.
func (w *lineWriter) newLine(indent string) {
	w.lines = append(w.lines, w.line.String())
	w.line.Reset()
	w.line.WriteString(indent)
	w.col = w.width(indent)
	w.empty = true
}

// fits reports whether n more columns of fields fit on the current line
// together with the closing bracket and the trailer.
func (w *lineWriter) fits(n int) bool {
	return w.col+len(", ")+n+len(")")+w.trailer <= w.max
}

// finish closes the list and returns its lines.
func (w *lineWriter) finish(closing string) string {
	w.line.WriteString(closing)
	return strings.Join(append(w.lines, w.line.String()), "\n")
}

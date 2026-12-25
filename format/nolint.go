package format

import (
	"bytes"
	"go/ast"
	"slices"
	"strings"
)

// lineRange is a range of physical lines, both ends included.
type lineRange struct{ from, to int }

// nolintLines returns the lines on which signatures are left alone because
// of a //nolint comment, when [Options.Nolint] asks for that.
//
// The lines are the ones golangci-lint would drop a report on: those of the
// comment and, when the comment stands right above a declaration, a field,
// a statement or the package clause, with the same indentation, all of its
// lines.
func (f *formatter) nolintLines(file *ast.File) []lineRange {
	if !f.opts.Nolint || !bytes.Contains(f.src, []byte("nolint")) {
		return nil
	}
	var ranges []lineRange
	above := make(map[[2]int]int) // line below and column of a comment: its first line
	for _, group := range file.Comments {
		if !slices.ContainsFunc(group.List, func(c *ast.Comment) bool { return isNolint(c.Text) }) {
			continue
		}
		start := f.file.PositionFor(group.Pos(), false)
		end := f.line(group.End())
		ranges = append(ranges, lineRange{start.Line, end})
		above[[2]int{end + 1, start.Column}] = start.Line
	}
	if len(ranges) == 0 {
		return nil
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		pos := f.file.PositionFor(n.Pos(), false)
		if from, ok := above[[2]int{pos.Line, pos.Column}]; ok {
			ranges = append(ranges, lineRange{from, f.line(n.End())})
		}
		return true
	})
	return ranges
}

// isNolint reports whether a comment is a //nolint directive that covers
// sigfmt: one for all linters, or one that names it.
func isNolint(comment string) bool {
	text, ok := strings.CutPrefix(strings.TrimLeft(comment, "/ "), "nolint")
	if !ok {
		return false
	}
	names, ok := strings.CutPrefix(text, ":")
	if !ok {
		return text == "" || text[0] == ' ' // not //nolintlint, say
	}
	names, _, _ = strings.Cut(names, "//") // an explanation
	for name := range strings.SplitSeq(names, ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name == "sigfmt" || name == "all" {
			return true
		}
	}
	return false
}

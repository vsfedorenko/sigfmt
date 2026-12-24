package format

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
)

// crlf reports whether every line of src ends in "\r\n", as in a file
// written or checked out on Windows.
func crlf(src []byte) bool {
	n := bytes.Count(src, []byte("\r\n"))
	return n > 0 && n == bytes.Count(src, []byte("\n"))
}

// crlfFixes returns the fixes of a source whose lines end in "\r\n".
//
// The formatter works on "\n" endings, the only ones gofmt and go/scanner
// know. So the source is formatted with those, and the fixes are carried
// back: their offsets move by one for each line before them, and the lines
// of their text end like the lines around them.
func (f *formatter) crlfFixes() []fix {
	src := bytes.ReplaceAll(f.src, []byte("\r\n"), []byte("\n"))
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil // cannot happen: the scanner skips carriage returns
	}
	lf := newFormatter(fset, file, src, f.opts)
	fixes := lf.fixes(file)

	offset := func(i int) int { return i + bytes.Count(src[:i], []byte("\n")) }
	for i := range fixes {
		fx := &fixes[i]
		fx.pos = f.file.Pos(offset(lf.offset(fx.pos)))
		for j, e := range fx.edits {
			fx.edits[j] = edit{offset(e.start), offset(e.end), strings.ReplaceAll(e.text, "\n", "\r\n")}
		}
	}
	return fixes
}

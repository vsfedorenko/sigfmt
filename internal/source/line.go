package source

import (
	"go/scanner"
	"go/token"
	"strings"
)

// LinePrefix returns the source text from the start of pos's physical line
// up to pos: the indentation, plus any code before pos on that line, such
// as `x := ` before a function literal or `type T struct{ ` before a field.
func (f *File) LinePrefix(pos token.Pos) string {
	offset, ok := f.offset(pos)
	if !ok {
		return ""
	}
	lineStart := offset
	for lineStart > 0 && f.Content[lineStart-1] != '\n' {
		lineStart--
	}
	return string(f.Content[lineStart:offset])
}

// LineSuffix returns the code that follows pos on its physical line: a
// function body's opening ` {`, a struct tag, the `)` closing a call. A
// trailing comment and trailing whitespace are left out, since only code
// constrains how a signature may be laid out.
func (f *File) LineSuffix(pos token.Pos) string {
	offset, ok := f.offset(pos)
	if !ok {
		return ""
	}
	lineEnd := offset
	for lineEnd < len(f.Content) && f.Content[lineEnd] != '\n' {
		lineEnd++
	}
	return stripLineComment(f.Content[offset:lineEnd])
}

// offset converts pos to a byte offset into Content. A position at the very
// end of the content is valid: it marks an empty suffix.
func (f *File) offset(pos token.Pos) (int, bool) {
	if !f.OK || f.TokenFile == nil || !pos.IsValid() {
		return 0, false
	}
	offset := f.TokenFile.Offset(pos)
	if offset < 0 || offset > len(f.Content) {
		return 0, false
	}
	return offset, true
}

// stripLineComment cuts src at its first comment and trims trailing
// whitespace. src is tokenized rather than searched for "//" because a
// string literal, such as a struct tag holding a URL, may contain one.
func stripLineComment(src []byte) string {
	fset := token.NewFileSet()
	file := fset.AddFile("", -1, len(src))
	var s scanner.Scanner
	s.Init(file, src, func(token.Position, string) {}, scanner.ScanComments)
	end := len(src)
	for {
		pos, tok, _ := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.COMMENT {
			end = file.Offset(pos)
			break
		}
	}
	return strings.TrimRight(string(src[:end]), " \t\r")
}

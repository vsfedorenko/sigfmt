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

// WrappedLinePrefix is LinePrefix as gofmt lays it out once the code at
// pos spans several lines.
//
// gofmt pads the names of aligned lines (the specs of a var block, the
// fields of a struct, the keys of a composite literal) to the longest
// one. A line that runs onto the next ones keeps the alignment of the
// lines above it but not of those below, and a key's value that runs onto
// the next lines is not aligned at all. So padding that only the lines
// below call for goes away when the signature at pos is wrapped. Counting
// it would wrap a signature that then fits, and the next run would
// collapse it again.
//
// The prefix keeps its indentation and the code after the padding; only
// the run of spaces is cut to what the lines above still need.
func (f *File) WrappedLinePrefix(pos token.Pos) string {
	prefix := f.LinePrefix(pos)
	indent := len(prefix) - len(strings.TrimLeft(prefix, " \t"))
	gap := strings.Index(prefix[indent:], "  ")
	if gap < 0 || strings.ContainsAny(prefix[indent:indent+gap], "\"'`") {
		return prefix
	}
	nameEnd := indent + gap
	col := nameEnd + len(prefix[nameEnd:]) - len(strings.TrimLeft(prefix[nameEnd:], " "))
	rest := prefix[col:]
	if strings.HasSuffix(prefix[:nameEnd], ":") {
		return prefix[:nameEnd] + " " + rest
	}
	width := nameEnd - indent
	offset, _ := f.offset(pos)
	lineStart := offset - len(prefix)
	for lineStart > 0 {
		end := lineStart - 1
		start := strings.LastIndexByte(string(f.Content[:end]), '\n') + 1
		line := string(f.Content[start:end])
		w, ok := alignedName(line, prefix[:indent], col)
		if !ok {
			break
		}
		width = max(width, w)
		lineStart = start
	}
	return prefix[:indent+width] + " " + rest
}

// alignedName reports the width of the name on line when the line is
// aligned with others at byte column col: it has the given indentation,
// is code rather than a comment, and its name is followed by spaces that
// end at col.
func alignedName(line, indent string, col int) (int, bool) {
	if !strings.HasPrefix(line, indent) || len(line) <= col ||
		line[col] == ' ' || line[col] == '\t' || line[col-1] != ' ' {
		return 0, false
	}
	code := line[len(indent):]
	if code == "" || code[0] == ' ' || code[0] == '\t' ||
		strings.HasPrefix(code, "//") || strings.HasPrefix(code, "/*") {
		return 0, false
	}
	name := strings.TrimRight(line[:col], " ")
	if len(name) <= len(indent) {
		return 0, false
	}
	return len(name) - len(indent), true
}

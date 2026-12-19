package format

import (
	"bytes"
	"go/scanner"
	"go/token"
	"strings"
)

// offset returns the byte offset of pos in the source.
func (f *formatter) offset(pos token.Pos) int { return f.file.Offset(pos) }

// line returns the physical line of pos. //line directives are ignored:
// layout is a matter of where the text really is.
func (f *formatter) line(pos token.Pos) int {
	return f.file.PositionFor(pos, false).Line
}

// text returns the source between two positions.
func (f *formatter) text(start, end token.Pos) string {
	return string(f.src[f.offset(start):f.offset(end)])
}

// linePrefix returns the source from the start of pos's line up to pos:
// the indentation, plus any code before pos, such as `x := ` before a
// func literal.
func (f *formatter) linePrefix(pos token.Pos) string {
	off := f.offset(pos)
	start := bytes.LastIndexByte(f.src[:off], '\n') + 1
	return string(f.src[start:off])
}

// indent returns the leading whitespace of pos's line.
func (f *formatter) indent(pos token.Pos) string {
	prefix := f.linePrefix(pos)
	return prefix[:len(prefix)-len(strings.TrimLeft(prefix, " \t"))]
}

// lineSuffix returns the code that follows pos on its line: a body's ` {`,
// a struct tag, the `)` closing a call. A trailing comment and trailing
// whitespace are left out: only code limits how a signature is laid out.
func (f *formatter) lineSuffix(pos token.Pos) string {
	rest := f.src[f.offset(pos):]
	if i := bytes.IndexByte(rest, '\n'); i >= 0 {
		rest = rest[:i]
	}
	// A comment is found by scanning, not by searching for "//": a string,
	// such as a struct tag holding a URL, may contain one.
	if bytes.IndexByte(rest, '/') >= 0 {
		var s scanner.Scanner
		file := token.NewFileSet().AddFile("", -1, len(rest))
		s.Init(file, rest, nil, scanner.ScanComments)
		for {
			p, tok, _ := s.Scan()
			if tok == token.COMMENT {
				rest = rest[:file.Offset(p)]
			}
			if tok == token.COMMENT || tok == token.EOF {
				break
			}
		}
	}
	return string(bytes.TrimRight(rest, " \t\r"))
}

// wrappedLinePrefix is linePrefix as gofmt lays the line out once the code
// at pos spans several lines.
//
// gofmt pads the names of aligned lines (the specs of a var block, the
// fields of a struct, the keys of a composite literal) to the longest one.
// A line that runs onto the next ones keeps the alignment of the lines
// above it but not of those below, and a key's value that runs onto the
// next lines is not aligned at all. So padding that only the lines below
// call for goes away when the signature at pos is wrapped. Counting it
// would wrap a signature that then fits, and the next run would collapse
// it again.
//
// The prefix keeps its indentation and the code after the padding; only
// the run of spaces is cut to what the lines above still need.
func (f *formatter) wrappedLinePrefix(pos token.Pos) string {
	prefix := f.linePrefix(pos)
	indent := len(prefix) - len(strings.TrimLeft(prefix, " \t"))
	nameEnd, col, ok := padding(prefix, indent)
	if !ok {
		return prefix
	}
	rest := prefix[col:]
	if strings.HasSuffix(prefix[:nameEnd], ":") {
		return prefix[:nameEnd] + " " + rest
	}

	width := nameEnd - indent
	lineStart := f.offset(pos) - len(prefix)
	for lineStart > 0 {
		end := lineStart - 1
		start := bytes.LastIndexByte(f.src[:end], '\n') + 1
		w, ok := alignedName(string(f.src[start:end]), prefix[:indent], col)
		if !ok {
			break
		}
		width = max(width, w)
		lineStart = start
	}
	return prefix[:indent+width] + " " + rest
}

// padding finds the first run of two or more spaces between the tokens of
// prefix, after its indentation: prefix[nameEnd:col]. Spaces inside a
// string or a comment are not padding.
func padding(prefix string, indent int) (nameEnd, col int, ok bool) {
	if !strings.Contains(prefix[indent:], "  ") {
		return 0, 0, false
	}
	var s scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(prefix))
	s.Init(file, []byte(prefix), nil, scanner.ScanComments)
	end := indent // end of the previous token
	for {
		p, tok, lit := s.Scan()
		start := file.Offset(p)
		if tok == token.EOF || tok == token.SEMICOLON && lit == "\n" {
			start = len(prefix)
		}
		if start-end >= 2 && strings.Trim(prefix[end:start], " ") == "" {
			return end, start, true
		}
		if start == len(prefix) {
			return 0, 0, false
		}
		if lit == "" {
			lit = tok.String()
		}
		end = start + len(lit)
	}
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
	// The line is longer than col, so code is never empty.
	code := line[len(indent):]
	if code[0] == ' ' || code[0] == '\t' ||
		strings.HasPrefix(code, "//") || strings.HasPrefix(code, "/*") {
		return 0, false
	}
	return len(strings.TrimRight(line[:col], " ")) - len(indent), true
}

// hasComment reports whether src, the text of a signature, holds a comment.
// A signature has no string literals outside struct tags inside nested
// types, so looking for the markers is enough, and errs on the safe side.
func hasComment(src string) bool {
	return strings.Contains(src, "//") || strings.Contains(src, "/*")
}

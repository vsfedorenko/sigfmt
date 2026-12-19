package format

import (
	"bytes"
	"go/format"
	"go/scanner"
	"go/token"
	"slices"
)

// gofmt keeps a gofmt-formatted file gofmt-formatted.
//
// gofmt lays code out by its surroundings: it pads consecutive lines into
// columns (trailing comments, struct field types, one-line func bodies),
// and keeps a body on one line only after a one-line signature. So once a
// signature is rewritten, gofmt would respace the code around it. This
// runs gofmt over the fixed text and folds what it respaces back into the
// fixes: inside a signature's new text, or as edits of their own next to
// it. Applying the fixes then gives gofmt's output exactly.
//
// A file that was not gofmt-formatted to begin with is left to gofmt:
// sigfmt does not format what it did not change.
func (f *formatter) gofmt(fixes []fix) []fix {
	if !f.gofmtFormatted() {
		return fixes
	}
	fixed := apply(f.src, fixes)
	formatted, err := format.Source(fixed)
	if err != nil || bytes.Equal(formatted, fixed) {
		return fixes
	}
	spacing, ok := spacingEdits(fixed, formatted)
	if !ok {
		return fixes
	}

	// The spacing edits are offsets into the fixed text. Walk them along
	// with the fixes, which are offsets into the source: shift is the
	// difference between the two before the current fix.
	out := make([]fix, len(fixes))
	shift := 0
	for i, fx := range fixes {
		sig := fx.edits[0]
		start := sig.start + shift
		end := start + len(sig.text)

		var extra []edit // respaced code before this signature
		for len(spacing) > 0 && spacing[0].start < start {
			e := spacing[0]
			if e.end > start {
				return fixes // runs into the signature: cannot happen
			}
			extra = append(extra, edit{e.start - shift, e.end - shift, e.text})
			spacing = spacing[1:]
		}
		owner := max(i-1, 0) // respacing belongs to the fix before it
		out[owner].edits = append(out[owner].edits, extra...)

		text, last := []byte(nil), 0
		for len(spacing) > 0 && spacing[0].end <= end {
			e := spacing[0]
			text = append(text, sig.text[last:e.start-start]...)
			text = append(text, e.text...)
			last = e.end - start
			spacing = spacing[1:]
		}
		if len(spacing) > 0 && spacing[0].start < end {
			return fixes // runs out of the signature: cannot happen
		}
		sig.text = string(append(text, sig.text[last:]...))

		out[i].pos = fx.pos
		out[i].edits = append(out[i].edits, sig)
		shift += len(fx.edits[0].text) - (sig.end - sig.start)
	}
	for _, e := range spacing {
		last := &out[len(out)-1]
		last.edits = append(last.edits, edit{e.start - shift, e.end - shift, e.text})
	}
	for _, fx := range out {
		slices.SortFunc(fx.edits, func(a, b edit) int { return a.start - b.start })
	}
	return out
}

// gofmtFormatted reports whether the source is as gofmt writes it.
func (f *formatter) gofmtFormatted() bool {
	if f.formatted == nil {
		out, err := format.Source(f.src)
		ok := err == nil && bytes.Equal(out, f.src)
		f.formatted = &ok
	}
	return *f.formatted
}

// spacingEdits returns the edits that turn a into b when the two hold the
// same tokens and differ only in the space between them. Semicolons count
// as space: gofmt drops the ones between statements when it moves the
// statements to lines of their own. It reports false when the tokens
// differ.
func spacingEdits(a, b []byte) ([]edit, bool) {
	if bytes.IndexByte(a, '\r') >= 0 {
		return nil, false // the scanner drops carriage returns from tokens
	}
	var (
		edits  []edit
		ta, tb = newTokens(a), newTokens(b)
	)
	for {
		gapA, tokA, litA := ta.next()
		gapB, tokB, litB := tb.next()
		if tokA != tokB || litA != litB {
			return nil, false
		}
		if gapA != gapB {
			edits = append(edits, edit{ta.start - len(gapA), ta.start, gapB})
		}
		if tokA == token.EOF {
			return edits, true
		}
	}
}

// tokens reads a source text token by token.
type tokens struct {
	src     []byte
	file    *token.File
	scanner scanner.Scanner
	start   int // offset of the token last read
	end     int // offset of its end
}

func newTokens(src []byte) *tokens {
	t := &tokens{src: src, file: token.NewFileSet().AddFile("", -1, len(src))}
	t.scanner.Init(t.file, src, nil, scanner.ScanComments)
	return t
}

// next reads the next token that is not a semicolon and returns it with
// the text since the previous one: space, and any semicolons.
func (t *tokens) next() (gap string, tok token.Token, lit string) {
	for {
		pos, tok, lit := t.scanner.Scan()
		if tok == token.SEMICOLON {
			continue
		}
		if lit == "" {
			lit = tok.String()
		}
		prev := t.end
		t.start = t.file.Offset(pos)
		t.end = t.start + len(lit)
		if tok == token.EOF {
			t.start, t.end = len(t.src), len(t.src)
			lit = ""
		}
		return string(t.src[prev:t.start]), tok, lit
	}
}

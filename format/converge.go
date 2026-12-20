package format

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
)

// maxPasses bounds the passes converge makes after the first. Real code
// settles in one more pass; the bound only guards against a loop.
const maxPasses = 8

// converge returns fixes whose result formatting leaves as it is, so that
// one run gives the final text, as gofmt does.
//
// One pass lays every signature out against the source as it is. That is
// almost always the final layout, but a rewrite can change the line of
// another signature: a second func literal on the line of one that is
// wrapped starts a line of its own, and a wrapped signature in an aligned
// block ends the alignment gofmt padded its neighbours for. The next pass
// then lays those out again. converge runs passes over the fixed text
// until nothing changes, and turns the final text back into fixes of the
// source: one per signature, with the respacing around it.
func (f *formatter) converge(file *ast.File, fixes []fix) []fix {
	if len(fixes) == 0 {
		return nil
	}
	first := apply(f.src, fixes)
	final := first
	for range maxPasses {
		fset := token.NewFileSet()
		next, err := parser.ParseFile(fset, "", final, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			break // cannot happen: a pass keeps the source parsing
		}
		more := newFormatter(fset, next, final, f.opts).pass(next)
		if len(more) == 0 {
			break
		}
		final = apply(final, more)
	}
	if bytes.Equal(final, first) {
		return fixes
	}
	if out, ok := f.fixesTo(file, final); ok {
		return out
	}
	return fixes
}

// fixesTo returns the fixes that turn the source into text, which must
// hold the same tokens apart from commas: a signature rewrite changes only
// the space between tokens and the trailing comma of a list. The changes
// inside a signature become its fix; those between signatures go with the
// fix before them, as in formatter.gofmt. It reports false when the tokens
// differ or no signature changes.
func (f *formatter) fixesTo(file *ast.File, text []byte) ([]fix, bool) {
	edits, ok := tokenEdits(f.src, text)
	if !ok {
		return nil, false
	}

	// The spans a fix may rewrite, in source order and apart.
	type span struct {
		sig        *signature
		start, end int
		edits      []edit
	}
	var spans []*span
	end := 0
	for _, sig := range signatures(file, f) {
		s := &span{sig: sig, start: f.offset(sig.start), end: f.offset(sig.end())}
		if s.start < end {
			continue
		}
		spans = append(spans, s)
		end = s.end
	}

	var (
		out     []fix
		outside []edit // edits between spans, in order
		owners  []int  // for each, the span before it, or -1
		i       int
	)
	for _, e := range edits {
		for i < len(spans) && spans[i].end < e.start {
			i++
		}
		if i < len(spans) && spans[i].start <= e.start && e.end <= spans[i].end {
			spans[i].edits = append(spans[i].edits, e)
			continue
		}
		outside = append(outside, e)
		owners = append(owners, i-1)
	}

	fixOf := make([]int, len(spans)) // index into out, or -1
	for j, s := range spans {
		fixOf[j] = -1
		if len(s.edits) == 0 {
			continue
		}
		var b []byte
		last := s.start
		for _, e := range s.edits {
			b = append(b, f.src[last:e.start]...)
			b = append(b, e.text...)
			last = e.end
		}
		b = append(b, f.src[last:s.end]...)
		fixOf[j] = len(out)
		out = append(out, fix{pos: s.sig.pos(), edits: []edit{{s.start, s.end, string(b)}}})
	}
	if len(out) == 0 {
		return nil, false
	}

	for k, e := range outside {
		owner := 0 // before every changed signature: the first fix
		for j := owners[k]; j >= 0; j-- {
			if fixOf[j] >= 0 {
				owner = fixOf[j]
				break
			}
		}
		fx := &out[owner]
		fx.edits = append(fx.edits, e)
	}
	for _, fx := range out {
		slices.SortFunc(fx.edits, func(a, b edit) int { return a.start - b.start })
	}
	return out, true
}

// tokenEdits returns the edits that turn a into b when the two hold the
// same tokens but for commas, which b may add or drop. Each edit replaces
// the text between two tokens. It reports false when the tokens differ.
func tokenEdits(a, b []byte) ([]edit, bool) {
	if bytes.IndexByte(a, '\r') >= 0 || bytes.IndexByte(b, '\r') >= 0 {
		return nil, false // the scanner drops carriage returns from tokens
	}
	var (
		edits        []edit
		ta, tb       = newTokens(a), newTokens(b)
		lastA, lastB int // ends of the last tokens found in both
	)
	_, tokA, litA := ta.next()
	_, tokB, litB := tb.next()
	for {
		switch {
		case tokA == tokB && litA == litB:
			if gap := b[lastB:tb.start]; !bytes.Equal(a[lastA:ta.start], gap) {
				edits = append(edits, edit{lastA, ta.start, string(gap)})
			}
			if tokA == token.EOF {
				return edits, true
			}
			lastA, lastB = ta.end, tb.end
			_, tokA, litA = ta.next()
			_, tokB, litB = tb.next()
		case tokB == token.COMMA:
			_, tokB, litB = tb.next()
		case tokA == token.COMMA:
			_, tokA, litA = ta.next()
		default:
			return nil, false
		}
	}
}

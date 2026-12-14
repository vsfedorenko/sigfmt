package sigfmt

import (
	"bytes"
	"go/format"
	"go/token"
	"sort"

	"golang.org/x/tools/go/analysis"

	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
)

// realign returns the edits that keep the lines around the fixes in a
// gofmt-clean file gofmt-clean. gofmt pads consecutive lines into one
// column (trailing comments, struct field types, the bodies of one-line
// functions); once a fix spreads one of those lines over several, gofmt
// pads the rest less. The fixes alone would leave the old padding, so the
// file would no longer be gofmt-clean after golangci-lint --fix.
//
// The edits are the runs of spaces and tabs, outside every fix, that gofmt
// lays out differently once all fixes are applied. Each pairs with the index of the
// fix nearest to it. Nothing is returned when the file was not
// gofmt-clean to begin with: sigfmt never formats what it did not change.
func realign(src []byte, tf *token.File, fixes []analysis.TextEdit) (edits []analysis.TextEdit, owners []int) {
	if len(fixes) == 0 {
		return nil, nil
	}
	if clean, err := format.Source(src); err != nil || !bytes.Equal(clean, src) {
		return nil, nil
	}

	order := make([]int, len(fixes))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return fixes[order[a]].Pos < fixes[order[b]].Pos })

	// Apply the fixes, keeping for each untouched stretch of the original
	// where it landed in the result.
	type kept struct{ from, to, at int }
	var (
		out   []byte
		spans []kept
		prev  int
	)
	for _, i := range order {
		start, end := tf.Offset(fixes[i].Pos), tf.Offset(fixes[i].End)
		if start < prev || end < start || end > len(src) {
			return nil, nil // overlapping or out of range: leave as is
		}
		spans = append(spans, kept{prev, start, len(out)})
		out = append(out, src[prev:start]...)
		out = append(out, fixes[i].NewText...)
		prev = end
	}
	spans = append(spans, kept{prev, len(src), len(out)})
	out = append(out, src[prev:]...)

	formatted, err := format.Source(out)
	if err != nil {
		return nil, nil
	}
	got, want := bytes.SplitAfter(out, []byte("\n")), bytes.SplitAfter(formatted, []byte("\n"))

	// Pair the lines of the two texts that differ in spacing alone, and
	// take over gofmt's spacing where it falls outside every fix. Lines
	// gofmt rewrote in other ways (a one-line body it spread out) are
	// skipped over: they are inside a fix, not a neighbour of one.
	starts := make([]int, len(got)+1)
	for n, line := range got {
		starts[n+1] = starts[n] + len(line)
	}
	// Original offset of an offset of out, when it falls in a stretch the
	// fixes left alone (inner: not on its edge, for an insertion).
	original := func(at int, inner bool) (int, bool) {
		for _, s := range spans {
			end := s.at + s.to - s.from
			if at >= s.at && at <= end && (!inner || at > s.at && at < end) {
				return s.from + at - s.at, true
			}
		}
		return 0, false
	}
	for _, pair := range pairLines(got, want) {
		lineStart := starts[pair[0]]
		for _, run := range spaceRuns(got[pair[0]], want[pair[1]]) {
			from, okFrom := original(lineStart+run.from, run.from == run.to)
			to, okTo := original(lineStart+run.to, run.from == run.to)
			if !okFrom || !okTo || to-from != run.to-run.from {
				continue // the run touches a fix: the fix lays it out
			}
			edits = append(edits, analysis.TextEdit{
				Pos:     tf.Pos(from),
				End:     tf.Pos(to),
				NewText: []byte(run.text),
			})
			owners = append(owners, nearest(tf, fixes, from))
		}
	}
	return edits, owners
}

// pairLines matches the lines of got to those of want that read the same
// once runs of spaces and tabs are ignored, in order. Where they stop
// matching, it skips ahead to the nearest pair that does (within a window:
// gofmt's rewrites around a fix are a few lines long).
func pairLines(got, want [][]byte) [][2]int {
	const window = 64
	var pairs [][2]int
	for i, j := 0, 0; i < len(got) && j < len(want); {
		if same(got[i], want[j]) {
			pairs = append(pairs, [2]int{i, j})
			i, j = i+1, j+1
			continue
		}
		di, dj, found := 0, 0, false
	search:
		for d := 1; d <= window; d++ {
			for k := 0; k <= d; k++ {
				if i+k < len(got) && j+d-k < len(want) && same(got[i+k], want[j+d-k]) {
					di, dj, found = k, d-k, true
					break search
				}
			}
		}
		if !found {
			break
		}
		i, j = i+di, j+dj
	}
	return pairs
}

// spaceRun is a run of spaces and tabs, from:to in a line, that gofmt lays
// out as text.
type spaceRun struct {
	from, to int
	text     string
}

// spaceRuns returns the runs of spacing that differ between two lines that
// differ in spacing alone (see same).
func spaceRuns(got, want []byte) []spaceRun {
	var runs []spaceRun
	gi, wi := 0, 0
	for gi < len(got) || wi < len(want) {
		gs, ws := gi, wi
		for gi < len(got) && isSpace(got[gi]) {
			gi++
		}
		for wi < len(want) && isSpace(want[wi]) {
			wi++
		}
		if !bytes.Equal(got[gs:gi], want[ws:wi]) {
			runs = append(runs, spaceRun{gs, gi, string(want[ws:wi])})
		}
		for gi < len(got) && wi < len(want) && !isSpace(got[gi]) && !isSpace(want[wi]) {
			if got[gi] != want[wi] {
				return nil
			}
			gi, wi = gi+1, wi+1
		}
		if gi == gs && wi == ws {
			return nil // one line ran out of text first: not the same line
		}
	}
	return runs
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' }

// same reports whether two lines differ in spacing alone.
func same(a, b []byte) bool {
	return bytes.Equal(bytes.Join(bytes.Fields(a), nil), bytes.Join(bytes.Fields(b), nil))
}

// nearest returns the index of the fix closest to offset.
func nearest(tf *token.File, fixes []analysis.TextEdit, offset int) int {
	best, bestDist := 0, -1
	for i, fix := range fixes {
		dist := tf.Offset(fix.Pos) - offset
		if d := offset - tf.Offset(fix.End); d > dist {
			dist = d
		}
		if bestDist < 0 || dist < bestDist {
			best, bestDist = i, dist
		}
	}
	return best
}

// realignPending adds the realign edits of a file to the fixes of its
// diagnostics, each to the diagnostic whose fix is nearest.
func realignPending(file *source.File, pending []analysis.Diagnostic) {
	if !file.OK || file.TokenFile == nil {
		return
	}
	var fixes []analysis.TextEdit
	var owner []int
	for i, d := range pending {
		for _, fix := range d.SuggestedFixes {
			fixes = append(fixes, fix.TextEdits...)
			for range fix.TextEdits {
				owner = append(owner, i)
			}
		}
	}
	edits, near := realign(file.Content, file.TokenFile, fixes)
	for k, e := range edits {
		d := &pending[owner[near[k]]]
		fix := &d.SuggestedFixes[0]
		fix.TextEdits = append(fix.TextEdits, e)
		sort.Slice(fix.TextEdits, func(a, b int) bool { return fix.TextEdits[a].Pos < fix.TextEdits[b].Pos })
	}
}
